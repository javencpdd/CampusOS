package install

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/extensions/api"
	"github.com/campusos/CampusOS/internal/platform/audit"
)

const installations = `SELECT i.id,i.revision,i.package_id,i.label,i.status,i.grant_epoch,
 ARRAY(SELECT board_id FROM extensions.admin_approvals g WHERE g.installation_id=i.id AND g.grant_epoch=i.grant_epoch ORDER BY board_id),
 ARRAY(SELECT DISTINCT package_id FROM extensions.admin_approvals g WHERE g.installation_id=i.id AND g.package_id<>i.package_id ORDER BY package_id),
 i.last_result,i.last_run_at
 FROM extensions.admin_installations i WHERE i.status<>'removed'`

func scan(row pgx.Row) (api.Installation, error) {
	var i api.Installation
	var last *time.Time
	err := row.Scan(&i.ID, &i.Revision, &i.PackageID, &i.Label, &i.Status, &i.GrantEpoch, &i.Boards, &i.Previous, &i.LastResult, &last)
	if last != nil {
		i.LastRun = last.UTC().Format(time.RFC3339)
	}
	return i, err
}

func (s Service) list(ctx context.Context) ([]api.Installation, error) {
	rows, err := s.DB.SQL(ctx).Query(ctx, installations+" ORDER BY i.label,i.id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []api.Installation{}
	for rows.Next() {
		i, err := scan(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, i)
	}
	return items, rows.Err()
}

func (s Service) Directory(ctx context.Context, a identity.Actor) (api.Directory, error) {
	out := api.Directory{Packages: []api.Package{}}
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.Accounts.RequireOwner(ctx, a); err != nil {
			return err
		}
		if err := s.lock(ctx); err != nil {
			return err
		}
		if err := s.Catalog.List(ctx, &out); err != nil {
			return err
		}
		items, err := s.list(ctx)
		if err != nil {
			return err
		}
		trusted := map[uuid.UUID]bool{}
		for _, p := range out.Packages {
			trusted[p.ID] = p.Trusted
		}
		for n, i := range items {
			if !trusted[i.PackageID] {
				items[n].Quarantine = "untrusted"
			}
		}
		out.Installations = items
		// The old format is deliberately absent from the package catalog.
		rows, err := s.DB.SQL(ctx).Query(ctx, `SELECT id,revision,label,package_id FROM extensions.installations WHERE status<>'removed' ORDER BY label,id LIMIT 64`)
		if err != nil {
			return err
		}
		defer rows.Close()
		for rows.Next() {
			i := api.Installation{Quarantine: "retired", Status: "disabled", Boards: []uuid.UUID{}, Previous: []uuid.UUID{}}
			if err := rows.Scan(&i.ID, &i.Revision, &i.Label, &i.PackageID); err != nil {
				return err
			}
			out.Installations = append(out.Installations, i)
		}
		return rows.Err()
	})
	return out, err
}

// Reconcile runs before accepting traffic. A removed key invalidates
// approvals durably, including approvals which have not yet been enabled.
func (s Service) Reconcile(ctx context.Context) error {
	return s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.lock(ctx); err != nil {
			return err
		}
		items, err := s.list(ctx)
		if err != nil {
			return err
		}
		for _, i := range items {
			if i.Status == "disabled" {
				continue
			}
			p, err := s.Catalog.Open(ctx, i.PackageID)
			if err != nil && !errors.Is(err, api.ErrHidden) {
				return err
			}
			if p.Trusted {
				continue
			}
			if err := s.Grants.Revoke(ctx, i.ID); err != nil {
				return err
			}
			tx := s.DB.SQL(ctx)
			if _, err := tx.Exec(ctx, `UPDATE extensions.admin_installations SET status='disabled',revision=revision+1,grant_epoch=grant_epoch+1 WHERE id=$1`, i.ID); err != nil {
				return err
			}
			if err := audit.Record(ctx, tx, audit.Actor{Kind: "system"}, "extensions.admin.trustRevoked", i.ID, i.Revision+1); err != nil {
				return err
			}
		}
		return nil
	})
}
