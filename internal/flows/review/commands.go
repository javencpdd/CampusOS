package review

import (
	"context"
	"errors"
	contract "github.com/campusos/CampusOS/contracts/events"
	content "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/api"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
	"github.com/google/uuid"
)

func (s *Service) execute(ctx context.Context, a identity.Actor, id uuid.UUID, op string, input any, event contract.Name, check commands.Check, apply func(context.Context) (api.Version, error)) (api.Version, error) {
	if id == uuid.Nil {
		return api.Version{}, api.ErrInvalid
	}
	key := commands.Key{Actor: audit.Actor{Kind: string(a.Kind), ID: a.ID}, ID: id, Operation: op}
	ref, err := commands.Execute(ctx, s.db, key, input, event, check, func(ctx context.Context) (commands.Result, error) {
		version, err := apply(ctx)
		return commands.Result{ID: version.ID, Revision: version.Revision}, err
	})
	if errors.Is(err, commands.ErrConflict) {
		return api.Version{}, api.ErrConflict
	}
	return api.Version{ID: ref.ID, Revision: ref.Revision}, err
}

func (s *Service) Report(ctx context.Context, a identity.Actor, input api.Report) (api.Version, error) {
	if !a.Is(identity.User) {
		return api.Version{}, identity.ErrForbidden
	}
	in, err := s.cases.Report(input)
	if err != nil {
		return api.Version{}, err
	}
	var target content.Evidence
	return s.execute(ctx, a, in.CommandID, "moderation.report", in, contract.ModerationCaseReported, func(ctx context.Context) error {
		target, err = s.subjects.Reportable(ctx, a, in.Kind, in.ID)
		return subjectError(err)
	}, func(ctx context.Context) (api.Version, error) {
		if target.Revision != in.Revision {
			return api.Version{}, api.ErrConflict
		}
		subject := api.Subject{Target: in.Target, BoardID: target.BoardID, AuthorID: target.AuthorID}
		return s.cases.File(ctx, a, subject, in.Reason)
	})
}

func (s *Service) Decide(ctx context.Context, a identity.Actor, id uuid.UUID, input api.Decision) (api.Version, error) {
	in, err := s.cases.Decision(input)
	if err != nil {
		return api.Version{}, err
	}
	payload := struct {
		Case  uuid.UUID
		Input api.Decision
	}{id, in}
	var r api.Record
	return s.execute(ctx, a, in.CommandID, "moderation.decide", payload, contract.ModerationCaseDecided, func(ctx context.Context) error {
		// Check live credentials and grant on every attempt, including receipt replay.
		r, err = s.inspect(ctx, a, id)
		return err
	}, func(ctx context.Context) (api.Version, error) {
		plan, err := s.cases.Plan(r, a, in)
		if err != nil {
			return api.Version{}, err
		}
		e, err := s.evidence(ctx, a, r, true)
		if err != nil {
			return api.Version{}, err
		}
		rev := e.Revision
		if plan.ChangeVisibility {
			changed, err := s.subjects.SetPublication(ctx, a, e, plan.State == api.Restored)
			if err != nil {
				return api.Version{}, subjectError(err)
			}
			rev = changed.Revision
		}
		// A concurrent decision, new complaint or failed event rolls the
		// publication change and all accompanying records back together.
		return s.cases.Apply(ctx, a, r, in, rev)
	})
}

func (s *Service) Appeal(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Appeal) (api.Version, error) {
	if !a.Is(identity.User) {
		return api.Version{}, identity.ErrForbidden
	}
	if in.ExpectedRevision < 1 {
		return api.Version{}, api.ErrInvalid
	}
	payload := struct {
		Case  uuid.UUID
		Input api.Appeal
	}{id, in}
	var r api.Record
	return s.execute(ctx, a, in.CommandID, "moderation.appeal", payload, contract.ModerationCaseAppealed, func(ctx context.Context) error {
		if err := s.accounts.CheckSession(ctx, a); err != nil {
			return err
		}
		var err error
		r, err = s.cases.Find(ctx, id, a.ID)
		if err != nil {
			return err
		}
		if a.ID != r.Subject.AuthorID {
			return api.ErrHidden
		}
		return nil
	}, func(ctx context.Context) (api.Version, error) {
		decision := api.Decision{CommandID: in.CommandID, ExpectedRevision: in.ExpectedRevision, TargetRevision: r.CurrentRevision(), Action: "appeal", Reason: in.Reason}
		return s.cases.Apply(ctx, a, r, decision, r.CurrentRevision())
	})
}
