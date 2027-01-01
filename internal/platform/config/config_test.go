package config

import (
	"strings"
	"testing"
	"time"
)

func TestParseAndOverrides(t *testing.T) {
	env := map[string]string{"CAMPUSOS_DATABASE_URL": "postgres://tester@localhost/clean", "CAMPUSOS_REGISTRATION": "closed", "CAMPUSOS_LOCAL_WORKERS": "off", "CAMPUSOS_SECURE_COOKIES": "true", "CAMPUSOS_HTTP_ADDR": "[::1]:0", "CAMPUSOS_DB_MAX_CONNECTIONS": "4", "CAMPUSOS_PROBE_TIMEOUT": "125ms"}
	cfg, err := parse(func(key string) (string, bool) { s, ok := env[key]; return s, ok })
	if err != nil || cfg.RegistrationOverride != "closed" || !cfg.DisableWorkers || !cfg.SecureCookies || cfg.MaxConnections != 4 || cfg.HTTPAddr != "[::1]:0" || cfg.ProbeTimeout != 125*time.Millisecond || cfg.StartTimeout != 10*time.Second {
		t.Fatalf("overrides or defaults incorrect, error = %v", err)
	}
}

func TestInvalidConfigurationIsRejectedWithoutDisclosingValues(t *testing.T) {
	for key, values := range map[string][]string{
		"CAMPUSOS_DATABASE_URL":       {"", "not-a-dsn", "http://fake@localhost/db", "postgres://host/db", "postgres://u@/db", "postgres://u@host/", "postgres://u@host/d/b", "postgres://u:private%ZZ@host/db"},
		"CAMPUSOS_ASSET_QUOTA_BYTES":  {"0", "-1", "not-an-integer", "9007199254740992"},
		"CAMPUSOS_DATA_DIR":           {"relative/path", "."},
		"CAMPUSOS_HTTP_ADDR":          {"", ":80", "127.0.0.1:99999", "[::1]", "localhost:x"},
		"CAMPUSOS_DB_MAX_CONNECTIONS": {"0", "-1", "513", "x"},
		"CAMPUSOS_LOCAL_WORKERS":      {"", "yes", "true"},
		"CAMPUSOS_REGISTRATION":       {"", "yes", "invalid"},
		"CAMPUSOS_SECURE_COOKIES":     {"", "1", "yes"},
		"CAMPUSOS_START_TIMEOUT":      {"-1s", "0", "11m", "no"},
		"CAMPUSOS_SHUTDOWN_TIMEOUT":   {"0s", "6m"},
		"CAMPUSOS_PROBE_TIMEOUT":      {"0s", "6s"},
	} {
		for _, value := range values {
			_, err := parse(func(k string) (string, bool) {
				if key == k {
					return value, true
				}
				if k == "CAMPUSOS_DATABASE_URL" {
					return "postgres://test@localhost/db", true
				}
				return "", false
			})
			if err == nil || !strings.Contains(err.Error(), key) || strings.Contains(err.Error(), "private") {
				t.Errorf("invalid %s: error = %v", key, err)
			}
		}
	}
}

func TestRegistrationDefaultsToManaged(t *testing.T) {
	for value, override := range map[string]string{"": "", "managed": "", "email": "email", "open": "open", "closed": "closed"} {
		cfg, err := parse(func(key string) (string, bool) {
			switch key {
			case "CAMPUSOS_DATABASE_URL":
				return "postgres://tester@localhost/clean", true
			case "CAMPUSOS_REGISTRATION":
				return value, value != ""
			}
			return "", false
		})
		if err != nil || cfg.RegistrationOverride != override {
			t.Errorf("registration mode %q: override=%q, err=%v", value, cfg.RegistrationOverride, err)
		}
	}
}
