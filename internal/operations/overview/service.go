package overview

import (
	"context"
	"time"

	"github.com/google/uuid"

	links "github.com/campusos/CampusOS/internal/connectors/api"
	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	inference "github.com/campusos/CampusOS/internal/domains/inference/api"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/events"
	"github.com/campusos/CampusOS/internal/platform/observability/trace"
	"github.com/campusos/CampusOS/internal/platform/version"
)

type Instance struct {
	ID        uuid.UUID `json:"id"`
	Epoch     uuid.UUID `json:"epoch"`
	State     string    `json:"state"`
	Restored  bool      `json:"restored"`
	ChangedAt time.Time `json:"changedAt"`
	Migration int       `json:"migration"`
}

type Summary struct {
	AsOf       time.Time            `json:"asOf"`
	Version    string               `json:"version"`
	Revision   string               `json:"revision"`
	Instance   Instance             `json:"instance"`
	Workers    bool                 `json:"workers"`
	Pool       db.Statistics        `json:"pool"`
	Assets     assets.Operations    `json:"assets"`
	Inference  inference.Operations `json:"inference"`
	Connectors links.Operations     `json:"connectors"`
	Queues     []events.Queue       `json:"queues"`
	Window     int                  `json:"window"`
	Requests   []trace.Summary      `json:"requests"`
}

// Read locks the caller's live session and owner grant through the final
// database read. Each domain provides its own counts without disclosing rows.
func (m *Module) read(ctx context.Context, actor identity.Actor) (Summary, error) {
	out := Summary{Version: version.Display, Revision: version.Revision, Workers: m.workers, Window: trace.Window}
	err := m.database.Within(ctx, func(ctx context.Context) error {
		if err := m.users.RequireOwner(ctx, actor); err != nil {
			return err
		}
		v := &out.Instance
		err := m.database.SQL(ctx).QueryRow(ctx, `SELECT statement_timestamp(),id,epoch,state,counterpart IS NOT NULL,changed_at,
 (SELECT max(version) FROM operations.schema_history)
 FROM operations.instance WHERE singleton AND state='active'`).Scan(&out.AsOf, &v.ID, &v.Epoch, &v.State, &v.Restored, &v.ChangedAt, &v.Migration)
		if err != nil {
			return err
		}
		if out.Assets, err = m.library.Operations(ctx, actor); err != nil {
			return err
		}
		if out.Inference, err = m.models.Operations(ctx, actor); err != nil {
			return err
		}
		if out.Connectors, err = m.connectors.Operations(ctx, actor); err != nil {
			return err
		}
		out.Queues, err = events.Backlog(ctx, m.database)
		return err
	})
	if err != nil {
		return Summary{}, err
	}
	out.Pool = m.database.Statistics()
	return out, nil
}
