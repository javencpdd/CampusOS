package install

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/extensions/api"
	"github.com/campusos/CampusOS/internal/extensions/rules"
	"github.com/campusos/CampusOS/internal/platform/audit"
	sdk "github.com/campusos/CampusOS/sdk/admin-plugins"
)

// binding must run inside the caller's short transaction. Check reviewer
// authority before querying the installation, even for an opaque page reference.
func (s Service) binding(ctx context.Context, a identity.Actor, board uuid.UUID) (api.Binding, api.Package, error) {
	var b api.Binding
	var p api.Package
	if !a.Is(identity.Admin) {
		return b, p, identity.ErrForbidden
	}
	if err := s.Accounts.RequireReviewer(ctx, a, board); err != nil {
		return b, p, err
	}
	ok, err := s.Grants.Directory.BoardEnabled(ctx, board)
	if err != nil {
		return b, p, err
	}
	if !ok {
		return b, p, api.ErrHidden
	}
	var id uuid.UUID
	err = s.DB.SQL(ctx).QueryRow(ctx, `SELECT i.id,i.revision,i.grant_epoch,g.digest,g.board_id,g.package_id
 FROM extensions.admin_approvals g JOIN extensions.admin_installations i
 ON i.id=g.installation_id AND i.grant_epoch=g.grant_epoch AND i.package_id=g.package_id
 WHERE g.board_id=$1 AND g.capability=$2 AND g.active AND i.status='enabled' FOR NO KEY UPDATE OF i`, board, sdk.Capability).Scan(&b.Installation, &b.Revision, &b.Epoch, &b.Digest, &b.Board, &id)
	if errors.Is(err, pgx.ErrNoRows) {
		return b, p, api.ErrHidden
	}
	if err != nil {
		return b, p, err
	}
	p, err = s.Catalog.Open(ctx, id)
	if err != nil {
		return b, p, err
	}
	if !p.Trusted || p.Digest != b.Digest {
		return b, p, api.ErrHidden
	}
	return b, p, nil
}

func (s Service) Binding(ctx context.Context, a identity.Actor, board uuid.UUID) (api.Binding, error) {
	var b api.Binding
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		var err error
		b, _, err = s.binding(ctx, a, board)
		return err
	})
	return b, err
}

func (s Service) Evaluate(ctx context.Context, a identity.Actor, b api.Binding, rows []api.Row) ([]api.Match, error) {
	var p api.Package
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		current, pkg, err := s.binding(ctx, a, b.Board)
		if err != nil {
			return err
		}
		if current != b {
			return api.ErrConflict
		}
		p = pkg
		return audit.Record(ctx, s.DB.SQL(ctx), audit.Actor{Kind: "admin", ID: a.ID}, "extensions.hints.started", b.Installation, b.Revision)
	})
	if err != nil {
		return nil, err
	}
	return rules.Evaluate(ctx, p.Rules, rows)
}

// Finish records only a coarse disposition. A late completion after a
// revision change cannot overwrite the next generation's status.
func (s Service) Finish(ctx context.Context, a identity.Actor, b api.Binding, outcome string) error {
	var result string
	switch outcome {
	case "completed":
		result = "completed"
	case "queueChanged", "grantChanged", "expired":
		result = "discarded"
	case "failed":
		result = "failed"
	default:
		return api.ErrInvalid
	}
	return s.DB.Within(ctx, func(ctx context.Context) error {
		if result == "completed" {
			current, _, err := s.binding(ctx, a, b.Board)
			if err != nil {
				return err
			}
			if current != b {
				return api.ErrConflict
			}
		}
		tx := s.DB.SQL(ctx)
		if _, err := tx.Exec(ctx, `UPDATE extensions.admin_installations SET last_result=$3,last_run_at=clock_timestamp()
 WHERE id=$1 AND revision=$2`, b.Installation, b.Revision, result); err != nil {
			return err
		}
		return audit.Record(ctx, tx, audit.Actor{Kind: "admin", ID: a.ID}, "extensions.hints."+outcome, b.Installation, b.Revision)
	})
}
