// Package config loads an explicit instance configuration. It never loads a
// working directory .env file or guesses the database from another service.
package config

import (
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	MailRelay            string
	WebhookCatalog       string
	MachineCatalog       string
	ModelCatalog         string
	AdminExtensionKeys   string
	DataDir              string
	AssetQuota           int64
	WebDist              string
	AdminDist            string
	RegistrationOverride string // Empty delegates to the site owner.
	DisableWorkers       bool
	SecureCookies        bool
	HTTPAddr             string
	DatabaseURL          string
	MaxConnections       int32
	StartTimeout         time.Duration
	ShutdownTimeout      time.Duration
	ProbeTimeout         time.Duration
}

func Load() (Config, error) { return parse(os.LookupEnv) }

func parse(lookup func(string) (string, bool)) (Config, error) {
	cfg := Config{
		HTTPAddr:        "127.0.0.1:18100",
		MaxConnections:  12,
		StartTimeout:    10 * time.Second,
		ShutdownTimeout: 10 * time.Second,
		ProbeTimeout:    500 * time.Millisecond,
	}
	cfg.MailRelay, _ = lookup("CAMPUSOS_MAIL_RELAY")
	cfg.WebhookCatalog, _ = lookup("CAMPUSOS_WEBHOOK_CATALOG")
	cfg.MachineCatalog, _ = lookup("CAMPUSOS_MACHINE_CATALOG")
	cfg.ModelCatalog, _ = lookup("CAMPUSOS_MODEL_CATALOG")
	cfg.AdminExtensionKeys, _ = lookup("CAMPUSOS_ADMIN_EXTENSION_KEYS")
	cfg.WebDist, _ = lookup("CAMPUSOS_WEB_DIST")
	cfg.DataDir, _ = lookup("CAMPUSOS_DATA_DIR")
	if value, ok := lookup("CAMPUSOS_ASSET_QUOTA_BYTES"); ok {
		n, err := strconv.ParseInt(value, 10, 64)
		if err != nil || n <= 0 {
			return Config{}, errors.New("invalid CAMPUSOS_ASSET_QUOTA_BYTES")
		}
		cfg.AssetQuota = n
	}
	cfg.AdminDist, _ = lookup("CAMPUSOS_ADMIN_DIST")
	if v, ok := lookup("CAMPUSOS_LOCAL_WORKERS"); ok {
		if v != "on" && v != "off" {
			return Config{}, errors.New("CAMPUSOS_LOCAL_WORKERS must be on or off")
		}
		cfg.DisableWorkers = v == "off"
	}
	if v, ok := lookup("CAMPUSOS_REGISTRATION"); ok {
		switch v {
		case "managed":
		case "closed", "open", "email":
			cfg.RegistrationOverride = v
		default:
			return Config{}, errors.New("CAMPUSOS_REGISTRATION must be managed, email, open or closed")
		}
	}
	if v, ok := lookup("CAMPUSOS_SECURE_COOKIES"); ok {
		if v != "true" && v != "false" {
			return Config{}, errors.New("CAMPUSOS_SECURE_COOKIES must be true or false")
		}
		cfg.SecureCookies = v == "true"
	}
	cfg.DatabaseURL, _ = lookup("CAMPUSOS_DATABASE_URL")
	if addr, ok := lookup("CAMPUSOS_HTTP_ADDR"); ok {
		cfg.HTTPAddr = addr
	}
	if value, ok := lookup("CAMPUSOS_DB_MAX_CONNECTIONS"); ok {
		n, err := strconv.ParseInt(value, 10, 32)
		if err != nil {
			return Config{}, errors.New("invalid CAMPUSOS_DB_MAX_CONNECTIONS")
		}
		cfg.MaxConnections = int32(n)
	}
	for _, opt := range []struct {
		key   string
		value *time.Duration
	}{
		{"CAMPUSOS_START_TIMEOUT", &cfg.StartTimeout},
		{"CAMPUSOS_SHUTDOWN_TIMEOUT", &cfg.ShutdownTimeout},
		{"CAMPUSOS_PROBE_TIMEOUT", &cfg.ProbeTimeout},
	} {
		if value, ok := lookup(opt.key); ok {
			d, err := time.ParseDuration(value)
			if err != nil || d <= 0 {
				return Config{}, errors.New("invalid " + opt.key)
			}
			*opt.value = d
		}
	}
	if err := cfg.Validate(); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func (c Config) Validate() error {
	if c.AssetQuota < 0 || c.AssetQuota > 1<<53-1 {
		return errors.New("invalid CAMPUSOS_ASSET_QUOTA_BYTES")
	}
	if c.DataDir != "" {
		if err := c.dataRoots(); err != nil {
			return err
		}
	}
	host, port, err := net.SplitHostPort(c.HTTPAddr)
	_, portErr := strconv.ParseUint(port, 10, 16)
	if err != nil || portErr != nil || net.ParseIP(host) == nil && host != "localhost" {
		return errors.New("CAMPUSOS_HTTP_ADDR must be an explicit IP or localhost and port")
	}
	// Do not include parse errors or the supplied URL in diagnostics.
	u, err := url.Parse(c.DatabaseURL)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Hostname() == "" ||
		u.User.Username() == "" || len(u.Path) < 2 || strings.Contains(u.Path[1:], "/") || u.Fragment != "" {
		return errors.New("CAMPUSOS_DATABASE_URL must specify a PostgreSQL host, user and database")
	}
	if c.MaxConnections < 1 || c.MaxConnections > 512 {
		return errors.New("CAMPUSOS_DB_MAX_CONNECTIONS must be in 1..512")
	}
	if c.StartTimeout <= 0 || c.StartTimeout > 5*time.Minute {
		return errors.New("invalid CAMPUSOS_START_TIMEOUT")
	}
	if c.ShutdownTimeout <= 0 || c.ShutdownTimeout > 5*time.Minute {
		return errors.New("invalid CAMPUSOS_SHUTDOWN_TIMEOUT")
	}
	if c.ProbeTimeout <= 0 || c.ProbeTimeout > 5*time.Second {
		return errors.New("invalid CAMPUSOS_PROBE_TIMEOUT")
	}
	return nil
}
