package usecase

import (
	"context"
	"time"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

func (s Service) Search(ctx context.Context, a identity.Actor, input api.Search) (api.Results, error) {
	in, err := domain.Search(input, a == (identity.Actor{}))
	if err != nil {
		return api.Results{}, err
	}
	scope := "knowledge/" + a.ID.String() + "/" + in.Area + "/" + in.Query
	pos, err := paging.Parse(scope, in.Cursor)
	if err != nil {
		return api.Results{}, api.ErrInvalid
	}
	terms := domain.Terms(in.Query)
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	out := api.Results{Items: []api.Hit{}}
	err = s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.reader(ctx, a); err != nil {
			return err
		}
		if in.Area == domain.Documents {
			v, err := s.privateSearch(ctx, a, in.Query, scope, pos)
			out = v
			return err
		}
		collections, boards, err := s.scopes(ctx, a, in.Area)
		if err != nil {
			return err
		}
		if len(collections) == 0 && len(boards) == 0 {
			return nil
		}
		var last domain.Candidate
		for {
			batch, err := s.Store.Candidates(ctx, terms, collections, boards, pos)
			if err != nil {
				return err
			}
			live, err := s.resolveBatch(ctx, a, batch)
			if err != nil {
				return err
			}
			for _, c := range batch {
				doc, ok := live[c.Citation]
				if !ok {
					continue
				}
				hit, ok := domain.Match(doc, in.Query)
				if !ok {
					continue
				}
				// Only the last authorized match forms a public cursor. A stale
				// candidate never exposes a source identifier or a result count.
				if len(out.Items) == paging.Size {
					out.NextCursor = paging.Format(scope, last.Time, last.Key)
					return nil
				}
				last = c
				out.Items = append(out.Items, hit)
			}
			if len(batch) < domain.BatchSize {
				return nil
			}
			tail := batch[len(batch)-1]
			pos = paging.Position{ID: tail.Key, Time: tail.Time}
		}
	})
	if err != nil {
		return api.Results{}, err
	}
	return out, nil
}

func (s Service) scopes(ctx context.Context, a identity.Actor, area string) ([]uuid.UUID, []uuid.UUID, error) {
	var collections, boards []uuid.UUID
	if area == "all" || area == domain.Materials {
		items, err := s.Store.Directory(ctx, a.ID)
		if err != nil {
			return nil, nil, err
		}
		for _, c := range items {
			collections = append(collections, c.ID)
		}
	}
	if area == "all" || area == domain.Threads {
		page, err := s.Forum.Boards(ctx, a)
		if err != nil {
			return nil, nil, err
		}
		for _, b := range page.Items {
			boards = append(boards, b.ID)
		}
	}
	return collections, boards, nil
}

func (s Service) resolveBatch(ctx context.Context, a identity.Actor, batch []domain.Candidate) (map[api.Citation]api.Reading, error) {
	out := make(map[api.Citation]api.Reading, len(batch))
	for _, kind := range []string{domain.Materials, domain.Threads} {
		var ids []uuid.UUID
		for _, c := range batch {
			if c.Citation.Kind == kind {
				ids = append(ids, c.Citation.ID)
			}
		}
		if len(ids) == 0 {
			continue
		}
		sources, err := s.sources(ctx, kind, ids, a.ID, false)
		if err != nil {
			return nil, err
		}
		for _, v := range sources {
			doc := v.Reading(kind)
			out[doc.Source] = doc
		}
	}
	return out, nil
}

// Resolve has no dependency on index freshness. Every open rechecks the
// current source and rejects a different policy, including a re-enabled one.
func (s Service) Resolve(ctx context.Context, a identity.Actor, ref api.Citation) (api.Reading, error) {
	if !domain.Valid(api.Reference{ID: ref.ID, Revision: ref.Revision}) || ref.ScopeRevision < 1 || ref.ScopeRevision >= 1<<53 ||
		(ref.Kind != domain.Materials && ref.Kind != domain.Threads && ref.Kind != domain.Documents) {
		return api.Reading{}, api.ErrInvalid
	}
	var out api.Reading
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.reader(ctx, a); err != nil {
			return err
		}
		if ref.Kind == domain.Documents {
			v, err := s.resolveDocument(ctx, a, ref)
			out = v
			return err
		}
		live, err := s.resolveBatch(ctx, a, []domain.Candidate{{Citation: ref}})
		if err != nil {
			return err
		}
		doc, ok := live[ref]
		if !ok {
			return api.ErrHidden
		}
		out = doc
		return nil
	})
	if err != nil {
		return api.Reading{}, err
	}
	return out, nil
}
