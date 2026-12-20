package server

import (
	"bytes"
	"context"
	"log"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	platformruntime "github.com/campusos/CampusOS/internal/platform/runtime"
	"github.com/campusos/CampusOS/pkg/config"
)

func databaseProfileFixture(t *testing.T) *config.Config {
	t.Helper()
	t.Chdir(t.TempDir())
	for _, name := range []string{"CAMPUSOS_PLUGIN_V5_TRUST_STORE", "KNOWLEDGE_PRIVATE_KEY_DIR", "RESOURCE_DIR", "MODULE_DATA_DIR"} {
		t.Setenv(name, "")
	}
	return &config.Config{
		Deployment: config.DeploymentConfig{Environment: "test", InstanceMode: "single"},
		Auth: config.AuthConfig{
			PasswordHashEnabled: true, ChallengeActiveKeyID: "owned",
			ChallengeHMACKeys:     map[string]string{"owned": "owned-profile-challenge-signing-key"},
			ChallengeIPHashSecret: "owned-profile-challenge-ip-hash-key",
			SessionIPHashSecret:   "owned-profile-session-ip-hash-key",
			MFAActiveKeyID:        "owned", MFAEncryptionKeys: map[string]string{"owned": "owned-profile-mfa-encryption-key-material"},
		},
		Database: config.DatabaseConfig{DSN: "postgres://owned:private-sentinel%zz@invalid.test/unused"},
		Email:    config.EmailConfig{Provider: "fake", SMTPTimeout: "1s"},
		Plugin:   config.PluginConfig{DataDir: "data/plugin_data"},
		JWT:      config.JWTConfig{Secret: "owned-profile-test-secret", AccessTTL: "15m", RefreshTTL: "24h"},
		NATS:     config.NATSConfig{URL: "nats://127.0.0.1:1"},
	}
}

func TestDatabaseProfileRestrictsMemoryToExplicitLocalEnvironments(t *testing.T) {
	for _, test := range []struct {
		environment, profile string
		allowed              bool
	}{
		{"development", "", true},
		{"test", "postgresql", true},
		{"development", " MEMORY ", true},
		{"test", "memory", true},
		{"staging", "memory", false},
		{"production", "memory", false},
		{"development", "unknown", false},
	} {
		t.Run(test.environment+"/"+test.profile, func(t *testing.T) {
			cfg := databaseProfileFixture(t)
			cfg.Deployment.Environment = test.environment
			cfg.Database.Profile = test.profile
			err := validateDeployment(cfg)
			if test.allowed && err != nil {
				t.Fatal(err)
			}
			if !test.allowed && (err == nil || !strings.Contains(err.Error(), "CAMPUSOS_DATABASE_PROFILE")) {
				t.Fatalf("unsafe profile was accepted or failed for another reason: %v", err)
			}
		})
	}
}

func TestPostgreSQLFailureDoesNotCreateMemoryDatasetOrExposeDSN(t *testing.T) {
	cfg := databaseProfileFixture(t)
	var output bytes.Buffer
	previous := log.Writer()
	log.SetOutput(&output)
	t.Cleanup(func() { log.SetOutput(previous) })
	infra, err := New(cfg).startInfrastructure()
	if infra != nil || err == nil || !strings.Contains(err.Error(), "PostgreSQL is required") {
		t.Fatalf("persistent profile did not stop before module construction: infra=%v err=%v", infra != nil, err)
	}
	if strings.Contains(err.Error()+output.String(), "private-sentinel") || strings.Contains(err.Error()+output.String(), "postgres://") {
		t.Fatal("connection failure exposed the DSN")
	}
	if _, err := os.Stat("data"); !os.IsNotExist(err) {
		t.Fatal("failed persistent startup created a local dataset")
	}
}

func TestExplicitMemoryProfileStartsWithoutOpeningPostgreSQL(t *testing.T) {
	cfg := databaseProfileFixture(t)
	cfg.Database.Profile = "memory"
	// The deliberately malformed DSN would fail immediately if this profile
	// tried to connect. All files and module workers belong to this test root.
	infra, err := New(cfg).startInfrastructure()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := infra.runtime.Stop(ctx); err != nil {
			t.Error(err)
		}
		infra.releaseRecovery()
	})
	if infra.database != nil || infra.runtime.ProfileName() != platformruntime.ProfileMemory {
		t.Fatal("explicit memory profile used persistent adapters")
	}
	if _, err := os.Stat(filepath.Join("data", "plugin_data")); err != nil {
		t.Fatal("the actual module graph was not started", err)
	}
}
