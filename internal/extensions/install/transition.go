package install

import (
	"context"
	"errors"
	"slices"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	contract "github.com/campusos/CampusOS/contracts/events"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/extensions/api"
	"github.com/campusos/CampusOS/internal/platform/commands"
	sdk "github.com/campusos/CampusOS/sdk/admin-plugins"
)

type transition struct {
	ID     uuid.UUID
	Action api.Action
	Scope  api.Approval
	Target api.Candidate
}

func (s Service) Approve(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Approval) (api.Reference, error) {
	return s.move(ctx, a, "approve", contract.ExtensionsInstallationApproved, transition{ID: id, Action: in.Action, Scope: in})
}
func (s Service) Enable(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Action) (api.Reference, error) {
	return s.move(ctx, a, "enable", contract.ExtensionsInstallationEnabled, transition{ID: id, Action: in})
}
func (s Service) Disable(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Action) (api.Reference, error) {
	return s.move(ctx, a, "disable", contract.ExtensionsInstallationDisabled, transition{ID: id, Action: in})
}
func (s Service) Remove(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Action) (api.Reference, error) {
	return s.move(ctx, a, "remove", contract.ExtensionsInstallationRemoved, transition{ID: id, Action: in})
}
func (s Service) Upgrade(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Change) (api.Reference, error) {
	return s.move(ctx, a, "upgrade", contract.ExtensionsInstallationUpgraded, transition{ID: id, Action: in.Action, Target: in.Candidate})
}
func (s Service) Rollback(ctx context.Context, a identity.Actor, id uuid.UUID, in api.Change) (api.Reference, error) {
	return s.move(ctx, a, "rollback", contract.ExtensionsInstallationRolledback, transition{ID: id, Action: in.Action, Target: in.Candidate})
}

func (s Service) move(ctx context.Context, a identity.Actor, op string, name contract.Name, in transition) (api.Reference, error) {
	return s.command(ctx, a, in.Action.CommandID, op, name, in, func(ctx context.Context) (commands.Result, error) {
		tx := s.DB.SQL(ctx)
		r := commands.Result{ID: in.ID}
		i, err := scan(tx.QueryRow(ctx, installations+" AND i.id=$1 FOR UPDATE OF i", in.ID))
		if errors.Is(err, pgx.ErrNoRows) {
			if op == "remove" {
				err = tx.QueryRow(ctx, `UPDATE extensions.installations SET status='removed',revision=revision+1
      WHERE id=$1 AND revision=$2 AND status='disabled' RETURNING revision`, in.ID, in.Action.ExpectedRevision).Scan(&r.Revision)
				if !errors.Is(err, pgx.ErrNoRows) {
					return r, err
				}
			}
			return r, api.ErrHidden
		}
		if err != nil {
			return r, err
		}
		if i.Revision != in.Action.ExpectedRevision {
			return r, api.ErrConflict
		}
		if err := s.next(ctx, &i, a.ID, op, in); err != nil {
			return r, err
		}
		err = tx.QueryRow(ctx, `UPDATE extensions.admin_installations SET revision=revision+1,status=$2,grant_epoch=$3,package_id=$4
    WHERE id=$1 RETURNING revision`, i.ID, i.Status, i.GrantEpoch, i.PackageID).Scan(&r.Revision)
		if err != nil {
			return r, err
		}
		if op == "remove" {
			// Keep a version tombstone. A shared or rollback package remains available.
			_, err = tx.Exec(ctx, `UPDATE extensions.admin_packages p SET content=NULL,revision=revision+1
     WHERE (p.id=$1 OR p.id=ANY($2::uuid[])) AND p.content IS NOT NULL AND NOT EXISTS(
       SELECT FROM extensions.admin_installations i WHERE i.status<>'removed' AND
       (i.package_id=p.id OR EXISTS(SELECT FROM extensions.admin_approvals g WHERE g.installation_id=i.id AND g.package_id=p.id)))`, i.PackageID, i.Previous)
		}
		return r, err
	})
}

func (s Service) next(ctx context.Context, i *api.Installation, actor uuid.UUID, op string, in transition) error {
	var current api.Package
	if op != "remove" && op != "disable" {
		var err error
		current, err = s.Catalog.Open(ctx, i.PackageID)
		if err != nil {
			return err
		}
		if !current.Trusted {
			return api.ErrSignature
		}
	}
	switch op {
	case "approve":
		if i.Status != "disabled" || current.Digest != in.Scope.Digest {
			return api.ErrConflict
		}
		i.Status = "approved"
		return s.Grants.Approve(ctx, *i, current, actor, in.Scope.Boards)
	case "enable":
		if i.Status != "approved" {
			return api.ErrConflict
		}
		i.Status = "enabled"
		return s.Grants.Activate(ctx, *i, current)
	case "disable":
		if i.Status == "disabled" {
			return api.ErrConflict
		}
	case "upgrade", "rollback":
		p, err := s.candidate(ctx, in.Target)
		if err != nil {
			return err
		}
		direction := sdk.Compare(p.Version, current.Version)
		if p.Publisher != current.Publisher || p.Plugin != current.Plugin ||
			(op == "upgrade" && direction != 1) ||
			(op == "rollback" && (direction != -1 || !slices.Contains(i.Previous, p.ID))) {
			return api.ErrCandidate
		}
		i.PackageID = p.ID
	case "remove":
	default:
		return api.ErrInvalid
	}
	i.Status = "disabled"
	i.GrantEpoch++
	if op == "remove" {
		i.Status = "removed"
	}
	return s.Grants.Revoke(ctx, i.ID)
}
