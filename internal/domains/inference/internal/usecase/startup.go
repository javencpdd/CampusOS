package usecase

import (
	"context"

	"github.com/campusos/CampusOS/internal/platform/audit"
)

// Initialize runs during single-writer startup, before routing traffic.
// A temporarily missing credential blocks use, but rotating the secret at
// the same reference does not change the approved target.
func (s Service) Initialize(ctx context.Context) error {
	return s.DB.Within(ctx, func(ctx context.Context) error {
		scene, err := s.Store.Policy(ctx, true)
		if err != nil {
			return err
		}
		if scene.Enabled {
			found := false
			for _, t := range s.Provider.Targets() {
				if t.ID == scene.TargetID && t.ProviderID == scene.ProviderID && t.Digest == scene.TargetDigest {
					found = true
					break
				}
			}
			if !found {
				if err := s.Store.Suspend(ctx, scene.ID); err != nil {
					return err
				}
				if err := audit.Record(ctx, s.DB.SQL(ctx), audit.Actor{Kind: "system"}, "inference.admin.suspended", scene.ID, scene.Revision+1); err != nil {
					return err
				}
			}
		}
		return s.sweep(ctx, true)
	})
}
