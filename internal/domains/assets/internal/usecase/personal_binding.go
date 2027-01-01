package usecase

import (
	"context"
	"errors"
	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/assets/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

// The document service already locked and authorized the destination.
// An upload for one target must not be usable for another, even when both
// documents are writable. A separate download grant can authorize reuse.
func (s Service) BindPersonal(ctx context.Context, a identity.Actor, b api.Binding, revision int64, document uuid.UUID, creating bool) (api.Metadata, error) {
	if !s.DB.InTransaction(ctx) || b.Source != "documents" || b.ID == uuid.Nil || b.ObjectID == uuid.Nil || document == uuid.Nil || revision < 1 {
		return api.Metadata{}, api.ErrInvalid
	}
	if err := s.Sessions.CheckPersonal(ctx, a, identity.FilesWrite); err != nil {
		return api.Metadata{}, err
	}
	if creating && !a.Personal.Resources.CreateDocuments {
		return api.Metadata{}, identity.ErrForbidden
	}
	if !a.Personal.Has(identity.FilesDownload) || !a.Personal.Resources.Files.Allows(b.ObjectID) {
		intent, err := s.Store.Intent(ctx, b.ObjectID)
		if err != nil && !errors.Is(err, api.ErrNotFound) {
			return api.Metadata{}, err
		}
		if intent.Grant != a.Personal.GrantRef {
			return api.Metadata{}, api.ErrNotFound
		}
		if creating {
			if intent.Purpose != api.NewDocument {
				return api.Metadata{}, api.ErrNotFound
			}
			if err = s.Store.ClaimUpload(ctx, b.ObjectID, intent.Grant, document); err != nil {
				return api.Metadata{}, err
			}
		} else if intent.Purpose != api.DocumentVersion || intent.Target != document {
			return api.Metadata{}, api.ErrNotFound
		}
	}
	return s.bind(ctx, a, b, revision)
}
