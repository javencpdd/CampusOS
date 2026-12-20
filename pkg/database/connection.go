package database

import (
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5/pgxpool"
)

var ErrExplicitTarget = errors.New("database.explicit_target_required")
var ErrMaintenanceProfile = errors.New("database.maintenance_requires_postgresql")

var ErrConnection = errors.New("database.connection_invalid")
var ErrConnectionConflict = errors.New("database.connection_conflict")

// Connection is a resolved deployment connection. DSN and Password are private
// credentials: callers must never serialize this value or include it in errors.
type Connection struct {
	DSN        string `json:"-"`
	Host       string
	Port       uint16
	Database   string
	User       string
	Password   string `json:"-"`
	parsed     *pgxpool.Config
	settings   map[string]string
	clientBase []string
}

// ResolveConnection uses explicit DSN or the legacy fields, with identical
// defaults for API and maintenance. Explicit legacy fields must agree with an
// explicit DSN. The lookup owns process/file precedence and never changes env.
func ResolveConnection(get func(string, string) string) (Connection, error) {
	dsn := get("DATABASE_DSN", "")
	if dsn == "" {
		port := get("DB_PORT", get("POSTGRES_PORT", "5432"))
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 {
			return Connection{}, ErrConnection
		}
		host := get("DB_HOST", "localhost")
		q := url.Values{"sslmode": []string{get("PGSSLMODE", "disable")}}
		if strings.HasPrefix(host, "/") {
			q.Set("host", host)
			host = ""
		} else {
			host = net.JoinHostPort(strings.Trim(host, "[]"), port)
		}
		u := url.URL{Scheme: "postgres", Host: host, User: url.UserPassword(get("DB_USER", "campusos"), get("DB_PASSWORD", get("POSTGRES_PASSWORD", "campusos_dev"))), Path: "/" + get("DB_NAME", "campusos"), RawQuery: q.Encode()}
		return ParseConnection(u.String())
	}
	c, err := ParseConnection(dsn)
	if err != nil {
		return Connection{}, err
	}
	conflicts := []string{}
	if value := get("DB_HOST", ""); value != "" {
		matches := sameHost(value, c.Host)
		for _, f := range c.parsed.ConnConfig.Fallbacks {
			matches = matches && sameHost(value, f.Host)
		}
		if !matches {
			conflicts = append(conflicts, "DB_HOST")
		}
	}
	if value := get("DB_PORT", get("POSTGRES_PORT", "")); value != "" {
		n, e := strconv.ParseUint(value, 10, 16)
		matches := e == nil && n > 0 && uint16(n) == c.Port
		for _, f := range c.parsed.ConnConfig.Fallbacks {
			matches = matches && uint16(n) == f.Port
		}
		if !matches {
			conflicts = append(conflicts, "DB_PORT")
		}
	}
	for _, field := range []struct{ key, value string }{{"DB_USER", c.User}, {"DB_NAME", c.Database}} {
		if value := get(field.key, ""); value != "" && value != field.value {
			conflicts = append(conflicts, field.key)
		}
	}
	if value := get("DB_PASSWORD", get("POSTGRES_PASSWORD", "")); value != "" && value != c.Password {
		conflicts = append(conflicts, "DB_PASSWORD")
	}
	if len(conflicts) > 0 {
		return Connection{}, fmt.Errorf("%w: %s", ErrConnectionConflict, strings.Join(conflicts, ","))
	}
	return c, nil
}

func sameHost(a, b string) bool {
	if strings.HasPrefix(a, "/") || strings.HasPrefix(b, "/") {
		return a == b
	}
	return strings.EqualFold(strings.Trim(a, "[]"), strings.Trim(b, "[]"))
}

func ParseConnection(dsn string) (Connection, error) {
	if strings.TrimSpace(dsn) == "" || strings.ContainsRune(dsn, 0) {
		return Connection{}, ErrConnection
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return Connection{}, ErrConnection
	}
	c := cfg.ConnConfig
	if c.Database == "" {
		c.Database = c.User
	}
	for _, value := range []string{c.Host, c.Database, c.User, c.Password} {
		if strings.ContainsRune(value, 0) {
			return Connection{}, ErrConnection
		}
	}
	settings, err := snapshotConnectionSettings(dsn)
	if err != nil {
		return Connection{}, err
	}
	return Connection{DSN: dsn, Host: c.Host, Port: c.Port, Database: c.Database, User: c.User, Password: c.Password, parsed: cfg, settings: settings, clientBase: clientBaseEnvironment()}, nil
}

// Keyword conninfo follows libpq's single-quote and backslash rules. Parsing
// precedes pgx validation, and all errors deliberately exclude the input.
func parseConnectionSettings(s string) ([][2]string, error) {
	pairs := [][2]string{}
	for i := 0; i < len(s); {
		for i < len(s) && unicode.IsSpace(rune(s[i])) {
			i++
		}
		if i == len(s) {
			break
		}
		start := i
		for i < len(s) && s[i] != '=' && !unicode.IsSpace(rune(s[i])) {
			i++
		}
		key := s[start:i]
		for i < len(s) && unicode.IsSpace(rune(s[i])) {
			i++
		}
		if key == "" || i == len(s) || s[i] != '=' {
			return nil, ErrConnection
		}
		i++
		for i < len(s) && unicode.IsSpace(rune(s[i])) {
			i++
		}
		var value strings.Builder
		quoted := i < len(s) && s[i] == '\''
		if quoted {
			i++
		}
		closed := !quoted
		for i < len(s) {
			ch := s[i]
			if ch == '\\' {
				i++
				if i == len(s) {
					return nil, ErrConnection
				}
				value.WriteByte(s[i])
				i++
				continue
			}
			if quoted && ch == '\'' {
				i++
				closed = true
				break
			}
			if !quoted && unicode.IsSpace(rune(ch)) {
				break
			}
			value.WriteByte(ch)
			i++
		}
		if !closed {
			return nil, ErrConnection
		}
		pairs = append(pairs, [2]string{key, value.String()})
	}
	return pairs, nil
}
