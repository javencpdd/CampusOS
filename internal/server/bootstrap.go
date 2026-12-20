package server

import (
	"context"
	"fmt"
	identityport "github.com/campusos/CampusOS/internal/modules/core/identity/port"
	"log"
	"strings"
	"time"

	academicterm "github.com/campusos/CampusOS/internal/modules/core/academicterm"
	communitycore "github.com/campusos/CampusOS/internal/modules/core/community"
	coreeditor "github.com/campusos/CampusOS/internal/modules/core/contenteditor"
	"github.com/campusos/CampusOS/internal/modules/core/emaildelivery"
	identitycore "github.com/campusos/CampusOS/internal/modules/core/identity"
	"github.com/campusos/CampusOS/internal/modules/core/moderation"
	corestorage "github.com/campusos/CampusOS/internal/modules/core/userstorage"
	"github.com/campusos/CampusOS/internal/modules/features/ai"
	"github.com/campusos/CampusOS/internal/modules/features/appearance/runtime"
	"github.com/campusos/CampusOS/internal/modules/features/integration"
	"github.com/campusos/CampusOS/internal/modules/features/knowledge"
	"github.com/campusos/CampusOS/internal/modules/features/mcp"
	"github.com/campusos/CampusOS/internal/modules/features/message"
	"github.com/campusos/CampusOS/internal/modules/features/mutualaid"
	personaldocuments "github.com/campusos/CampusOS/internal/modules/features/personaldocuments"
	"github.com/campusos/CampusOS/internal/modules/features/personalspace"
	"github.com/campusos/CampusOS/internal/modules/features/platformlog"
	"github.com/campusos/CampusOS/internal/modules/features/richtext"
	"github.com/campusos/CampusOS/internal/modules/features/schedule"
	"github.com/campusos/CampusOS/internal/modules/features/secondhand"
	"github.com/campusos/CampusOS/internal/modules/features/webhook"
	"github.com/campusos/CampusOS/internal/operations/recovery"
	platformfeature "github.com/campusos/CampusOS/internal/platform/feature"
	platformmodule "github.com/campusos/CampusOS/internal/platform/module"
	platformobservability "github.com/campusos/CampusOS/internal/platform/observability"
	"github.com/campusos/CampusOS/internal/platform/reliability"
	platformruntime "github.com/campusos/CampusOS/internal/platform/runtime"
	"github.com/campusos/CampusOS/internal/plugin"
	"github.com/campusos/CampusOS/pkg/cache"
	"github.com/campusos/CampusOS/pkg/database"
	"github.com/campusos/CampusOS/pkg/eventbus"
	"github.com/campusos/CampusOS/pkg/observability"
	"github.com/jackc/pgx/v5/pgxpool"
)

type infrastructureBootstrap struct {
	restoredInstance bool
	releaseRecovery  func()
	runtime          *platformruntime.Runtime
	outbox           *reliability.Service
	modules          *platformmodule.Registry
	bus              eventbus.EventBus
	memoryBus        *eventbus.MemoryEventBus
	cache            cache.Cache
	metrics          *observability.Collector
	database         *pgxpool.Pool
}

func (s *Server) startInfrastructure() (*infrastructureBootstrap, error) {
	if err := validateDeployment(s.cfg); err != nil {
		return nil, err
	}
	profileName := platformruntime.ProfileName(s.cfg.Database.RuntimeProfile())
	var pool *pgxpool.Pool
	if profileName == platformruntime.ProfilePostgreSQL {
		var err error
		pool, err = database.New(s.cfg.Database.DSN)
		if err != nil {
			// A persistent deployment must never turn a connection failure into
			// a new, forgetful dataset. Do not expose a DSN parse error/credential.
			return nil, fmt.Errorf("PostgreSQL is required; check DATABASE_DSN and database availability")
		}
	}
	recoveryState, releaseRecovery, recoveryErr := recovery.Startup(context.Background(), pool, s.cfg.CurrentStorageLayout().RecoveryRoot())
	if recoveryErr != nil {
		if pool != nil {
			pool.Close()
		}
		return nil, recoveryErr
	}
	bootstrapComplete := false
	defer func() {
		if !bootstrapComplete {
			releaseRecovery()
			if pool != nil {
				pool.Close()
			}
		}
	}()
	if recoveryState != nil {
		copyConfig := *s.cfg
		copyConfig.JWT.Secret = recovery.DeriveSecret(copyConfig.JWT.Secret, recoveryState.Epoch)
		if recoveryState.EgressPaused {
			copyConfig.AI.Enabled = false
		}
		s.cfg = &copyConfig
	}
	if pool != nil {
		log.Printf("✅ PostgreSQL 基础设施连接成功")
	} else {
		log.Printf("已显式选择内存运行模式，业务记录仅保留到进程结束")
	}
	addr := s.cfg.Redis.Addr
	host := addr
	port := "6379"
	if idx := strings.LastIndex(addr, ":"); idx > 0 {
		host = addr[:idx]
		port = addr[idx+1:]
	}
	appCache := cache.NewCache(cache.CacheConfig{Enabled: s.cfg.Redis.Enabled && addr != "", Host: host, Port: port, Password: s.cfg.Redis.Password, DB: s.cfg.Redis.DB})
	metricsCollector := observability.NewCollector()
	if pool != nil {
		metricsCollector.SetDatabaseStatsProvider(func() observability.DatabaseSnapshot {
			stats := pool.Stat()
			return observability.DatabaseSnapshot{
				AcquiredConnections: stats.AcquiredConns(), IdleConnections: stats.IdleConns(),
				TotalConnections: stats.TotalConns(), MaximumConnections: stats.MaxConns(),
				AcquireCount: stats.AcquireCount(), AcquireDurationSeconds: stats.AcquireDuration().Seconds(),
				CanceledAcquireCount: stats.CanceledAcquireCount(), EmptyAcquireCount: stats.EmptyAcquireCount(),
				EmptyAcquireWaitSeconds: stats.EmptyAcquireWaitTime().Seconds(),
			}
		})
	}
	observabilityModule := platformobservability.NewModule(metricsCollector, platformobservability.Config{
		PrometheusEnabled: s.cfg.Observability.PrometheusEnabled,
		PrometheusAddr:    s.cfg.Observability.PrometheusAddr,
		PrometheusPath:    s.cfg.Observability.PrometheusPath,
	})
	contentEditorModule := coreeditor.NewModule()
	featureStore := platformfeature.Store(platformfeature.NewMemoryStore())
	if pool != nil {
		featureStore = platformfeature.NewPostgreSQLStore(pool)
	}
	pluginRepo := plugin.PluginRepository(plugin.NewMemoryPluginRepository())
	authorizationStore := plugin.AuthorizationStore(plugin.NewMemoryAuthorizationStore())
	secretStore := plugin.SecretStore(plugin.NewMemorySecretStore())
	if pool != nil {
		pluginRepo = plugin.NewPgPluginRepository(pool)
		authorizationStore = plugin.NewPgAuthorizationStore(pool)
		secretStore = authorizationStore.(plugin.SecretStore)
	}
	events := newEventBusModule(s.cfg)
	reliabilityModule := reliability.NewModule()
	features := newFeatureRegistryModule(s, featureStore)
	// Package identity is a durable security fact. Even in a memory business
	// profile, an absent database leaves this port unavailable rather than
	// accepting an identity into a new, forgetful registry.
	identityStore := plugin.NewPgPluginV5IdentityStore(pool)
	plugins := newPluginPlatformModule(s, events, features, pluginRepo, authorizationStore, secretStore, identityStore, plugin.NewPgV5StateStore(pool))
	plugins.eventStore = plugin.NewPgV5EventStore(pool)
	identityModule := identitycore.NewModule(identitycore.Config{
		JWT:                   s.newJWTManager(),
		PasswordHashEnabled:   s.cfg.Auth.PasswordHashEnabled,
		ChallengeActiveKeyID:  s.cfg.Auth.ChallengeActiveKeyID,
		ChallengeHMACKeys:     s.cfg.Auth.ChallengeHMACKeys,
		ChallengeIPHashSecret: s.cfg.Auth.ChallengeIPHashSecret,
		SessionIPHashSecret:   s.cfg.Auth.SessionIPHashSecret,
		MFAActiveKeyID:        s.cfg.Auth.MFAActiveKeyID,
		MFAEncryptionKeys:     s.cfg.Auth.MFAEncryptionKeys,
		MFAIssuer:             s.cfg.Auth.MFAIssuer,
		AdminMFAOptional:      s.cfg.Auth.AdminMFADisabled,
		BootstrapAdminSecret:  s.cfg.Auth.BootstrapAdminSecret,
		AdminBootstrapSecret:  s.cfg.Auth.AdminBootstrapSecret,
		EnsureDefaultAdmin:    pool != nil && !strings.EqualFold(strings.TrimSpace(s.cfg.Deployment.Environment), "test") && recoveryState == nil,
		RefreshBodyCompat:     s.cfg.Auth.RefreshBodyCompat,
		CookieSecure:          s.cfg.Deployment.Environment == "production",
	})
	emailTimeout, err := time.ParseDuration(s.cfg.Email.SMTPTimeout)
	if err != nil {
		return nil, fmt.Errorf("parse EMAIL_SMTP_TIMEOUT: %w", err)
	}
	emailDeliveryModule := emaildelivery.NewModule(emaildelivery.Config{
		Environment:  s.cfg.Deployment.Environment,
		Provider:     s.cfg.Email.Provider,
		SMTPHost:     s.cfg.Email.SMTPHost,
		SMTPPort:     s.cfg.Email.SMTPPort,
		SMTPUsername: s.cfg.Email.SMTPUsername,
		SMTPPassword: s.cfg.Email.SMTPPassword,
		SMTPFrom:     s.cfg.Email.SMTPFrom,
		SMTPTimeout:  emailTimeout,
		SMTPStartTLS: s.cfg.Email.SMTPStartTLS,
	})
	communityModule := communitycore.NewModule()
	academicTermModule := academicterm.NewModule()
	storageModule := corestorage.NewModule(corestorage.ModuleConfig{Root: corestorage.DefaultRoot, QuotaBytes: corestorage.DefaultQuotaBytes})
	resourceDir := s.cfg.CurrentStorageLayout().Resources
	appearanceModule := appearance.NewModule(appearance.ModuleConfig{FeatureRegistry: features.Registry, ResourceDir: resourceDir})
	spaceModule := space.NewModule(space.ModuleConfig{
		ResourceDir: resourceDir,
		FileStorageConfig: func() space.FileStorageConfig {
			return space.FileStorageConfigFromPluginConfig(features.Registry().Config("personal-space"))
		},
		Enabled: func() bool { return features.Registry() != nil && features.Registry().Enabled("personal-space") },
	})
	var personalDocumentsModule *personaldocuments.Module
	personalDocumentReader := personalDocumentPDFReader{service: func() *personaldocuments.Service {
		if personalDocumentsModule == nil {
			return nil
		}
		return personalDocumentsModule.Service()
	}}
	richtextModule := richtext.NewModule(richtext.ModuleConfig{
		AssetStoreConfig: func() richtext.AssetStoreConfig {
			return richtext.AssetStoreConfigFromPluginConfig(features.Registry().Config("controlled-richtext-article"), features.Registry().Config("personal-space"))
		},
		Enabled: func() bool {
			return features.Registry() != nil && features.Registry().Enabled("controlled-richtext-article")
		},
		PDFViewerEnabled: func() bool { return plugins.platform != nil && s.pluginUI != nil },
		PDFViewerAuthorizer: func(ctx context.Context, input richtext.PDFViewerAuthorizationInput) error {
			if input.PluginKey != richtext.PDFViewerPluginKey || plugins.platform == nil || s.pluginUI == nil {
				return richtext.ErrPluginAuthorization
			}
			switch input.CapabilityCode {
			case "article_attachment.self.preview", "personal_space_file.self.read", "plugin_ui.surface.open":
			default:
				return richtext.ErrPluginAuthorization
			}
			_, err := plugins.platform.PDFUI(ctx, input.UserID, identityport.SessionPrincipalResolverFromContext(ctx))
			if err != nil {
				return &richtext.PDFViewerAuthorizationError{Reason: "v5_ui_denied", Message: "此版本尚未安装、启用或获得当前授权，请在插件中心检查后重试。"}
			}
			return nil
		},
		PersonalDocumentPDFReader:        personalDocumentReader,
		PersonalDocumentAttachmentReader: personalDocumentReader,
		SurfaceValidator: func(ctx context.Context, invocation *richtext.PluginUIInvocation, actionID string) (string, error) {
			if plugins.platform == nil || s.pluginUI == nil || invocation.PluginKey != richtext.PDFViewerPluginKey || invocation.SurfaceID != richtext.PDFViewerSurfaceID || actionID != "" {
				return "", richtext.ErrPluginAuthorization
			}
			switch invocation.Presentation {
			case "modal", "drawer", "fullscreen", "new-tab":
			default:
				return "", richtext.ErrInvocationPresentation
			}
			facts, err := plugins.platform.PDFUI(ctx, invocation.UserID, identityport.SessionPrincipalResolverFromContext(ctx))
			if err != nil {
				return "", richtext.ErrPluginAuthorization
			}
			return facts.AuthorityProof, nil
		},
	})
	scheduleModule := schedule.NewModule(schedule.ModuleConfig{
		Config: func() schedule.Config {
			return schedule.ConfigFromPluginConfig(features.Registry().Config("personal-schedule"), features.Registry().Config("personal-space"))
		},
		Enabled: func() bool { return features.Registry() != nil && features.Registry().Enabled("personal-schedule") },
	})
	personalDocumentsModule = personaldocuments.NewModule(personaldocuments.ModuleConfig{
		Enabled: func() bool {
			return features.Registry() != nil && features.Registry().Enabled(personaldocuments.FeatureID)
		},
		PDFPreviewInvoker: func(ctx context.Context, owner, documentID, presentation string) (personaldocuments.PDFPreviewInvocation, error) {
			if richtextModule.Service() == nil {
				return personaldocuments.PDFPreviewInvocation{}, personalDocumentPDFPreviewUnavailable()
			}
			invocation, err := richtextModule.Service().CreatePersonalDocumentPDFInvocation(ctx, owner, documentID, presentation)
			if err != nil {
				return personaldocuments.PDFPreviewInvocation{}, mapPersonalDocumentPDFPreviewError(err)
			}
			return personaldocuments.PDFPreviewInvocation{ID: invocation.ID}, nil
		},
	})
	knowledgeModule := knowledge.NewModuleWithPrivateDocuments(func() bool {
		return features.Registry() != nil && features.Registry().Enabled(knowledge.FeatureID)
	}, privateDocumentMetadataAdapter{module: personalDocumentsModule, enabled: func() bool {
		if features.Registry() == nil {
			return false
		}
		// Original Documents uses restart activation. New private intake closes
		// immediately on a pending disable and never enables ahead of restart.
		state, found := features.Registry().Get(personaldocuments.FeatureID)
		return found && state.Enabled && state.DesiredEnabled
	}})
	knowledgeModule.ConfigurePrivateIndex(privateIndexSourceAdapter{documents: personalDocumentsModule, community: communityModule, documentsEnabled: func() bool {
		if features.Registry() == nil {
			return false
		}
		state, found := features.Registry().Get(personaldocuments.FeatureID)
		return found && state.Enabled && state.DesiredEnabled
	}}, privateIndexVaultFromEnvironment(s.cfg.CurrentStorageLayout()))
	mutualAidModule := mutualaid.NewModule(mutualaid.ModuleConfig{
		Enabled: func() bool { return features.Registry() != nil && features.Registry().Enabled(mutualaid.FeatureID) },
	})
	secondhandModule := secondhand.NewModule(secondhand.ModuleConfig{
		Enabled: func() bool { return features.Registry() != nil && features.Registry().Enabled(secondhand.FeatureID) },
	})
	aiModule := ai.NewModule(s.cfg.AI, func() bool {
		if !s.cfg.AI.Enabled || features.Registry() == nil {
			return false
		}
		state, ok := features.Registry().Get(ai.FeatureID)
		return ok && state.Enabled && state.DesiredEnabled
	})
	aiModule.ConfigurePluginText(aiPluginTextAdapter{owner: s})
	knowledgeModule.ConfigurePluginSource(knowledgePluginSourceAdapter{owner: s})
	knowledgeModule.ConfigurePublicLocalRAG(publicLocalModelAdapter{module: aiModule})
	knowledgeModule.ConfigurePrivateLocalRAG(publicLocalModelAdapter{module: aiModule})
	knowledgeModule.ConfigureManagedRAG(managedRAGModelAdapter{module: aiModule})
	webhookModule := webhook.NewModule(metricsCollector, webhook.Config{EgressPolicy: webhook.EgressPolicy{
		AllowedHosts:        s.cfg.Webhook.AllowedHosts,
		AllowPrivateNetwork: s.cfg.Webhook.AllowPrivateNetwork,
	}})
	mcpModule := mcp.NewModule(metricsCollector)
	messageModule := message.NewModule(metricsCollector)
	platformLogModule := platformlog.NewModule()
	integrationModule := integration.NewModule(integration.ModuleConfig{Pool: pool, Config: s.cfg, Metrics: metricsCollector})
	moderationSettings := moderation.NewFeatureSettings(func() map[string]interface{} { return features.Registry().Config("moderation") })
	moderationModule := moderation.NewModule(moderation.ModuleConfig{ConfigProvider: moderationSettings.Current})
	s.identity = identityModule
	s.emailDelivery = emailDeliveryModule
	s.community = communityModule
	s.academicTerm = academicTermModule
	s.moderation = moderationModule
	s.storage = storageModule
	s.space = spaceModule
	s.knowledge = knowledgeModule
	s.richtext = richtextModule
	s.schedule = scheduleModule
	s.personalDocuments = personalDocumentsModule
	s.mutualAid = mutualAidModule
	s.secondhand = secondhandModule
	s.appearance = appearanceModule
	s.ai = aiModule
	s.webhook = webhookModule
	s.mcp = mcpModule
	s.message = messageModule
	s.platformLog = platformLogModule
	s.integration = integrationModule
	s.reliability = reliabilityModule
	entries := []platformruntime.Registration{
		{Module: observabilityModule, Kind: platformmodule.KindCore, Enabled: true},
		{Module: events, Kind: platformmodule.KindCore, Enabled: true},
		{Module: reliabilityModule, Kind: platformmodule.KindCore, Enabled: true},
		{Module: features, Kind: platformmodule.KindCore, Enabled: true},
		{Module: contentEditorModule, Kind: platformmodule.KindCore, Enabled: true},
		{Module: identityModule, Kind: platformmodule.KindCore, Enabled: true},
		{Module: emailDeliveryModule, Kind: platformmodule.KindCore, Enabled: true},
		{Module: communityModule, Kind: platformmodule.KindCore, Enabled: true},
		{Module: knowledgeModule, Kind: platformmodule.KindBuiltinFeature, Enabled: true},
		{Module: academicTermModule, Kind: platformmodule.KindCore, Enabled: true},
		{Module: moderationModule, Kind: platformmodule.KindCore, Enabled: true},
		{Module: storageModule, Kind: platformmodule.KindCore, Enabled: true},
		{Module: plugins, Kind: platformmodule.KindCore, Enabled: true},
		{Module: spaceModule, Kind: platformmodule.KindBuiltinFeature, Enabled: true},
		{Module: richtextModule, Kind: platformmodule.KindBuiltinFeature, Enabled: true},
		{Module: scheduleModule, Kind: platformmodule.KindBuiltinFeature, Enabled: true},
		{Module: personalDocumentsModule, Kind: platformmodule.KindBuiltinFeature, Enabled: true},
		{Module: mutualAidModule, Kind: platformmodule.KindBuiltinFeature, Enabled: true},
		{Module: secondhandModule, Kind: platformmodule.KindBuiltinFeature, Enabled: true},
		{Module: appearanceModule, Kind: platformmodule.KindBuiltinFeature, Enabled: true},
		{Module: aiModule, Kind: platformmodule.KindBuiltinFeature, Enabled: true},
		{Module: webhookModule, Kind: platformmodule.KindBuiltinFeature, Enabled: true},
		{Module: mcpModule, Kind: platformmodule.KindBuiltinFeature, Enabled: true},
		{Module: messageModule, Kind: platformmodule.KindBuiltinFeature, Enabled: true},
		{Module: platformLogModule, Kind: platformmodule.KindBuiltinFeature, Enabled: true},
		{Module: integrationModule, Kind: platformmodule.KindBuiltinFeature, Enabled: true},
	}
	appRuntime, err := platformruntime.New(platformruntime.Config{
		Profile: platformruntime.NewStaticProfile(profileName, func(app *platformmodule.AppContext) error {
			if err := app.Provide("platform.infrastructure-profile", string(profileName)); err != nil {
				return err
			}
			if err := app.Provide("platform.cache", appCache); err != nil {
				return err
			}
			if pool != nil {
				if err := academicterm.BindPostgreSQLAdapter(app, pool); err != nil {
					return err
				}
				if err := corestorage.BindPostgreSQLAdapter(app, pool); err != nil {
					return err
				}
				if err := schedule.BindPostgreSQLAdapter(app, pool); err != nil {
					return err
				}
				if err := knowledge.BindPostgreSQLAdapter(app, pool); err != nil {
					return err
				}
				if err := personaldocuments.BindPostgreSQLAdapter(app, pool); err != nil {
					return err
				}
				if err := reliability.BindPostgreSQLAdapter(app, pool); err != nil {
					return err
				}
				if err := identitycore.BindPostgreSQLAdapters(app, pool); err != nil {
					return err
				}
				if err := communitycore.BindPostgreSQLAdapters(app, pool); err != nil {
					return err
				}
				if err := moderation.BindPostgreSQLAdapters(app, pool); err != nil {
					return err
				}
				if err := space.BindPostgreSQLAdapter(app, pool); err != nil {
					return err
				}
				if err := richtext.BindPostgreSQLAdapter(app, pool); err != nil {
					return err
				}
				if err := mutualaid.BindPostgreSQLAdapter(app, pool); err != nil {
					return err
				}
				if err := secondhand.BindPostgreSQLAdapter(app, pool); err != nil {
					return err
				}
				if err := ai.BindPostgreSQLAdapter(app, pool); err != nil {
					return err
				}
				if err := webhook.BindPostgreSQLAdapter(app, pool); err != nil {
					return err
				}
				if err := mcp.BindPostgreSQLAdapter(app, pool); err != nil {
					return err
				}
				return message.BindPostgreSQLAdapter(app, pool)
			}
			if err := academicterm.BindMemoryAdapter(app); err != nil {
				return err
			}
			if err := corestorage.BindMemoryAdapter(app); err != nil {
				return err
			}
			if err := schedule.BindMemoryAdapter(app); err != nil {
				return err
			}
			if err := knowledge.BindMemoryAdapter(app); err != nil {
				return err
			}
			if err := personaldocuments.BindMemoryAdapter(app); err != nil {
				return err
			}
			if err := reliability.BindMemoryAdapter(app); err != nil {
				return err
			}
			if err := identitycore.BindMemoryAdapters(app); err != nil {
				return err
			}
			if err := communitycore.BindMemoryAdapters(app); err != nil {
				return err
			}
			if err := moderation.BindMemoryAdapters(app); err != nil {
				return err
			}
			if err := space.BindMemoryAdapter(app); err != nil {
				return err
			}
			if err := richtext.BindMemoryAdapter(app); err != nil {
				return err
			}
			if err := mutualaid.BindMemoryAdapter(app); err != nil {
				return err
			}
			if err := secondhand.BindMemoryAdapter(app); err != nil {
				return err
			}
			if err := ai.BindMemoryAdapter(app); err != nil {
				return err
			}
			if err := webhook.BindMemoryAdapter(app); err != nil {
				return err
			}
			if err := mcp.BindMemoryAdapter(app); err != nil {
				return err
			}
			return message.BindMemoryAdapter(app)
		}, nil),
		Modules: entries,
	})
	if err != nil {
		return nil, err
	}
	if err := appRuntime.Start(context.Background()); err != nil {
		return nil, err
	}
	// Start polling after every module has registered its durable consumers.
	outbox := reliabilityModule.Service()
	outbox.Start(context.Background())
	s.appContext = appRuntime.AppContext()
	s.modules = appRuntime.Registry()
	s.bus = events.EventBus()
	bootstrapComplete = true
	return &infrastructureBootstrap{restoredInstance: recoveryState != nil, releaseRecovery: releaseRecovery, runtime: appRuntime, outbox: outbox, modules: appRuntime.Registry(), bus: events.EventBus(), memoryBus: events.MemoryBus(), cache: appCache, metrics: metricsCollector, database: pool}, nil
}
func (b *infrastructureBootstrap) Stop() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := b.outbox.Stop(ctx); err != nil {
		log.Printf("Outbox shutdown exceeded its deadline: %v", err)
	}
	if err := b.runtime.Stop(ctx); err != nil {
		log.Printf("⚠️  模块停止失败: %v", err)
	}
	if b.database != nil {
		if b.releaseRecovery != nil {
			b.releaseRecovery()
		}
		b.database.Close()
	}
}
