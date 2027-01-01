// Package moderation owns review cases. Subject data and current
// authorization are coordinated by internal/flows/review.
package moderation

import (
	"context"
	_ "embed"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/internal/domain"
	"github.com/campusos/CampusOS/internal/domains/moderation/internal/postgres"
	"github.com/campusos/CampusOS/internal/domains/moderation/internal/usecase"
	"github.com/campusos/CampusOS/internal/platform/db"
)

//go:embed module.yaml
var descriptor string

type Module struct {
	database *db.Database
	store    *postgres.Store
}

func New(d *db.Database) *Module                                 { return &Module{d, postgres.New(d)} }
func (m *Module) Descriptor() string                             { return descriptor }
func (m *Module) Report(in api.Report) (api.Report, error)       { return domain.Report(in) }
func (m *Module) Decision(in api.Decision) (api.Decision, error) { return domain.Decision(in) }
func (m *Module) Plan(r api.Record, a identity.Actor, in api.Decision) (api.Transition, error) {
	return domain.Decide(r, a, in)
}
func (m *Module) File(ctx context.Context, a identity.Actor, s api.Subject, reason string) (api.Version, error) {
	return usecase.File(ctx, m.database, m.store, a, s, reason)
}
func (m *Module) Find(ctx context.Context, id, viewer uuid.UUID) (api.Record, error) {
	return m.store.Find(ctx, id, viewer)
}
func (m *Module) Apply(ctx context.Context, a identity.Actor, r api.Record, in api.Decision, revision int64) (api.Version, error) {
	return usecase.Apply(ctx, m.database, m.store, a, r, in, revision)
}
func (m *Module) Queue(ctx context.Context, a identity.Actor, board uuid.UUID, q api.Selection) (api.Page, error) {
	return usecase.Queue(ctx, m.store, a, board, q)
}
func (m *Module) Personal(ctx context.Context, a identity.Actor, q api.Selection) (api.PersonalPage, error) {
	return usecase.Personal(ctx, m.store, a, q)
}
func (m *Module) Detail(ctx context.Context, a identity.Actor, r api.Record) (api.Detail, error) {
	if r.Conflict(a) {
		return api.Detail{}, identity.ErrForbidden
	}
	detail, err := m.store.Detail(ctx, r)
	if err != nil {
		return api.Detail{}, err
	}
	// Only independent administrators review the author's appeal text.
	if a.Is(identity.User) || a.ID == r.WithdrawnBy {
		for i, step := range detail.History {
			if step.Action == "appeal" {
				detail.History[i].Reason = ""
			}
		}
	}
	detail.Actions = domain.Actions(r, a)
	return detail, nil
}
