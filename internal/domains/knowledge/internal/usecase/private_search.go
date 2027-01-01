package usecase

import (
	"context"
	"errors"
	"slices"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

// Results never cross into campus searches. Each process rebuilds missing
// filters on demand under a shared lock on the current consent generation.
// The query rechecks the live document for every potential match.
func (s Service) privateSearch(ctx context.Context, a identity.Actor, q, scope string, pos paging.Position) (api.Results, error) {
	if !a.Is(identity.User) {
		return api.Results{}, api.ErrHidden
	}
	chosen, err := s.Store.Selected(ctx, a.ID)
	if err != nil {
		return api.Results{}, err
	}
	out := api.Results{Items: []api.Hit{}}
	for _, c := range chosen {
		maybe, cached := s.Filters.Candidate(a.ID, c, q)
		if !maybe {
			continue
		}
		doc, err := s.readDocument(ctx, a, c)
		if errors.Is(err, api.ErrHidden) {
			s.Filters.Forget(c.ID)
			continue
		}
		if err != nil {
			return api.Results{}, err
		}
		if !cached {
			s.Filters.Put(a.ID, c, doc.Title, doc.Body)
		}
		if !pos.Time.IsZero() && (doc.Time.After(pos.Time) || doc.Time.Equal(pos.Time) && doc.Source.ID.String() >= pos.ID.String()) {
			continue
		}
		if hit, ok := domain.Match(doc, q); ok {
			out.Items = append(out.Items, hit)
		}
	}
	slices.SortFunc(out.Items, func(a, b api.Hit) int {
		if diff := b.Time.Compare(a.Time); diff != 0 {
			return diff
		}
		return slices.Compare(b.Source.ID[:], a.Source.ID[:])
	})
	if len(out.Items) > paging.Size {
		out.Items = out.Items[:paging.Size]
		last := out.Items[paging.Size-1]
		out.NextCursor = paging.Format(scope, last.Time, last.Source.ID)
	}
	return out, nil
}
