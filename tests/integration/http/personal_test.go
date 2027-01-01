package http_test

import (
	"bytes"
	"net/http"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

func TestPersonalAuthorization(t *testing.T) {
	s, machine := startMachine(t)
	owner := s.owner(t)
	reader := s.signedIn(t, s.data.Reader)
	author := s.signedIn(t, s.data.Author)
	parent := access(api.CampusRead, api.MineWrite)
	parent.Resources.Boards.IDs = []uuid.UUID{s.data.Board.ID}
	in := issueRequest(s.data.Reader, parent)
	reader.request(t, "POST", devicesPath, in, 403)
	reader.request(t, "GET", policyPath, nil, 401)
	owner.request(t, "GET", devicesPath, nil, 401)
	save := configurePersonal(t, owner, true)
	owner.request(t, "PUT", policyPath, save, 200)
	save.CommandID = uuid.New()
	owner.request(t, "PUT", policyPath, save, 409)
	in.Password = s.data.Author.Password
	reader.request(t, "POST", devicesPath, in, 403)
	in.Password = s.data.Reader.Password
	secret := response[api.DeviceSecret](t, reader, "POST", devicesPath, in, 201)
	reader.request(t, "POST", devicesPath, in, 409)
	d := personalClient{s.root, secret.Key}
	rights := personalResponse[api.Authorization](t, d, "GET", personalBase+"/device", nil, 200)
	if !rights.Has(api.CampusRead) || !rights.Resources.Boards.Allows(s.data.Board.ID) || rights.Resources.Boards.All {
		t.Fatal("incorrect device scope")
	}
	otherSecret, other := personalDevice(t, reader, s.data.Reader, parent)
	_, ad := personalDevice(t, author, s.data.Author, parent)
	_, extra := personalDevice(t, author, s.data.Author, parent)
	child := access(api.CampusRead)
	child.Resources.Boards = parent.Resources.Boards
	inToken, token := d.exchange(t, child)
	d.request(t, "POST", exchangePath, inToken, 409)
	same := inToken
	same.CommandID = uuid.New()
	another := personalResponse[api.AccessToken](t, d, "POST", exchangePath, same, 201)
	same.CommandID = uuid.New()
	same.Authorization = parent
	d.request(t, "POST", exchangePath, same, 409)
	for _, bad := range []api.Authorization{access(api.FilesWrite), access(api.ProfileWrite), access(api.MineWrite), access(api.CampusRead)} {
		switch bad.Scopes[0] {
		case api.MineWrite:
			bad.Resources.CreatePosts = true
		case api.CampusRead:
			bad.Resources.Boards.All = true
		}
		d.request(t, "POST", exchangePath, api.Exchange{CommandID: uuid.New(), GrantID: uuid.New(), Authorization: bad}, 403)
	}
	bad := access(api.CampusRead)
	bad.Resources.Boards.IDs = []uuid.UUID{uuid.New()}
	d.request(t, "POST", exchangePath, api.Exchange{CommandID: uuid.New(), GrantID: uuid.New(), Authorization: bad}, 403)
	for _, scopes := range [][]string{{}, {"admin"}, {api.MineWrite, api.MineWrite}} {
		invalid := issueRequest(s.data.Reader, access(scopes...))
		reader.request(t, "POST", devicesPath, invalid, 400)
	}
	info := personalResponse[api.PersonalSessionInfo](t, token, "GET", personalSession, nil, 200)
	if info.Version != "v1" || info.SiteID == uuid.Nil || info.AccountID != s.data.Reader.Account.ID || info.GrantID != inToken.GrantID || info.DeviceID != secret.ID || !info.Has(api.CampusRead) || info.Has(api.MineWrite) {
		t.Fatal("wrong principal")
	}
	machine.request(t, "GET", personalSession, nil, 401)
	for _, c := range []personalClient{d, token} {
		for _, path := range []string{machinePath, "/api/threads", policyPath, devicesPath} {
			c.request(t, "GET", path, nil, 401)
		}
	}
	reader.request(t, "GET", personalSession, nil, 401)
	d.request(t, "GET", personalSession, nil, 401)
	token.request(t, "GET", personalBase+"/device", nil, 401)
	token.request(t, "POST", exchangePath, inToken, 401)
	token.request(t, "GET", personalSession+"?access_token=no", nil, 400)
	for _, alter := range []func(*http.Request){
		func(r *http.Request) { r.Header.Add("Cookie", "campusos_user=unused") },
		func(r *http.Request) { r.Header.Add("Origin", "https://example.invalid") },
		func(r *http.Request) { r.Header.Add("Authorization", "Bearer "+d.key) },
		func(r *http.Request) { r.Header.Del("Authorization") },
	} {
		token.request(t, "GET", personalSession, nil, 401, alter)
	}
	items := response[api.Devices](t, reader, "GET", devicesPath, nil, 200)
	if len(items.Items) != 2 || !items.Enabled {
		t.Fatal("devices of different members merged")
	}
	raw, _ := reader.request(t, "GET", devicesPath, nil, 200)
	if bytes.Contains(raw, []byte(secret.Key)) || !bytes.Contains(raw, []byte("identity.personalSession")) || bytes.Contains(raw, []byte("digest")) {
		t.Fatal("incorrect metadata")
	}
	path := devicesPath + "/" + secret.ID.String()
	author.request(t, "DELETE", path, nil, 404)
	rotate := api.RotateDevice{CommandID: uuid.New(), ExpectedRevision: 1, Password: s.data.Author.Password}
	author.request(t, "POST", path+"/rotate", rotate, 404)
	grantPath := personalBase + "/grants/" + inToken.GrantID.String()
	ad.request(t, "DELETE", grantPath, nil, 204)
	token.request(t, "GET", personalSession, nil, 200)
	d.request(t, "DELETE", grantPath, nil, 204)
	d.request(t, "DELETE", grantPath, nil, 204)
	token.request(t, "GET", personalSession, nil, 401)
	personalClient{s.root, another.AccessToken}.request(t, "GET", personalSession, nil, 401)
	inToken.CommandID = uuid.New()
	d.request(t, "POST", exchangePath, inToken, 409)
	ad.request(t, "POST", exchangePath, inToken, 409)
	old, oldToken := d.exchange(t, child)
	rotate.CommandID = uuid.New()
	rotate.Password = s.data.Reader.Password
	renewed := response[api.DeviceSecret](t, reader, "POST", path+"/rotate", rotate, 200)
	if renewed.ID != secret.ID || !secret.ExpiresAt.Equal(renewed.ExpiresAt) || secret.Key == renewed.Key || renewed.Revision != 2 {
		t.Fatal("rotation changed the device, deadline or retained the proof")
	}
	reader.request(t, "POST", path+"/rotate", rotate, 409)
	rotate.CommandID = uuid.New()
	reader.request(t, "POST", path+"/rotate", rotate, 409)
	oldToken.request(t, "GET", personalSession, nil, 401)
	d.request(t, "POST", exchangePath, old, 401)
	rotated := personalClient{s.root, renewed.Key}
	old.CommandID = uuid.New()
	rotated.request(t, "POST", exchangePath, old, 409)
	_, newToken := rotated.exchange(t, child)
	reader.request(t, "DELETE", path, nil, 204)
	reader.request(t, "DELETE", path, nil, 204)
	newToken.request(t, "GET", personalSession, nil, 401)
	_, ot := other.exchange(t, child)
	if otherSecret.ID == secret.ID {
		t.Fatal("duplicate device ID")
	}
	other.request(t, "DELETE", personalBase+"/device", nil, 204)
	ot.request(t, "GET", personalSession, nil, 401)
	_, at := ad.exchange(t, child)
	_, et := extra.exchange(t, child)
	author.request(t, "POST", devicesPath+"/revoke-all", api.RevokeAll{CommandID: uuid.New()}, 200)
	at.request(t, "GET", personalSession, nil, 401)
	et.request(t, "GET", personalSession, nil, 401)
	for _, table := range []string{"identity.personal_keys", "identity.personal_tokens", "identity.personal_grants", "identity.personal_usage", "audit.entries", "events.outbox", "commands.receipts"} {
		var leaked bool
		if err := s.pool.QueryRow(t.Context(), "SELECT EXISTS(SELECT FROM "+table+" AS r WHERE strpos(row_to_json(r)::text,$1)>0 OR strpos(row_to_json(r)::text,$2)>0 OR strpos(row_to_json(r)::text,$3)>0)", secret.Key, token.key, in.Password).Scan(&leaked); err != nil || leaked {
			t.Fatal("secret in", table, err)
		}
	}
}

func TestPersonalExpirationAndRevocation(t *testing.T) {
	t.Parallel()
	s := start(t)
	owner := s.owner(t)
	configurePersonal(t, owner, true)
	b := s.signedIn(t, s.data.Reader)
	scope := access(api.ProfileRead)
	issue := func() (api.DeviceSecret, personalClient, personalClient) {
		secret, d := personalDevice(t, b, s.data.Reader, scope)
		_, token := d.exchange(t, scope)
		return secret, d, token
	}
	secret, d, token := issue()
	s.exec(t, "UPDATE identity.personal_tokens SET issued_at=now()-interval '10 minutes',expires_at=now()-interval '1 minute'")
	token.request(t, "GET", personalSession, nil, 401)
	_, token = d.exchange(t, scope)
	s.exec(t, "UPDATE identity.personal_keys SET created_at=now()-interval '2 days', expires_at=now()-interval '1 day' WHERE id=$1", secret.ID)
	token.request(t, "GET", personalSession, nil, 401)
	d.request(t, "DELETE", personalBase+"/device", nil, 401)
	_, d, token = issue()
	configurePersonal(t, owner, false)
	token.request(t, "GET", personalSession, nil, 401)
	b.request(t, "GET", devicesPath, nil, 200)
	b.request(t, "POST", devicesPath, issueRequest(s.data.Reader, scope), 403)
	configurePersonal(t, owner, true)
	d.request(t, "DELETE", personalBase+"/device", nil, 401)
	token.request(t, "GET", personalSession, nil, 401)
	_, d, token = issue()
	target := s.data.Reader.Account.ID
	emerg := api.EmergencyRevoke{RevokeAll: api.RevokeAll{CommandID: uuid.New()}, Password: s.data.Reader.Password, Reason: "suspected-leak"}
	url := policyPath + "/users/" + target.String() + "/revoke"
	owner.request(t, "POST", url, emerg, 403)
	emerg.Password = s.data.Admin.Password
	owner.request(t, "POST", url, emerg, 200)
	token.request(t, "GET", personalSession, nil, 401)
	d.request(t, "DELETE", personalBase+"/device", nil, 401)
	_, d, token = issue()
	for _, state := range []bool{false, true} {
		s.exec(t, "UPDATE identity.accounts SET enabled=$1 WHERE id=$2", state, target)
		token.request(t, "GET", personalSession, nil, 401)
	}
	d.request(t, "DELETE", personalBase+"/device", nil, 401)
	_, d, token = issue()
	s.exec(t, "UPDATE identity.accounts SET password_hash=(SELECT password_hash FROM identity.accounts WHERE id=$1) WHERE id=$2", s.data.Author.Account.ID, target)
	token.request(t, "GET", personalSession, nil, 401)
	d.request(t, "DELETE", personalBase+"/device", nil, 401)
}

func TestPersonalBudgets(t *testing.T) {
	t.Parallel()
	s := start(t)
	owner := s.owner(t)
	configurePersonal(t, owner, true, func(b *api.PersonalBudget) { b.Reads = 1; b.Writes = 2 })
	member := s.signedIn(t, s.data.Reader)
	auth := access(api.ProfileRead)
	_, d := personalDevice(t, member, s.data.Reader, auth)
	_, other := personalDevice(t, member, s.data.Reader, auth)
	_, a := d.exchange(t, auth)
	_, b := other.exchange(t, auth)
	a.request(t, "GET", personalSession, nil, 200)
	b.request(t, "GET", personalSession, nil, 429)
	d.request(t, "POST", exchangePath, api.Exchange{Authorization: auth, CommandID: uuid.New(), GrantID: uuid.New()}, 429)
	state := response[api.PersonalSettings](t, owner, "GET", policyPath, nil, 200)
	if state.Requests != 5 || state.Rejected != 2 || state.ActiveDevices != 2 {
		t.Fatalf("bad summary %+v", state)
	}
	d.request(t, "DELETE", personalBase+"/device", nil, 204)
	settings := response[api.PersonalSettings](t, owner, "GET", policyPath, nil, 200)
	if settings.ActiveDevices != 1 {
		t.Fatal("write rate limit prevented revocation")
	}
	for i := 0; i < 9; i++ {
		personalDevice(t, member, s.data.Reader, auth)
	}
	member.request(t, "POST", devicesPath, issueRequest(s.data.Reader, auth), 429)
	invalid := issueRequest(s.data.Reader, auth)
	invalid.Label = strings.Repeat("人", 61)
	member.request(t, "POST", devicesPath, invalid, 400)
}

func TestPersonalReauthenticationBudget(t *testing.T) {
	t.Parallel()
	s := start(t)
	configurePersonal(t, s.owner(t), true)
	b := s.signedIn(t, s.data.Reader)
	s.exec(t, `INSERT INTO identity.personal_attempts(account_id,attempts) VALUES($1,19)`, s.data.Reader.Account.ID)
	in := issueRequest(s.data.Reader, access(api.ProfileRead))
	in.Password = s.data.Author.Password
	b.request(t, "POST", devicesPath, in, 403)
	in.Password = s.data.Reader.Password
	s.signedIn(t, s.data.Reader).request(t, "POST", devicesPath, in, 429)
	s.exec(t, `UPDATE identity.personal_attempts SET started_at=now()-interval '2 minutes'`)
	b.request(t, "POST", devicesPath, in, 201)
}
