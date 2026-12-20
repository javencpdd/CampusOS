package database

import (
	"net/url"
	"os"
	"os/user"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"unicode"

	"github.com/jackc/pgservicefile"
	"github.com/jackc/pgx/v5/pgxpool"
)

// These are the deployment inputs understood by the pinned pgx parser. Capture
// them once, then expand service settings so child clients never reselect a DB.
var postgresEnvironment = map[string]string{
	"PGHOST": "host", "PGPORT": "port", "PGDATABASE": "dbname", "PGUSER": "user",
	"PGPASSWORD": "password", "PGPASSFILE": "passfile", "PGAPPNAME": "application_name",
	"PGCONNECT_TIMEOUT": "connect_timeout", "PGSSLMODE": "sslmode", "PGSSLKEY": "sslkey",
	"PGSSLCERT": "sslcert", "PGSSLSNI": "sslsni", "PGSSLROOTCERT": "sslrootcert",
	"PGSSLPASSWORD": "sslpassword", "PGSSLNEGOTIATION": "sslnegotiation",
	"PGTARGETSESSIONATTRS": "target_session_attrs", "PGSERVICE": "service",
	"PGSERVICEFILE": "servicefile", "PGOPTIONS": "options",
}

func snapshotConnectionSettings(dsn string) (map[string]string, error) {
	environment := map[string]string{}
	for variable, key := range postgresEnvironment {
		if value := os.Getenv(variable); value != "" {
			environment[key] = value
		}
	}
	explicit := map[string]string{}
	if strings.HasPrefix(dsn, "postgres://") || strings.HasPrefix(dsn, "postgresql://") {
		u, err := url.Parse(dsn)
		if err != nil {
			return nil, ErrConnection
		}
		for key, values := range u.Query() {
			if len(values) > 0 {
				explicit[key] = values[0]
			}
		}
	} else {
		pairs, err := parseConnectionSettings(dsn)
		if err != nil {
			return nil, err
		}
		for _, pair := range pairs {
			key := pair[0]
			if key == "database" {
				key = "dbname"
			}
			explicit[key] = pair[1]
		}
	}
	service, serviceFile := environment["service"], environment["servicefile"]
	if value, ok := explicit["service"]; ok {
		service = value
	}
	if value, ok := explicit["servicefile"]; ok {
		serviceFile = value
	}
	if service != "" {
		if serviceFile == "" {
			account, err := user.Current()
			if err != nil {
				return nil, ErrConnection
			}
			serviceFile = filepath.Join(account.HomeDir, ".pg_service.conf")
		}
		file, err := pgservicefile.ReadServicefile(serviceFile)
		if err != nil {
			return nil, ErrConnection
		}
		entry, err := file.GetService(service)
		if err != nil {
			return nil, ErrConnection
		}
		for key, value := range entry.Settings {
			if key == "database" {
				key = "dbname"
			}
			environment[key] = value
		}
	}
	for key, value := range explicit {
		environment[key] = value
	}
	return environment, nil
}

func clientBaseEnvironment() []string {
	values := []string{"LANG=C.UTF-8"}
	for _, key := range []string{"PATH", "HOME", "SYSTEMROOT", "WINDIR", "USERPROFILE", "APPDATA"} {
		if value := os.Getenv(key); value != "" {
			values = append(values, key+"="+value)
		}
	}
	return values
}

func pgxOnlySetting(key string) bool {
	return strings.HasPrefix(key, "pool_") || key == "statement_cache_capacity" ||
		key == "description_cache_capacity" || key == "default_query_exec_mode"
}

func (c Connection) endpoints() (string, string) {
	hosts, ports := []string{}, []string{}
	add := func(host string, port uint16) {
		p := strconv.Itoa(int(port))
		// TLS allow/prefer adds a second attempt at the same endpoint.
		if len(hosts) > 0 && hosts[len(hosts)-1] == host && ports[len(ports)-1] == p {
			return
		}
		hosts, ports = append(hosts, host), append(ports, p)
	}
	add(c.Host, c.Port)
	for _, fallback := range c.parsed.ConnConfig.Fallbacks {
		add(fallback.Host, fallback.Port)
	}
	return strings.Join(hosts, ","), strings.Join(ports, ",")
}

// PGXDSN keeps driver/pool options for the API. ClientDSN translates runtime
// parameters to libpq startup options. Both pin the same parsed endpoint list,
// identity and database, and supply both passwords only through the environment.
func (c Connection) PGXDSN() (string, error)    { return c.connectionString(false) }
func (c Connection) ClientDSN() (string, error) { return c.connectionString(true) }

// ContainerDSN keeps the same session settings but uses the selected container's
// local PostgreSQL endpoint, whose database identity VerifyContainer proves.
func (c Connection) ContainerDSN() (string, error) {
	client, err := c.ClientDSN()
	if err != nil {
		return "", err
	}
	pairs, err := parseConnectionSettings(client)
	if err != nil {
		return "", err
	}
	values := map[string]string{}
	for _, pair := range pairs {
		switch pair[0] {
		case "dbname", "user", "options", "application_name":
			values[pair[0]] = pair[1]
		}
	}
	return connectionSettingsString(values), nil
}

func (c Connection) connectionString(libpq bool) (string, error) {
	if c.parsed == nil {
		return "", ErrConnection
	}
	values := map[string]string{}
	for key, value := range c.settings {
		if key == "database" || key == "password" || key == "sslpassword" || key == "service" || key == "servicefile" || key == "passfile" || libpq && pgxOnlySetting(key) {
			continue
		}
		values[key] = value
	}
	values["host"], values["port"] = c.endpoints()
	values["dbname"], values["user"] = c.Database, c.User
	if _, ok := values["sslmode"]; !ok {
		values["sslmode"] = "prefer"
	}
	if libpq {
		options := c.parsed.ConnConfig.RuntimeParams["options"]
		keys := make([]string, 0, len(c.parsed.ConnConfig.RuntimeParams))
		for key := range c.parsed.ConnConfig.RuntimeParams {
			keys = append(keys, key)
		}
		sort.Strings(keys)
		for _, key := range keys {
			value := c.parsed.ConnConfig.RuntimeParams[key]
			delete(values, key)
			switch key {
			case "options":
			case "application_name", "replication":
				values[key] = value
			default:
				if !runtimeSettingName(key) {
					return "", ErrConnection
				}
				options += " -c " + optionArgument(key+"="+value)
			}
		}
		if strings.TrimSpace(options) != "" {
			values["options"] = options
		}
		for _, key := range []string{"min_protocol_version", "max_protocol_version"} {
			if value, ok := values[key]; ok {
				delete(values, key)
				values["ssl_"+key] = value
			}
		}
	}
	return connectionSettingsString(values), nil
}

func runtimeSettingName(key string) bool {
	if key == "" {
		return false
	}
	for _, char := range key {
		if !(char == '_' || char == '.' || char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z' || char >= '0' && char <= '9') {
			return false
		}
	}
	return true
}

func optionArgument(value string) string {
	var out strings.Builder
	for _, char := range value {
		if char == '\\' || unicode.IsSpace(char) {
			out.WriteByte('\\')
		}
		out.WriteRune(char)
	}
	return out.String()
}

func connectionSettingsString(values map[string]string) string {
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+quoteConnectionValue(values[key]))
	}
	return strings.Join(parts, " ")
}

// ClientSettings clears libpq's ambient selectors; all non-secret connection
// options are already frozen in the DSN. The returned copy is private custody.
func (c Connection) ClientSettings() map[string]string {
	values := map[string]string{}
	for variable := range postgresEnvironment {
		values[variable] = ""
	}
	for _, variable := range []string{"PGHOSTADDR", "PGREQUIRESSL", "PGGSSENCMODE", "PGCHANNELBINDING", "PGREQUIREAUTH", "PGCLIENTENCODING", "PGDATESTYLE", "PGTZ", "PGGEQO"} {
		values[variable] = ""
	}
	values["PGHOST"], values["PGPORT"] = c.endpoints()
	values["PGDATABASE"], values["PGUSER"], values["PGPASSWORD"] = c.Database, c.User, c.Password
	values["PGSSLPASSWORD"] = c.settings["sslpassword"]
	return values
}

func (c Connection) ClientEnvironment() []string {
	values := append([]string(nil), c.clientBase...)
	settings := c.ClientSettings()
	keys := make([]string, 0, len(settings))
	for key := range settings {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	for _, key := range keys {
		if settings[key] != "" {
			values = append(values, key+"="+settings[key])
		}
	}
	return values
}

// CheckPool rejects a DSN/env change before a maintenance subprocess can touch
// another target. The pool and child must share the resolved deployment target.
func (c Connection) CheckPool(pool *pgxpool.Pool) error {
	if pool == nil || c.parsed == nil {
		return ErrConnection
	}
	a, b := c.parsed.ConnConfig, pool.Config().ConnConfig
	databaseName := b.Database
	if databaseName == "" {
		databaseName = b.User
	}
	if a.Host != b.Host || a.Port != b.Port || a.Database != databaseName || a.User != b.User || a.Password != b.Password || len(a.Fallbacks) != len(b.Fallbacks) {
		return ErrConnectionConflict
	}
	for i, f := range a.Fallbacks {
		if f.Host != b.Fallbacks[i].Host || f.Port != b.Fallbacks[i].Port {
			return ErrConnectionConflict
		}
	}
	return nil
}
