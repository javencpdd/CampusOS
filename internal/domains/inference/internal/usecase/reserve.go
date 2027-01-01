package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/inference/api"
	"github.com/campusos/CampusOS/internal/domains/inference/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/audit"
)

type Ledger interface {
	Existing(context.Context, uuid.UUID, uuid.UUID) (api.Result, error)
	Reserve(context.Context, api.Policy, uuid.UUID, uuid.UUID, int) (uuid.UUID, error)
	Claim(context.Context, uuid.UUID, api.Policy) error
	Finish(context.Context, uuid.UUID, domain.End) (api.Reference, error)
	Expired(context.Context, bool) ([]api.Record, error)
}

func (s Service) policy(ctx context.Context, a identity.Actor) (api.Policy, error) {
	if err := s.Accounts.RequireOwner(ctx, a); err != nil {
		return api.Policy{}, err
	}
	return s.Store.Policy(ctx, false)
}

type execution struct {
	s      Service
	a      identity.Actor
	p      api.Policy
	id     uuid.UUID
	target api.Target
	data   []byte
}

// Trial commits a one-use command ID and quota reservation before dispatch.
// The prompt exists only in this call and never enters a command receipt.
func (s Service) Trial(ctx context.Context, a identity.Actor, in api.Trial) (api.Result, error) {
	if !a.Is(identity.Admin) {
		return api.Result{}, identity.ErrForbidden
	}
	if s.DB.InTransaction(ctx) {
		return api.Result{}, api.ErrInvalid
	}
	if err := domain.ValidateTrial(in); err != nil {
		return api.Result{}, err
	}
	job := execution{s: s, a: a}
	var previous api.Result
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		p, err := s.policy(ctx, a)
		if err != nil {
			return err
		}
		if err := s.expire(ctx); err != nil {
			return err
		}
		previous, err = s.Store.Existing(ctx, a.ID, in.CommandID)
		if err != nil || previous.Replay {
			return err
		}
		if p.SceneID != in.SceneID || p.Revision != in.ExpectedRevision || p.TargetDigest != in.TargetDigest {
			return api.ErrConflict
		}
		target, ok := domain.Approved(p.Settings, s.Provider.Targets())
		if !ok {
			return api.ErrUnavailable
		}
		data, err := s.Provider.Encode(target, in.Prompt, p.OutputTokens)
		if err != nil {
			return err
		}
		id, err := s.Store.Reserve(ctx, p, a.ID, in.CommandID, len(data))
		if err != nil {
			return err
		}
		job.id, job.p, job.target, job.data = id, p, target, data
		return audit.Record(ctx, s.DB.SQL(ctx), audit.Actor{Kind: string(a.Kind), ID: a.ID}, "inference.reserve", id, 1)
	})
	if err != nil {
		return api.Result{}, err
	}
	if previous.Replay {
		return previous, nil
	}
	return job.run(ctx)
}

func (e *execution) authorize(ctx context.Context) error {
	p, err := e.s.policy(ctx, e.a)
	if err != nil {
		return err
	}
	target, ok := domain.Approved(p.Settings, e.s.Provider.Targets())
	if !ok || target != e.target || p.Reference != e.p.Reference || p.Settings != e.p.Settings {
		return api.ErrStopped
	}
	return nil
}

func (e *execution) claim(ctx context.Context) error {
	return e.s.DB.Within(ctx, func(ctx context.Context) error {
		if err := e.authorize(ctx); err != nil {
			return err
		}
		if err := e.s.Store.Claim(ctx, e.id, e.p); err != nil {
			return err
		}
		return audit.Record(ctx, e.s.DB.SQL(ctx), audit.Actor{Kind: string(e.a.Kind), ID: e.a.ID}, "inference.dispatch", e.id, 2)
	})
}

func cleanup(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), 2*time.Second)
}
