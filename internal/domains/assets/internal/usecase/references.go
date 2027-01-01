package usecase

import (
	"bytes"
	"context"
	"maps"
	"slices"

	"github.com/google/uuid"

	api "github.com/campusos/CampusOS/internal/domains/assets/api"
)

// Differences compares logical references and physical holds in both
// directions. No cross-owner SQL, long-lived row streams or unbounded maps.
func (s Service) Differences(ctx context.Context, readers api.Sources) (api.Inspection, error) {
	if len(readers) == 0 {
		return api.Inspection{}, api.ErrInvalid
	}
	var report api.Inspection
	err := s.DB.ReadSnapshot(ctx, func(ctx context.Context) error {
		var err error
		report, err = s.Store.Differences(ctx)
		if err != nil {
			return err
		}
		unmatched, err := s.Store.BindingCount(ctx)
		if err != nil {
			return err
		}
		for _, source := range slices.Sorted(maps.Keys(readers)) {
			read := readers[source]
			if read == nil || source == "" {
				return api.ErrInvalid
			}
			var cursor *uuid.UUID
			for {
				page, err := read(ctx, cursor)
				if err != nil {
					return err
				}
				if len(page) > api.ReferenceLimit {
					return api.ErrInvalid
				}
				if len(page) == 0 {
					break
				}
				ids := make([]uuid.UUID, 0, len(page))
				for i := range page {
					id := page[i].ID
					if id == uuid.Nil || cursor != nil && bytes.Compare(id[:], cursor[:]) <= 0 {
						return api.ErrInvalid
					}
					ids = append(ids, id)
					cursor = &page[i].ID
				}
				holds, err := s.Store.Holds(ctx, ids)
				if err != nil {
					return err
				}
				for _, ref := range page {
					hold, ok := holds[ref.ID]
					if !ok || hold.Source != source {
						report.BrokenBindings++
						continue
					}
					unmatched--
					if !hold.Matches(ref) {
						report.BrokenBindings++
					}
				}
				if len(page) < api.ReferenceLimit {
					break
				}
			}
		}
		if unmatched < 0 {
			return api.ErrInvalid
		}
		report.BrokenBindings += unmatched
		return nil
	})
	if err != nil {
		return api.Inspection{}, err
	}
	return report, nil
}
