package restore

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/internal/operations/internal/snapshot"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/db"
)

func verifySource(ctx context.Context, source *db.Database, tx pgx.Tx, dir string, m snapshot.Manifest, p Approval, inspect Inspect, commit bool) (string, error) {
	s, err := bootstrap.Survey(ctx, tx)
	if err != nil {
		return "", err
	}
	i := s.Instance
	if i.ID != m.Instance || i.Epoch != m.Epoch {
		return "", ErrSource
	}
	files, err := snapshot.Originals(ctx, source, dir, inspect, nil)
	if err != nil {
		return "", err
	}
	if files != m.Files {
		return "", ErrDifferent
	}
	if i.State == "sealed" {
		// A failed activation may retry only for the same snapshot and target.
		if i.Counterpart != p.Epoch || i.Snapshot != m.ID || i.Manifest != p.Manifest {
			return "", bootstrap.ErrSealed
		}
		return "sealed", nil
	}
	if err = i.Active(); err != nil {
		return "", err
	}
	if err = snapshot.Match(ctx, tx, s, m); err != nil {
		return "", err
	}
	if !commit {
		return i.State, nil
	}
	tag, err := tx.Exec(ctx, `UPDATE operations.instance SET state='sealed',changed_at=clock_timestamp(),
 snapshot_id=$1,manifest_digest=$2,counterpart=$3
 WHERE singleton AND state='active' AND epoch=$4`, m.ID, p.Manifest, p.Epoch, m.Epoch)
	if err != nil {
		return "", err
	}
	if tag.RowsAffected() != 1 {
		return "", ErrDifferent
	}
	if err = audit.Record(ctx, tx, audit.Actor{Kind: "system"}, "instance.seal", p.Epoch, 1); err != nil {
		return "", err
	}
	return "sealed", nil
}
