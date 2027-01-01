package usecase

import (
	"context"
	"slices"
	"strings"

	"github.com/google/uuid"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/publishing/api"
	"github.com/campusos/CampusOS/internal/domains/publishing/internal/domain"
)

func binding(link domain.Link) assets.Binding {
	return assets.Binding{ID: link.ID, ObjectID: link.ObjectID, Source: "publishing"}
}

func (s Service) references(ctx context.Context, a identity.Actor, v api.Version, choices []domain.Choice) ([]domain.Link, error) {
	old := map[uuid.UUID]domain.Link{}
	if v.Revision > 1 {
		files, err := s.Store.Files(ctx, v.ID)
		if err != nil {
			return nil, err
		}
		for _, link := range files {
			old[link.ID] = link
		}
	}
	// Acquire immutable object locks in a stable order even if two articles
	// list the same files in opposite presentation order.
	order := make([]int, len(choices))
	for i := range order {
		order[i] = i
	}
	slices.SortFunc(order, func(i, j int) int { return strings.Compare(choices[i].ID.String(), choices[j].ID.String()) })
	result := make([]domain.Link, len(order))
	used := map[uuid.UUID]bool{}
	for _, index := range order {
		item := choices[index]
		var link domain.Link
		if item.Existing {
			prior, ok := old[item.ID]
			if !ok {
				return nil, api.ErrHidden
			}
			delete(old, item.ID)
			link = prior
			file, err := s.Library.OpenBound(ctx, binding(link))
			if err != nil {
				return nil, err
			}
			file.File.Close()
		} else {
			link.ID = uuid.New()
			link.ObjectID = item.ID
			meta, err := s.Library.Bind(ctx, a, binding(link), item.Input.ObjectRevision)
			if err != nil {
				return nil, err
			}
			link.Name, link.MediaType, link.Size = meta.Name, meta.MediaType, meta.Size
		}
		if used[link.ObjectID] || item.Input.Inline && !strings.HasPrefix(link.MediaType, "image/") {
			return nil, api.ErrInvalid
		}
		used[link.ObjectID] = true
		link.Caption, link.Inline = item.Input.Caption, item.Input.Inline
		result[index] = link
	}
	for _, removed := range old {
		if err := s.Library.Unbind(ctx, binding(removed)); err != nil {
			return nil, err
		}
	}
	return result, nil
}
