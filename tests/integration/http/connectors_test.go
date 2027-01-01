package http_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/connectors/api"
	knowledge "github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

const (
	connections = "/api/admin/connectors"
	bindings    = connections + "/bindings"
	toolsPath   = "/api/machines/library"
	lookup      = toolsPath + "/search"
	readSource  = toolsPath + "/open"
	messages    = "/api/machines/messages"
)

func connectionChange(rev int64) api.Change {
	return api.Change{CommandID: uuid.New(), ExpectedRevision: rev}
}
func binding(t *testing.T, owner browser, c knowledge.Reference) api.SetBinding {
	t.Helper()
	d := response[api.Directory](t, owner, "GET", connections, nil, 200)
	if len(d.Machines) != 1 || len(d.Collections) < 1 || d.Bindings == nil {
		t.Fatal("directory", d)
	}
	m := d.Machines[0]
	return api.SetBinding{Change: connectionChange(0), Access: api.Access{MachineID: m.ID, MachineDigest: m.Digest, Protocol: "mcp", Collection: c}}
}

func TestConnectorsScopesAndReceipts(t *testing.T) {
	s, m := startMachine(t)
	owner := s.owner(t)
	reviewer := s.withReviewer(t, owner)
	c := response[knowledge.Reference](t, owner, "POST", collections, grouping("public"), 201)
	v := response[knowledge.Reference](t, owner, "POST", materials, release(c), 201)
	makeOther := func(name, audience string) (knowledge.Reference, knowledge.Reference) {
		in := grouping(audience)
		in.Name = name
		group := response[knowledge.Reference](t, owner, "POST", collections, in, 201)
		return group, response[knowledge.Reference](t, owner, "POST", materials, release(group), 201)
	}
	_, other := makeOther("不同集合", "public")
	campus, private := makeOther("校园资料", "campus")
	s.drainIndex(t)
	find := api.Search{RequestID: uuid.New(), Query: "自习室"}
	m.request(t, "GET", toolsPath, nil, 403)
	m.request(t, "POST", lookup, find, 403)
	owner.request(t, "POST", lookup, find, 401)
	reviewer.request(t, "GET", connections, nil, 403)
	reviewer.request(t, "GET", connections+"/receipts", nil, 403)
	d := response[api.Directory](t, owner, "GET", connections, nil, 200)
	if len(d.Collections) != 2 || len(d.Machines) != 1 || d.Machines[0].ID != m.id {
		t.Fatal(d)
	}
	in := binding(t, owner, c)
	reviewer.request(t, "PUT", bindings, in, 403)
	bad := in
	bad.Collection = campus
	owner.request(t, "PUT", bindings, bad, 404)
	bad = in
	bad.MachineDigest = "changed"
	owner.request(t, "PUT", bindings, bad, 409)
	bad = in
	bad.ExpectedRevision = 1
	owner.request(t, "PUT", bindings, bad, 409)
	saved := response[api.Reference](t, owner, "PUT", bindings, in, 200)
	if got := response[api.Reference](t, owner, "PUT", bindings, in, 200); got != saved || saved.Revision != 1 {
		t.Fatal(got)
	}
	bad = in
	bad.CommandID = uuid.New()
	owner.request(t, "PUT", bindings, bad, 409)
	var options api.Tools
	if err := json.Unmarshal(m.request(t, "GET", toolsPath, nil, 200), &options); err != nil || options.AllowRead {
		t.Fatal(err, options)
	}
	var hits api.Matches
	raw := m.request(t, "POST", lookup, find, 200)
	if err := json.Unmarshal(raw, &hits); err != nil || len(hits.Items) != 1 || hits.Items[0].Source.ID != v.ID || bytes.Contains(raw, []byte("自习室")) {
		t.Fatal(err, hits)
	}
	if !bytes.Equal(raw, m.request(t, "POST", lookup, find, 200)) {
		t.Fatal("unstable receipt")
	}
	changed := find
	changed.Query = "图书馆"
	m.request(t, "POST", lookup, changed, 409)
	item := api.Open{RequestID: uuid.New(), Source: hits.Items[0].Source}
	m.request(t, "POST", readSource, item, 403)
	in.Change = connectionChange(saved.Revision)
	in.AllowRead = true
	saved = response[api.Reference](t, owner, "PUT", bindings, in, 200)
	m.request(t, "POST", lookup, find, 409)
	for _, id := range []uuid.UUID{other.ID, private.ID, s.data.Shared.ID} {
		bad := item
		bad.Source.ID = id
		m.request(t, "POST", readSource, bad, 404)
	}
	var doc knowledge.Reading
	if err := json.Unmarshal(m.request(t, "POST", readSource, item, 200), &doc); err != nil || doc.Source != item.Source || doc.Body == "" {
		t.Fatal(err, doc)
	}
	find.RequestID = uuid.New()
	m.request(t, "POST", lookup, find, 200)
	owner.request(t, "POST", materials+"/"+v.ID.String()+"/withdraw", knowledge.Withdraw{Change: libraryChange(1), Collection: c}, 200)
	m.request(t, "POST", lookup, find, 404)
	m.request(t, "POST", readSource, item, 404)
	find.RequestID = uuid.New()
	if err := json.Unmarshal(m.request(t, "POST", lookup, find, 200), &hits); err != nil || hits.Items == nil || len(hits.Items) != 0 {
		t.Fatal(err, hits)
	}
	page := response[api.Page](t, owner, "GET", connections+"/receipts", nil, 200)
	if len(page.Items) != 4 || page.Items[0].Binding != saved || page.Items[0].Count != 0 || page.Items[0].CorrelationID == uuid.Nil {
		t.Fatal(page)
	}
	var data []byte
	if err := s.pool.QueryRow(t.Context(), `SELECT jsonb_agg(to_jsonb(r)) FROM connectors.receipts r`).Scan(&data); err != nil {
		t.Fatal(err)
	}
	for _, secret := range []string{m.key, "自习室", "图书馆", "办公室"} {
		if bytes.Contains(data, []byte(secret)) {
			t.Fatal("sensitive receipt")
		}
	}
}

func TestConnectorsChannelAndRevocation(t *testing.T) {
	s, m := startMachine(t)
	owner := s.owner(t)
	c := response[knowledge.Reference](t, owner, "POST", collections, grouping("public"), 201)
	in := binding(t, owner, c)
	in.Protocol = "message"
	owner.request(t, "PUT", bindings, in, 400)
	in.Channel = "school.official"
	in.AllowRead = true
	owner.request(t, "PUT", bindings, in, 400)
	in.AllowRead = false
	ref := response[api.Reference](t, owner, "PUT", bindings, in, 200)
	m.request(t, "GET", toolsPath, nil, 403)
	m.request(t, "POST", messages, api.Message{RequestID: uuid.New(), Channel: in.Channel, Text: "查找 本校\n查找 私人"}, 400)
	msg := api.Message{RequestID: uuid.New(), Text: "查找 开放时间", Channel: "other"}
	m.request(t, "POST", messages, msg, 403)
	msg.Channel = in.Channel
	first := m.request(t, "POST", messages, msg, 200)
	owner.request(t, "POST", materials, release(c), 201)
	s.drainIndex(t)
	if got := m.request(t, "POST", messages, msg, 200); !bytes.Equal(first, got) {
		t.Fatal("empty result replayed as current")
	}
	for range 20 {
		msg.RequestID = uuid.New()
		if got := m.request(t, "POST", messages, msg, 200); !bytes.Contains(got, []byte("图书馆")) || bytes.Contains(got, []byte("自习室")) {
			t.Fatal(string(got))
		}
	}
	receipts := connections + "/receipts"
	page := response[api.Page](t, owner, "GET", receipts, nil, 200)
	if len(page.Items) != 20 || page.NextCursor == "" {
		t.Fatal(page)
	}
	page = response[api.Page](t, owner, "GET", receipts+"?cursor="+page.NextCursor, nil, 200)
	if len(page.Items) != 1 || page.Items[0].Count != 0 || page.Items[0].Operation != "message" {
		t.Fatal(page)
	}
	owner.request(t, "GET", receipts+"?cursor=invalid", nil, 400)
	group := grouping("public")
	group.Change = libraryChange(c.Revision)
	group.Name = "公开新版本"
	next := response[knowledge.Reference](t, owner, "PUT", collections+"/"+c.ID.String(), group, 200)
	m.request(t, "POST", messages, msg, 404)
	d := response[api.Directory](t, owner, "GET", connections, nil, 200)
	if len(d.Bindings) != 1 || d.Bindings[0].Current {
		t.Fatal(d)
	}
	in.Change = connectionChange(ref.Revision)
	in.Collection = next
	ref = response[api.Reference](t, owner, "PUT", bindings, in, 200)
	m.request(t, "POST", messages, msg, 409)
	msg.RequestID = uuid.New()
	m.request(t, "POST", messages, msg, 200)
	path := bindings + "/" + ref.ID.String() + "/disable"
	owner.request(t, "POST", path, connectionChange(1), 409)
	owner.request(t, "POST", path, connectionChange(ref.Revision), 200)
	m.request(t, "POST", messages, msg, 403)
}
