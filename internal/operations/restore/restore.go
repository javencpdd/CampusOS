// Package restore reconstructs a verified snapshot into an empty database.
// The target stays isolated until a separate handoff has succeeded.
package restore

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/internal/operations/internal/snapshot"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Inspect = snapshot.Inspect

type Report struct {
	Snapshot    uuid.UUID        `json:"snapshot"`
	Instance    uuid.UUID        `json:"instance"`
	SourceEpoch uuid.UUID        `json:"sourceEpoch"`
	Epoch       uuid.UUID        `json:"epoch"`
	State       string           `json:"state"`
	Manifest    string           `json:"sha256"`
	Point       time.Time        `json:"recoveryPoint"`
	Objects     int64            `json:"objects"`
	Changes     map[string]int64 `json:"changes"`
	Review      string           `json:"review"`
	DurationMS  int64            `json:"durationMs"`
}

func Restore(ctx context.Context, cfg config.Config, path, want string, inspect Inspect, policy Policy) (Report, error) {
	start := time.Now()
	if err := snapshot.Separate(path, cfg.DataDir, cfg.WebDist, cfg.AdminDist); err != nil {
		return Report{}, err
	}
	source, err := snapshot.OpenRoot(path)
	if err != nil {
		return Report{}, err
	}
	defer source.Close()
	m, err := snapshot.Verify(ctx, source, want)
	if err != nil {
		return Report{}, err
	}
	report := Report{Snapshot: m.ID, Instance: m.Instance, SourceEpoch: m.Epoch, Epoch: uuid.New(), Point: m.Created,
		State: "quarantined", Manifest: want, Objects: m.Files.Count}
	err = db.Offline(ctx, cfg, func(txctx context.Context, d *db.Database, tx pgx.Tx) error {
		if err := snapshot.Load(txctx, tx, source, m); err != nil {
			return err
		}
		tag, err := tx.Exec(txctx, `UPDATE operations.instance SET state='quarantined',epoch=$1,counterpart=$2,
  snapshot_id=$3,manifest_digest=$4,changed_at=clock_timestamp()
 WHERE id=$5 AND epoch=$2 AND state='active'`, report.Epoch, m.Epoch, m.ID, want, m.Instance)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return bootstrap.ErrChanged
		}
		report.Changes, err = policy.Quarantine(txctx, tx)
		if err != nil {
			return err
		}
		if err = audit.Record(txctx, tx, audit.Actor{Kind: "system"}, "instance.quarantine", report.Epoch, 1); err != nil {
			return err
		}
		if report.Review, err = snapshot.ReviewDigest(txctx, tx); err != nil {
			return err
		}
		return restoreFiles(txctx, d, source, cfg.DataDir, m.Files, inspect)
	})
	if err != nil {
		return Report{}, err
	}
	report.DurationMS = time.Since(start).Milliseconds()
	return report, nil
}
