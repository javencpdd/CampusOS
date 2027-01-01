package usecase

import (
	"context"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/events"
)

type Projection interface {
	MaterialIDs(context.Context, uuid.UUID, uuid.UUID, int) ([]uuid.UUID, error)
	Publication(context.Context, api.Reference) (api.Reference, error)
	Materials(context.Context, []uuid.UUID, uuid.UUID, bool) ([]domain.Source, error)
	LockSources(context.Context, string, []uuid.UUID) error
	Project(context.Context, string, []uuid.UUID, []domain.Source) error
	Start(context.Context, string, uuid.UUID) (api.Reference, error)
	Run(context.Context, api.Reference) (domain.Run, bool, error)
	Advance(context.Context, domain.Run) (api.Reference, error)
	Status(context.Context) (api.IndexStatus, error)
}

func (s Service) Rebuild(ctx context.Context, a identity.Actor, in api.Rebuild) (api.Reference, error) {
	if in.CommandID == uuid.Nil || (in.Kind != domain.Materials && in.Kind != domain.Threads) {
		return api.Reference{}, api.ErrInvalid
	}
	return s.command(ctx, a, in.CommandID, "rebuild", in, contract.KnowledgeIndexRequested, func(ctx context.Context) (api.Reference, error) {
		return s.Store.Start(ctx, in.Kind, uuid.Nil)
	})
}

func (s Service) Status(ctx context.Context, a identity.Actor) (api.IndexStatus, error) {
	var out api.IndexStatus
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.Accounts.RequireOwner(ctx, a); err != nil {
			return err
		}
		status, err := s.Store.Status(ctx)
		out = status
		return err
	})
	if err != nil {
		return api.IndexStatus{}, err
	}
	return out, nil
}

// Consume handles references only. Never build an entry from an event
// version or assume that the original event grants continued access.
func (s Service) Consume(ctx context.Context, e contract.Envelope) error {
	if !s.DB.InTransaction(ctx) {
		return events.ErrUnsupported
	}
	switch e.Name {
	case contract.DocumentsItemRenamed, contract.DocumentsItemTrashed, contract.DocumentsItemRestored, contract.DocumentsItemPurged,
		contract.DocumentsVersionAdded, contract.DocumentsVersionSelected, contract.DocumentsVersionRemoved:
		s.Filters.Forget(e.ResourceID)
		return s.Store.Invalidate(ctx, e.ResourceID, e.ResourceVersion)
	case contract.KnowledgeMaterialChanged:
		return s.project(ctx, domain.Materials, []uuid.UUID{e.ResourceID})
	case contract.CommunityThreadPublished, contract.CommunityThreadUpdated, contract.CommunityThreadWithdrawn, contract.CommunityThreadRestored:
		return s.project(ctx, domain.Threads, []uuid.UUID{e.ResourceID})
	case contract.CommunityBoardChanged, contract.KnowledgeCollectionChanged:
		kind := domain.Threads
		if e.Name == contract.KnowledgeCollectionChanged {
			kind = domain.Materials
		}
		ref, err := s.Store.Start(ctx, kind, e.ResourceID)
		if err != nil {
			return err
		}
		return events.Append(ctx, s.DB.SQL(ctx), contract.KnowledgeIndexRequested, ref.ID, ref.Revision, e.CorrelationID)
	case contract.KnowledgeIndexRequested:
		return s.step(ctx, e)
	}
	return events.ErrUnsupported
}

func (s Service) sources(ctx context.Context, kind string, ids []uuid.UUID, user uuid.UUID, worker bool) ([]domain.Source, error) {
	if kind == domain.Materials {
		return s.Store.Materials(ctx, ids, user, worker)
	}
	if kind != domain.Threads || (!worker && user == uuid.Nil) {
		return nil, api.ErrHidden
	}
	threads, err := s.Forum.CampusTexts(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Source, len(threads))
	for i, t := range threads {
		out[i] = domain.Source{Reference: api.Reference(t.Reference), Scope: api.Reference{ID: t.BoardID, Revision: t.BoardRevision},
			Time: t.Time, Title: t.Title, Origin: t.BoardName, Body: t.Body}
	}
	return out, nil
}

func (s Service) project(ctx context.Context, kind string, ids []uuid.UUID) error {
	if len(ids) == 0 {
		return nil
	}
	if err := s.Store.LockSources(ctx, kind, ids); err != nil {
		return err
	}
	sources, err := s.sources(ctx, kind, ids, uuid.Nil, true)
	if err != nil {
		return err
	}
	return s.Store.Project(ctx, kind, ids, sources)
}

func (s Service) step(ctx context.Context, e contract.Envelope) error {
	run, ok, err := s.Store.Run(ctx, api.Reference{ID: e.ResourceID, Revision: e.ResourceVersion})
	if err != nil || !ok {
		return err
	}
	var ids []uuid.UUID
	switch run.Kind {
	case domain.Materials:
		ids, err = s.Store.MaterialIDs(ctx, run.Scope, run.Last, domain.BatchSize+1)
	case domain.Threads:
		ids, err = s.Forum.IndexThreadIDs(ctx, run.Scope, run.Last, domain.BatchSize+1)
	default:
		return events.ErrUnsupported
	}
	if err != nil {
		return err
	}
	run.Finished = len(ids) <= domain.BatchSize
	if !run.Finished {
		ids = ids[:domain.BatchSize]
	}
	if err := s.project(ctx, run.Kind, ids); err != nil {
		return err
	}
	if len(ids) > 0 {
		run.Last = ids[len(ids)-1]
	}
	run.Processed = int64(len(ids))
	next, err := s.Store.Advance(ctx, run)
	if err != nil || run.Finished {
		return err
	}
	return events.Append(ctx, s.DB.SQL(ctx), contract.KnowledgeIndexRequested, next.ID, next.Revision, e.CorrelationID)
}
