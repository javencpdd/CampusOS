package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

func (s Service) PublicCollections(ctx context.Context) ([]api.Collection, error) {
	if !s.DB.InTransaction(ctx) {
		return nil, api.ErrInvalid
	}
	return s.Store.Directory(ctx, uuid.Nil)
}

func (s Service) PublicScope(ctx context.Context, ref api.Reference) error {
	if !s.DB.InTransaction(ctx) || !domain.Valid(ref) {
		return api.ErrInvalid
	}
	collection, err := s.Store.Collection(ctx, uuid.Nil, ref.ID, false)
	if err != nil {
		return err
	}
	if !collection.Enabled || collection.Audience != "public" || collection.Reference != ref {
		return api.ErrHidden
	}
	return nil
}

// A publication event carries no access rights. Resolve its revision back
// to the original, and return only the live public collection reference.
func (s Service) Publication(ctx context.Context, ref api.Reference) (api.Reference, error) {
	if !s.DB.InTransaction(ctx) || !domain.Valid(ref) {
		return api.Reference{}, api.ErrInvalid
	}
	return s.Store.Publication(ctx, ref)
}

func (s Service) FindPublic(ctx context.Context, scope api.Reference, text string) ([]api.Citation, error) {
	q, err := domain.Search(api.Search{Area: domain.Materials, Query: text}, true)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()
	if err := s.PublicScope(ctx, scope); err != nil {
		return nil, err
	}
	terms := domain.Terms(q.Query)
	out := []api.Citation{}
	var p paging.Position
	for {
		candidates, err := s.Store.Candidates(ctx, terms, []uuid.UUID{scope.ID}, nil, p)
		if err != nil {
			return nil, err
		}
		if len(candidates) == 0 {
			return out, nil
		}
		ids := make([]uuid.UUID, len(candidates))
		for i, c := range candidates {
			ids[i] = c.Citation.ID
		}
		rows, err := s.Store.Materials(ctx, ids, uuid.Nil, false)
		if err != nil {
			return nil, err
		}
		live := map[api.Citation]bool{}
		for _, v := range rows {
			if v.Scope != scope {
				continue
			}
			doc := v.Reading(domain.Materials)
			if _, ok := domain.Match(doc, q.Query); ok {
				live[doc.Source] = true
			}
		}
		for _, c := range candidates {
			if live[c.Citation] {
				out = append(out, c.Citation)
				if len(out) == 5 {
					return out, nil
				}
			}
		}
		if len(candidates) < domain.BatchSize {
			return out, nil
		}
		last := candidates[len(candidates)-1]
		p = paging.Position{ID: last.Key, Time: last.Time}
	}
}

func (s Service) OpenPublic(ctx context.Context, scope api.Reference, refs []api.Citation) ([]api.Reading, error) {
	if len(refs) > 5 {
		return nil, api.ErrInvalid
	}
	if err := s.PublicScope(ctx, scope); err != nil {
		return nil, err
	}
	if len(refs) == 0 {
		return []api.Reading{}, nil
	}
	ids := make([]uuid.UUID, len(refs))
	for i, c := range refs {
		if c.Kind != domain.Materials || c.ScopeRevision != scope.Revision {
			return nil, api.ErrHidden
		}
		ids[i] = c.ID
	}
	rows, err := s.Store.Materials(ctx, ids, uuid.Nil, false)
	if err != nil {
		return nil, err
	}
	live := make(map[api.Citation]api.Reading, len(rows))
	for _, v := range rows {
		if v.Scope == scope {
			doc := v.Reading(domain.Materials)
			live[doc.Source] = doc
		}
	}
	out := make([]api.Reading, len(refs))
	for i, c := range refs {
		doc, ok := live[c]
		if !ok {
			return nil, api.ErrHidden
		}
		out[i] = doc
	}
	return out, nil
}
