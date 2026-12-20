package server

import (
	"context"
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"

	community "github.com/campusos/CampusOS/internal/modules/core/community"
	identity "github.com/campusos/CampusOS/internal/modules/core/identity"
	storage "github.com/campusos/CampusOS/internal/modules/core/userstorage"
	platformmodule "github.com/campusos/CampusOS/internal/platform/module"
	"github.com/campusos/CampusOS/internal/platform/reliability"
)

type readinessProbe struct {
	databaseRequired bool
	ping             func(context.Context) error
	modules          *platformmodule.Registry
	draining         atomic.Bool
}

func (p *readinessProbe) withAPI(api http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/readyz" {
			api.ServeHTTP(w, r)
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		status := p.status(ctx)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Type", "application/json")
		if status == "unavailable" {
			w.WriteHeader(http.StatusServiceUnavailable)
		}
		if r.Method != http.MethodHead {
			_ = json.NewEncoder(w).Encode(map[string]string{"status": status})
		}
	})
}

func (p *readinessProbe) status(ctx context.Context) string {
	if p.draining.Load() || p.modules == nil || (p.databaseRequired && (p.ping == nil || p.ping(ctx) != nil)) {
		return "unavailable"
	}
	status := "ready"
	required := []string{identity.ModuleID, community.ModuleID, storage.ModuleID, reliability.ModuleID}
	snapshots := p.modules.Snapshots(ctx, required...)
	if len(snapshots) != len(required) {
		return "unavailable"
	}
	for _, s := range snapshots {
		if s.State != platformmodule.StateRunning || s.Health.Status == platformmodule.HealthUnhealthy {
			return "unavailable"
		}
		if s.Health.Status == platformmodule.HealthDegraded {
			status = "degraded"
		}
	}
	optional := p.modules.Snapshots(ctx, moduleEventBus)
	if len(optional) != 1 || optional[0].Health.Status != platformmodule.HealthHealthy {
		status = "degraded"
	}
	if ctx.Err() != nil || p.draining.Load() {
		return "unavailable"
	}
	return status
}
