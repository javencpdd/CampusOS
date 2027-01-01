package restore

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"

	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/internal/operations/internal/snapshot"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
)

var (
	ErrDifferent = snapshot.ErrDifferent
	ErrApproval  = errors.New("the target does not match the isolated recovery report")
	ErrSource    = errors.New("a separate, stopped source is required for handoff")
)

type Approval struct {
	Path     string
	Manifest string
	Epoch    uuid.UUID
	Review   string
}

type Handoff struct {
	Snapshot    uuid.UUID `json:"snapshot"`
	Instance    uuid.UUID `json:"instance"`
	SourceEpoch uuid.UUID `json:"sourceEpoch"`
	TargetEpoch uuid.UUID `json:"targetEpoch"`
	SourceState string    `json:"sourceState"`
	TargetState string    `json:"targetState"`
	VerifiedAt  time.Time `json:"verifiedAt"`
}

// Review takes both maintenance locks but leaves both databases intact.
func Review(ctx context.Context, source, target config.Config, p Approval, inspect Inspect) (Handoff, error) {
	return handoff(ctx, source, target, p, inspect, false)
}

// Activate repeats the entire review. It cannot enable a writer until the
// previous one has been durably sealed to this exact target epoch.
func Activate(ctx context.Context, source, target config.Config, p Approval, inspect Inspect) (Handoff, error) {
	return handoff(ctx, source, target, p, inspect, true)
}

func handoff(ctx context.Context, source, target config.Config, p Approval, inspect Inspect, commit bool) (Handoff, error) {
	if p.Epoch == uuid.Nil || len(p.Review) != 64 || len(p.Manifest) != 64 {
		return Handoff{}, ErrApproval
	}
	if source.DatabaseURL == "" || source.DatabaseURL == target.DatabaseURL {
		return Handoff{}, ErrSource
	}
	if err := snapshot.Separate(p.Path, source.DataDir, target.DataDir, source.WebDist, source.AdminDist, target.WebDist, target.AdminDist); err != nil {
		return Handoff{}, err
	}
	root, err := snapshot.OpenRoot(p.Path)
	if err != nil {
		return Handoff{}, err
	}
	defer root.Close()
	m, err := snapshot.Verify(ctx, root, p.Manifest)
	if err != nil {
		return Handoff{}, err
	}
	if !differentVolumes(source.DataDir, target.DataDir, m.Files) {
		return Handoff{}, ErrSource
	}
	result := Handoff{Snapshot: m.ID, Instance: m.Instance, SourceEpoch: m.Epoch, TargetEpoch: p.Epoch, TargetState: "quarantined"}
	err = db.Offline(ctx, target, func(txctx context.Context, d *db.Database, tx pgx.Tx) error {
		current, err := bootstrap.Survey(txctx, tx)
		if err != nil {
			return err
		}
		state := current.Instance
		if state.State != "quarantined" || state.ID != m.Instance || state.Epoch != p.Epoch ||
			state.Counterpart != m.Epoch || state.Snapshot != m.ID || state.Manifest != p.Manifest {
			return ErrApproval
		}
		digest, err := snapshot.ReviewDigest(txctx, tx)
		if err != nil {
			return err
		}
		if digest != p.Review {
			return ErrApproval
		}
		files, err := snapshot.Originals(txctx, d, target.DataDir, inspect, nil)
		if err != nil {
			return err
		}
		if files != m.Files {
			return ErrApproval
		}

		// Committing source first permits a safe stopped/stopped interval on
		// interruption. The old writer can never be reopened by this command.
		err = db.Offline(txctx, source, func(ctx context.Context, dbSource *db.Database, previous pgx.Tx) error {
			state, err := verifySource(ctx, dbSource, previous, source.DataDir, m, p, inspect, commit)
			result.SourceState = state
			return err
		})
		if err != nil {
			return err
		}
		result.VerifiedAt = time.Now().UTC()
		if !commit {
			return nil
		}
		if result.SourceState != "sealed" {
			return ErrSource
		}
		tag, err := tx.Exec(txctx, `UPDATE operations.instance SET state='active',changed_at=clock_timestamp()
 WHERE singleton AND state='quarantined' AND epoch=$1 AND counterpart=$2 AND manifest_digest=$3`, p.Epoch, m.Epoch, p.Manifest)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return ErrApproval
		}
		result.TargetState = "active"
		return audit.Record(txctx, tx, audit.Actor{Kind: "system"}, "instance.activate", p.Epoch, 2)
	})
	if err != nil {
		return Handoff{}, err
	}
	return result, nil
}

func differentVolumes(source, target string, inv snapshot.Inventory) bool {
	if inv.Volume == uuid.Nil {
		return source == "" && target == ""
	}
	if source == "" || target == "" || !config.Separate(source, target) {
		return false
	}
	a, err := os.Stat(source)
	if err != nil {
		return false
	}
	b, err := os.Stat(target)
	return err == nil && !os.SameFile(a, b)
}
