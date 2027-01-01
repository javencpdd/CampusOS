package app

import (
	"context"
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/campusos/CampusOS/internal/connectors"
	"github.com/campusos/CampusOS/internal/domains/academics"
	"github.com/campusos/CampusOS/internal/domains/appearance"
	"github.com/campusos/CampusOS/internal/domains/assets"
	"github.com/campusos/CampusOS/internal/domains/community"
	"github.com/campusos/CampusOS/internal/domains/documents"
	"github.com/campusos/CampusOS/internal/domains/identity"
	"github.com/campusos/CampusOS/internal/domains/inference"
	"github.com/campusos/CampusOS/internal/domains/knowledge"
	"github.com/campusos/CampusOS/internal/domains/moderation"
	"github.com/campusos/CampusOS/internal/domains/mutualaid"
	"github.com/campusos/CampusOS/internal/domains/notifications"
	"github.com/campusos/CampusOS/internal/domains/publishing"
	"github.com/campusos/CampusOS/internal/domains/secondhand"
	"github.com/campusos/CampusOS/internal/domains/space"
	"github.com/campusos/CampusOS/internal/extensions"
	"github.com/campusos/CampusOS/internal/flows/activities"
	"github.com/campusos/CampusOS/internal/flows/review"
	"github.com/campusos/CampusOS/internal/flows/reviewhints"
	"github.com/campusos/CampusOS/internal/operations/bootstrap"
	"github.com/campusos/CampusOS/internal/operations/overview"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/descriptor"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
	"github.com/campusos/CampusOS/internal/transport/http/server"
)

type application struct {
	http.Handler
	workers []func(context.Context)
}

type assembly struct {
	initialize []func(context.Context) error
	*registry.Router
	workers []func(context.Context)
}

func modules(ctx context.Context, cfg config.Config, pool *pgxpool.Pool) (*application, error) {
	if _, err := bootstrap.Check(ctx, pool); err != nil {
		if errors.Is(err, bootstrap.ErrUninitialized) || errors.Is(err, bootstrap.ErrPending) || errors.Is(err, bootstrap.ErrNotEmpty) {
			return nil, err
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, errors.New("instance schema unavailable or inconsistent")
	}
	database := db.New(pool)
	volume, err := assets.Connect(ctx, database, cfg.DataDir)
	if err != nil {
		return nil, err
	}
	router, err := business(database, cfg, volume)
	if err != nil {
		return nil, err
	}
	for _, init := range router.initialize {
		if err := init(ctx); err != nil {
			return nil, err
		}
	}
	mux := http.NewServeMux()
	server.Probes(mux, cfg.ProbeTimeout, pool.Ping)
	mux.Handle("/api/", router)
	if err := server.Static(mux, cfg.WebDist, cfg.AdminDist); err != nil {
		return nil, err
	}
	return &application{Handler: mux, workers: router.workers}, ctx.Err()
}

// Registration is independent of I/O. The exporter builds this exact same
// graph, but returns only metadata, never handlers with a missing database.
func Operations() ([]registry.Operation, error) {
	router, err := business(nil, config.Config{}, nil)
	if err != nil {
		return nil, err
	}
	return router.Operations, nil
}

func business(database *db.Database, cfg config.Config, volume *assets.Volume) (*assembly, error) {
	machines, err := identity.LoadMachines(cfg.MachineCatalog)
	if err != nil {
		return nil, err
	}
	users := identity.NewWithPolicy(database, identity.Policy{
		RegistrationOverride: cfg.RegistrationOverride, DisableWorkers: cfg.DisableWorkers,
	})
	forum := community.New(database, users)
	directory := community.NewDirectory(database)
	cases := moderation.New(database)
	governance := review.New(database, users, directory, forum, cases)
	library := assets.New(database, users, volume, cfg.AssetQuota)
	calendar := academics.New(database, users)
	styles := appearance.New(database, users)
	profiles := space.New(database, users, library, styles)
	notebooks := documents.New(database, users, library)
	library.UseDocumentCheck(notebooks.CheckPersonalTarget)
	models, err := inference.New(database, users, cfg.ModelCatalog)
	if err != nil {
		return nil, err
	}
	school := knowledge.New(database, users, forum, notebooks)
	links, err := connectors.New(database, users, machines, school, cfg.WebhookCatalog, cfg.MailRelay)
	if err != nil {
		return nil, err
	}
	articles := publishing.New(database, users, forum, library, cases, governance)
	aid := mutualaid.New(database, users)
	inbox := notifications.New(database, users, forum, cases, aid)
	market := secondhand.New(database)
	campus := activities.New(database, users, forum, aid, market)
	extensionsHost := extensions.New(database, users, directory, cfg.AdminExtensionKeys)
	monitor := overview.New(database, users, library, models, links, !cfg.DisableWorkers)
	defs, err := descriptor.Load(users, forum, cases, inbox, library, articles, aid, market, notebooks, school, models, styles, profiles, calendar, extensionsHost, links, monitor)
	if err != nil {
		return nil, err
	}
	routes := registry.New(defs, users)
	routes.UseMachines(machines)
	routes.UsePersonal(users)
	if cfg.SecureCookies {
		routes.RequireSecureCookies()
	}
	users.Register(routes, directory, links)
	hints, err := reviewhints.New(governance, extensionsHost)
	if err != nil {
		return nil, err
	}
	cases.Register(routes, governance, hints)
	forum.Register(routes)
	inbox.Register(routes)
	library.Register(routes)
	calendar.Register(routes)
	styles.Register(routes)
	profiles.Register(routes)
	notebooks.Register(routes)
	school.Register(routes)
	links.Register(routes)
	extensionsHost.Register(routes)
	models.Register(routes)
	monitor.Register(routes)
	articles.Register(routes)
	aid.Register(routes, campus)
	market.Register(routes, campus)
	router, err := routes.Finish()
	if err != nil {
		return nil, err
	}
	return &assembly{Router: router, initialize: []func(context.Context) error{extensionsHost.Reconcile, models.Initialize}, workers: []func(context.Context){inbox.Worker().Run, school.Worker().Run, school.Expire, models.Worker, library.Run, links.Worker().Run, links.Run, links.RunMail, users.ExpireChallenges, users.ExpirePersonal}}, nil
}

// Definitions exposes a fresh copy of the compiled module graph for build checks.
func Definitions() (descriptor.Catalog, error) {
	router, err := business(nil, config.Config{}, nil)
	if err != nil {
		return nil, err
	}
	return router.Modules, nil
}
