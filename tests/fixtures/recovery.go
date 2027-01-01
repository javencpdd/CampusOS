package fixtures

import (
	_ "embed"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/campusos/CampusOS/internal/domains/identity"
	api "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/db"
)

//go:embed recovery_state.sql
var recoveryState string

// Interrupted seeds one authentic live session and representative unfinished
// rows. No worker should be running while inserting the fault fixtures.
func Interrupted(t testing.TB, pool *pgxpool.Pool) (Campus, api.Session) {
	t.Helper()
	d := db.New(pool)
	site, err := Seed(t.Context(), d)
	if err != nil {
		t.Fatal(err)
	}
	session, err := identity.New(d).SignIn(t.Context(), api.User, site.Reader.Login, site.Reader.Password)
	if err != nil {
		t.Fatal(err)
	}
	if _, err = pool.Exec(t.Context(), recoveryState); err != nil {
		t.Fatal(err)
	}
	return site, session
}
