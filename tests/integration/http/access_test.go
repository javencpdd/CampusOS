package http_test

import (
	"bytes"
	"crypto/rand"
	"slices"
	"testing"

	"github.com/google/uuid"

	posts "github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

func TestBoardAdministration(t *testing.T) {
	t.Parallel()
	s := start(t)
	b := s.owner(t)
	user := s.signedIn(t, s.data.Author)
	user.request(t, "GET", "/api/admin/boards", nil, 401)
	adminPath := "/api/admin/boards"
	in := posts.NewBoard{CommandID: uuid.New(), Name: " 学院交流 "}
	added := response[posts.Reference](t, b, "POST", adminPath, in, 201)
	if added.ID == uuid.Nil || added.Revision != 1 || added != response[posts.Reference](t, b, "POST", adminPath, in, 201) {
		t.Fatal("incorrect board receipt")
	}
	in.Name = "学术交流"
	b.request(t, "POST", adminPath, in, 409)
	b.request(t, "POST", adminPath, posts.NewBoard{CommandID: uuid.New(), Name: "学院交流"}, 409)
	b.request(t, "POST", adminPath, posts.NewBoard{CommandID: uuid.New(), Name: "换\n行"}, 400)
	boards := response[posts.Administration](t, b, "GET", adminPath, nil, 200)
	if len(boards.Boards) != 2 {
		t.Fatal(boards)
	}
	path := adminPath + "/" + s.data.Board.ID.String()
	edit := posts.EditBoard{CommandID: uuid.New(), ExpectedRevision: 1, Name: "学生活动", Enabled: false}
	changed := response[posts.Reference](t, b, "PUT", path, edit, 200)
	if changed.Revision != 2 || changed != response[posts.Reference](t, b, "PUT", path, edit, 200) {
		t.Fatal("incorrect edited board receipt")
	}
	b.request(t, "PUT", adminPath+"/"+added.ID.String(), edit, 409)
	user.request(t, "GET", "/api/threads/"+s.data.Shared.ID.String(), nil, 404)
	user.request(t, "POST", "/api/threads", s.thread(), 404)
	listing := response[posts.BoardList](t, user, "GET", "/api/boards", nil, 200)
	if len(listing.Items) != 1 || listing.Items[0].ID != added.ID || listing.Items[0].Name != "学院交流" {
		t.Fatal(listing)
	}
	edit.CommandID = uuid.New()
	b.request(t, "PUT", path, edit, 409)
	edit.ExpectedRevision = 2
	edit.Enabled = true
	other := edit
	other.CommandID = uuid.New()
	other.Name = "社团生活"
	if got := simultaneous(t, b, "PUT", path, edit, other); !slices.Equal(got, []int{200, 409}) {
		t.Fatal(got)
	}
	user.request(t, "GET", "/api/threads/"+s.data.Shared.ID.String(), nil, 200)
	var audits, events, version int
	err := s.pool.QueryRow(t.Context(), `SELECT (SELECT count(*) FROM audit.entries WHERE action='community.editBoard'),
 (SELECT count(*) FROM events.outbox WHERE name='community.board.changed'),revision FROM community.boards WHERE id=$1`, s.data.Board.ID).Scan(&audits, &events, &version)
	if err != nil || audits != 2 || events != 2 || version != 3 {
		t.Fatal(audits, events, version, err)
	}
}

func (s instance) provisionReviewer(t *testing.T, owner browser) browser {
	t.Helper()
	in := api.SignUp{Login: s.data.Reader.Login, DisplayName: "院系审核员", Password: rand.Text()}
	data, _ := owner.request(t, "POST", "/api/admin/accounts", in, 201)
	if bytes.Contains(data, []byte(in.Password)) || bytes.Contains(data, []byte("password")) {
		t.Fatal("credentials in response")
	}
	owner.request(t, "POST", "/api/admin/accounts", in, 409)
	b := newBrowser(t, s.root)
	b.request(t, "POST", "/api/admin/session", map[string]string{"login": in.Login, "password": in.Password}, 200)
	return b
}

func (s instance) grant(role api.Role) api.RoleChange {
	return api.RoleChange{CommandID: uuid.New(), BoardID: s.data.Board.ID, Login: s.data.Reader.Login, Role: role, Active: true}
}

func TestOwnerManagesIndependentScopes(t *testing.T) {
	t.Parallel()
	s := start(t)
	owner := s.owner(t)
	reader := s.signedIn(t, s.data.Reader)
	reviewer := s.provisionReviewer(t, owner)
	path := "/api/admin/roles"
	change := s.grant(api.Moderator)
	check := func(b browser, p string, ids ...uuid.UUID) {
		t.Helper()
		got := response[api.Scope](t, b, "GET", p, nil, 200)
		if got.Owner || !slices.Equal(got.Boards, ids) {
			t.Fatalf("scope %v expected %v", got, ids)
		}
	}
	check(reviewer, "/api/admin/scope")
	reviewer.request(t, "POST", "/api/admin/accounts", api.SignUp{Login: "extra", DisplayName: "测试", Password: rand.Text()}, 403)
	reader.request(t, "PUT", path, change, 401)
	reviewer.request(t, "GET", path, nil, 403)
	reviewer.request(t, "PUT", path, change, 403)
	change.Login = " Reader "
	ref := response[api.RoleVersion](t, owner, "PUT", path, change, 200)
	if ref.ID == uuid.Nil || ref.Revision != 1 || ref != response[api.RoleVersion](t, owner, "PUT", path, change, 200) {
		t.Fatal("bad role receipt")
	}
	check(reader, "/api/scope", s.data.Board.ID)
	check(reviewer, "/api/admin/scope")
	reviewerGrant := s.grant(api.Reviewer)
	sameKey := reviewerGrant
	sameKey.CommandID = change.CommandID
	owner.request(t, "PUT", path, sameKey, 409)
	owner.request(t, "PUT", path, reviewerGrant, 200)
	check(reviewer, "/api/admin/scope", s.data.Board.ID)
	reviewer.request(t, "GET", "/api/admin/boards", nil, 403)
	reviewer.request(t, "PUT", path, s.grant(api.Moderator), 403)
	other := s.grant(api.Moderator)
	other.BoardID = response[posts.Reference](t, owner, "POST", "/api/admin/boards", posts.NewBoard{CommandID: uuid.New(), Name: "院系活动"}, 201).ID
	owner.request(t, "PUT", path, other, 200)
	check(reviewer, "/api/admin/scope", s.data.Board.ID)
	roles := response[api.Bindings](t, owner, "GET", path, nil, 200)
	if len(roles.Items) != 3 {
		t.Fatal(roles)
	}
	revoke := change
	revoke.CommandID = uuid.New()
	revoke.ExpectedRevision = 1
	revoke.Active = false
	if got := response[api.RoleVersion](t, owner, "PUT", path, revoke, 200); got.ID != ref.ID || got.Revision != 2 {
		t.Fatal(got)
	}
	check(reader, "/api/scope", other.BoardID)
	// Replaying an old successful grant must not recreate the authorization.
	owner.request(t, "PUT", path, change, 200)
	check(reader, "/api/scope", other.BoardID)
	revoke.CommandID = uuid.New()
	owner.request(t, "PUT", path, revoke, 409)
	change.CommandID = uuid.New()
	change.ExpectedRevision = 2
	owner.request(t, "PUT", path, change, 200)
	s.exec(t, "UPDATE community.boards SET enabled=false WHERE id=$1", s.data.Board.ID)
	change.CommandID = uuid.New()
	change.Login = s.data.Author.Login
	change.ExpectedRevision = 0
	owner.request(t, "PUT", path, change, 404)
	revoke.ExpectedRevision = 3
	owner.request(t, "PUT", path, revoke, 200)
	check(reader, "/api/scope", other.BoardID)
}

func TestRoleFailuresAreAtomic(t *testing.T) {
	t.Parallel()
	s := start(t)
	b := s.owner(t)
	path := "/api/admin/roles"
	bad := s.grant(api.Owner)
	b.request(t, "PUT", path, bad, 400)
	bad.Role = api.Reviewer
	b.request(t, "PUT", path, bad, 404)
	bad.Login = s.data.Admin.Login
	b.request(t, "PUT", path, bad, 404)
	bad = s.grant(api.Moderator)
	bad.BoardID = uuid.New()
	b.request(t, "PUT", path, bad, 404)
	change := s.grant(api.Moderator)
	s.exec(t, "ALTER TABLE events.outbox ADD CONSTRAINT reject_role CHECK(name<>'identity.role.granted')")
	b.request(t, "PUT", path, change, 503)
	if len(response[api.Bindings](t, b, "GET", path, nil, 200).Items) != 0 {
		t.Fatal("grant leaked after rollback")
	}
	s.exec(t, "ALTER TABLE events.outbox DROP CONSTRAINT reject_role")
	another := change
	another.CommandID = uuid.New()
	if got := simultaneous(t, b, "PUT", path, change, another); !slices.Equal(got, []int{200, 409}) {
		t.Fatal(got)
	}
	var n int
	if err := s.pool.QueryRow(t.Context(), "SELECT count(*) FROM audit.entries WHERE action='identity.setRole'").Scan(&n); err != nil || n != 1 {
		t.Fatal(n, err)
	}
}
