package usecase

import (
	"context"
	"errors"
	"io"
	"time"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	"github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/assets/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
)

func (s Service) checkPurpose(ctx context.Context, a identity.Actor, in domain.Intent) error {
	if in.Grant != a.Personal.GrantRef {
		return api.ErrNotFound
	}
	switch in.Purpose {
	case api.Standalone:
		if a.Personal.Resources.CreateFiles {
			return nil
		}
	case api.NewDocument:
		if a.Personal.Resources.CreateDocuments {
			return nil
		}
	case api.DocumentVersion:
		if s.Document == nil {
			return api.ErrUnavailable
		}
		return s.Document(ctx, a, in.Target)
	}
	return identity.ErrForbidden
}

func (s Service) PersonalReserve(ctx context.Context, a identity.Actor, in api.PersonalReserve) (api.Version, error) {
	if a.Personal == nil {
		return api.Version{}, identity.ErrUnauthenticated
	}
	if s.Files == nil || s.Files.Check() != nil {
		return api.Version{}, api.ErrUnavailable
	}
	if in.SHA256 == "" {
		return api.Version{}, api.ErrInvalid
	}
	input, kind, err := domain.Validate(api.Reserve{CommandID: in.CommandID, Name: in.Name, Size: in.Size, SHA256: in.SHA256})
	if err != nil {
		return api.Version{}, err
	}
	intent, err := domain.Purpose(in)
	if err != nil {
		return api.Version{}, err
	}
	intent.Grant = a.Personal.GrantRef
	key := commands.Key{Actor: audit.Actor{Kind: "user", ID: a.ID}, Operation: "assets.personalReserve", ID: in.CommandID, Namespace: intent.Grant}
	out, err := commands.Execute(ctx, s.DB, key, in, contract.AssetsUploadReserved, func(tx context.Context) error {
		if err := s.Sessions.CheckPersonal(tx, a, identity.FilesWrite); err != nil {
			return err
		}
		return s.checkPurpose(tx, a, intent)
	}, func(tx context.Context) (commands.Result, error) {
		ref, err := s.Store.Reserve(tx, a.ID, input, kind, s.Capacity)
		if err == nil {
			err = s.Store.SaveIntent(tx, ref.ID, intent)
		}
		return commands.Result(ref), err
	})
	if errors.Is(err, commands.ErrConflict) {
		err = api.ErrConflict
	}
	return api.Version(out), err
}

func (s Service) uploadPermission(a identity.Actor, id uuid.UUID, cancel bool) func(context.Context) error {
	return func(tx context.Context) error {
		if err := s.Sessions.CheckPersonal(tx, a, identity.FilesWrite); err != nil {
			return err
		}
		intent, err := s.Store.Intent(tx, id)
		if err != nil {
			return err
		}
		if intent.Grant != a.Personal.GrantRef {
			return api.ErrNotFound
		}
		if cancel {
			return nil
		}
		return s.checkPurpose(tx, a, intent)
	}
}

type uploadReader struct {
	src     io.Reader
	check   func() error
	pending int
	last    time.Time
}

// Check a slow producer and each 64 KiB of progress. The final seal always
// rechecks, including a one-byte file or a revoke racing with the last read.
func (r *uploadReader) Read(b []byte) (int, error) {
	n, err := r.src.Read(b[:min(len(b), (64<<10)-r.pending)])
	r.pending += n
	if n > 0 && (r.pending >= 64<<10 || time.Since(r.last) > time.Second) {
		if e := r.check(); e != nil {
			return 0, e
		}
		r.pending = 0
		r.last = time.Now()
	}
	return n, err
}

func (s Service) PersonalUpload(ctx context.Context, a identity.Actor, id uuid.UUID, size int64, in io.Reader) (api.Version, error) {
	check := s.uploadPermission(a, id, false)
	source := &uploadReader{src: in, last: time.Now(), check: func() error { return s.DB.Within(ctx, check) }}
	return s.upload(ctx, a, id, size, source, check)
}
func (s Service) PersonalCancel(ctx context.Context, a identity.Actor, id uuid.UUID) error {
	return s.cancel(ctx, a, id, s.uploadPermission(a, id, true))
}
