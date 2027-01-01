package http_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/google/uuid"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/tests/fixtures"
)

// Exercises the desktop application services against two actual sites. The
// process is given only literal loopback origins and disposable client keys.
func TestPersonalDesktop(t *testing.T) {
	if os.Getenv("CAMPUSOS_RUN_DESKTOP") != "1" {
		t.Skip("make desktop-integration runs the real-site desktop scenarios")
	}
	primary, other := startConfigured(t, pause), startConfigured(t, pause)
	for _, s := range []instance{primary, other} {
		configurePersonal(t, s.owner(t), true, func(b *api.PersonalBudget) { b.Reads = 500; b.Writes = 110; b.Searches = 90 })
		author := s.signedIn(t, s.data.Author)
		author.request(t, "POST", "/api/threads", forum.NewThread{
			CommandID: uuid.New(), BoardID: s.data.Board.ID, Title: "考研自习", Body: "周末自习室开放", Visibility: forum.Members, Tags: []string{"校园"},
		}, 201)
		s.drainIndex(t)
	}
	var keys []string
	var fixturesIn []map[string]string
	issue := func(s instance, p fixtures.Person) {
		auth := fileGrant()
		auth.Scopes = append(auth.Scopes, api.CampusRead, api.MineRead, api.MineWrite, api.ProfileRead, api.ProfileWrite)
		auth.Resources.Boards.IDs = []uuid.UUID{s.data.Board.ID}
		auth.Resources.CreatePosts = true
		secret, _ := personalDevice(t, s.signedIn(t, p), p, auth)
		keys = append(keys, secret.Key)
		fixturesIn = append(fixturesIn, map[string]string{"origin": s.root, "key": secret.Key, "board": s.data.Board.ID.String()})
	}
	issue(primary, primary.data.Author)
	issue(primary, primary.data.Reader)
	issue(other, other.data.Author)
	issue(primary, primary.data.Author) // Same account, independent device and child grants.
	data, err := json.Marshal(fixturesIn)
	if err != nil {
		t.Fatal(err)
	}
	const desktop = "apps/windows/tests/Checks/bin/Release/net10.0/CampusOS.Checks.dll"
	runPersonalTool(t, desktop, "--decline-import", "DESKTOP_REVIEW_OK", data, keys...)
	for _, site := range []instance{primary, other} {
		var grants, tokens int
		if err := site.pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM identity.personal_grants),
 (SELECT count(*) FROM identity.personal_tokens)`).Scan(&grants, &tokens); err != nil || grants != 0 || tokens != 0 {
			t.Fatalf("cancelled import issued credentials: grants=%d tokens=%d error=%v", grants, tokens, err)
		}
	}
	runPersonalTool(t, desktop, "--forum", "DESKTOP_FORUM_OK", data, keys...)
	for i, f := range fixturesIn {
		expected := 401
		// The third client simulated a disconnect without a working network.
		// The server authorization must remain active until revoked by the user.
		if i == 2 {
			expected = 200
		}
		c := personalClient{f["origin"], f["key"]}
		c.request(t, "GET", personalBase+"/device", nil, expected)
		if i == 2 {
			c.request(t, "DELETE", personalBase+"/device", nil, 204)
		}
	}
}
