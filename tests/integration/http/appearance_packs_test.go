package http_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/appearance/api"
	"github.com/campusos/CampusOS/sdk/theme"
)

const packsPath = styleAdmin + "/packs"
const changePath = styleAdmin + "/changes"
const draftPath = styleAdmin + "/draft"
const defaultsPath = styleAdmin + "/default"

func packFor(target string) api.Install {
	return api.Install{Edit: api.Edit{Pack: theme.New(target, "annual")}, CommandID: uuid.New()}
}
func chooseTheme(target, id string, rev int64) api.Select {
	return api.Select{ThemeID: id, Target: target, ExpectedRevision: rev, CommandID: uuid.New()}
}
func incarnation(id string, rev int64) string {
	return fmt.Sprintf("/edition?themeId=%s&revision=%d", id, rev)
}

func TestAppearancePackPermissionsAndTargets(t *testing.T) {
	t.Parallel()
	s := start(t)
	guest := newBrowser(t, s.root)
	owner := s.owner(t)
	reviewer := s.withReviewer(t, owner)
	guest.request(t, "GET", styleAdmin+"/console", nil, 401)
	reviewer.request(t, "GET", draftPath, nil, 403)
	for i, target := range []string{theme.Web, theme.Space, theme.Admin} {
		in := packFor(target)
		in.Pack.Name = target
		reviewer.request(t, "POST", packsPath, in, 403)
		ref := response[api.Reference](t, owner, "POST", packsPath, in, 200)
		id := ref.ID.String()
		again := in
		again.CommandID = uuid.New()
		owner.request(t, "POST", packsPath, again, 409)
		owner.request(t, "PUT", defaultsPath, chooseTheme("invalid", id, 1), 400)
		other := theme.Web
		if target == theme.Web {
			other = theme.Admin
		}
		owner.request(t, "PUT", defaultsPath, chooseTheme(other, id, int64(i+1)), 404)
		choice := chooseTheme(target, id, int64(i+1))
		reviewer.request(t, "PUT", defaultsPath, choice, 403)
		owner.request(t, "PUT", defaultsPath, choice, 200)
		reviewer.request(t, "GET", styleAdmin+incarnation(id, 1), nil, 403)
		reviewer.request(t, "GET", styleAdmin+"/history?themeId="+id, nil, 403)
		if target == theme.Admin {
			guest.request(t, "GET", stylePublic+incarnation(id, 1), nil, 404)
			out := response[api.Selected](t, reviewer, "GET", styleAdmin+"/console", nil, 200)
			if len(out.Packs) != 1 || !reflect.DeepEqual(out.Packs[0], in.Pack) {
				t.Fatal(out)
			}
			data, _ := guest.request(t, "GET", stylePublic, nil, 200)
			if bytes.Contains(data, []byte(id)) || bytes.Contains(data, []byte("admin")) {
				t.Fatal("console leaked to guests")
			}
			owner.request(t, "POST", changePath, api.Change{ThemeID: id, ExpectedRevision: 1, CommandID: uuid.New(), Action: "disable"}, 200)
			if out = response[api.Selected](t, reviewer, "GET", styleAdmin+"/console", nil, 200); len(out.Packs) != 0 {
				t.Fatal(out)
			}
		} else {
			out := response[theme.Pack](t, guest, "GET", stylePublic+incarnation(id, 1), nil, 200)
			if !reflect.DeepEqual(out, in.Pack) {
				t.Fatal(out)
			}
		}
		palette := style()
		palette.ThemeID, palette.ExpectedRevision = id, 1
		owner.request(t, "POST", publishTheme, palette, 409)
	}
	cat := response[api.Catalog](t, guest, "GET", stylePublic, nil, 200)
	if len(cat.Themes) != 2 || cat.AdminThemeID != "" || cat.ThemeID == "" || cat.SpaceThemeID == "" || cat.SpaceThemeID == cat.ThemeID {
		t.Fatal(cat)
	}
}

func TestAppearancePackWaitingUpdateConflicts(t *testing.T) {
	t.Parallel()
	s := start(t)
	b := s.owner(t)
	in := packFor(theme.Web)
	ref := response[api.Reference](t, b, "POST", packsPath, in, 200)
	in.ThemeID, in.BaseRevision, in.Pack.Version = ref.ID.String(), 1, "1.0.1"
	update := func() <-chan int {
		next := in
		next.CommandID = uuid.New()
		return sendCommand(t, b, "POST", packsPath, next, nil)
	}
	// Both statements must start before the winning transaction advances the revision.
	a, z := s.orderedOnRow(t, "SELECT id FROM appearance.themes WHERE id=$1 FOR UPDATE", ref.ID, update, update)
	if a != 200 || z != 409 {
		t.Fatalf("expected success then conflict, got %d and %d", a, z)
	}
}

func TestAppearancePackVersionStateAndHistory(t *testing.T) {
	t.Parallel()
	s := start(t)
	b := s.owner(t)
	in := packFor(theme.Web)
	first := response[api.Reference](t, b, "POST", packsPath, in, 200)
	if first != response[api.Reference](t, b, "POST", packsPath, in, 200) {
		t.Fatal("replay changed identity")
	}
	id := first.ID.String()
	in.ThemeID, in.BaseRevision, in.CommandID = id, 1, uuid.New()
	b.request(t, "POST", packsPath, in, 409)
	in.Pack.Version = "1.0.1"
	alt := in
	alt.CommandID = uuid.New()
	if statuses := simultaneous(t, b, "POST", packsPath, in, alt); !slices.Equal(statuses, []int{200, 409}) {
		t.Fatal(statuses)
	}
	b.request(t, "GET", stylePublic+incarnation(id, 1), nil, 404)
	b.request(t, "GET", stylePublic+incarnation(id, 2), nil, 200)
	b.request(t, "GET", stylePublic+incarnation(id, 0), nil, 400)
	change := func(action string, rev, to int64, status int) {
		t.Helper()
		b.request(t, "POST", changePath, api.Change{ThemeID: id, CommandID: uuid.New(), ExpectedRevision: rev, Revision: to, Action: action}, status)
	}
	change("rollback", 2, 1, 200)
	if pack := response[theme.Pack](t, b, "GET", stylePublic+incarnation(id, 3), nil, 200); pack.Version != "1.0.0" {
		t.Fatal(pack)
	}
	if pack := response[theme.Pack](t, b, "GET", styleAdmin+incarnation(id, 2), nil, 200); pack.Version != "1.0.1" {
		t.Fatal(pack)
	}
	in.BaseRevision = 3
	in.CommandID = uuid.New()
	b.request(t, "POST", packsPath, in, 409)
	b.request(t, "PUT", defaultsPath, chooseTheme(theme.Web, id, 1), 200)
	change("remove", 3, 0, 409)
	change("disable", 3, 0, 200)
	b.request(t, "GET", stylePublic+incarnation(id, 4), nil, 404)
	if c := response[api.Catalog](t, b, "GET", stylePublic, nil, 200); len(c.Themes) != 0 || c.ThemeID != "" {
		t.Fatal(c)
	}
	change("enable", 4, 0, 200)
	if c := response[api.Catalog](t, b, "GET", stylePublic, nil, 200); len(c.Themes) != 1 || c.ThemeID != id {
		t.Fatal(c)
	}
	b.request(t, "PUT", defaultsPath, chooseTheme(theme.Web, "", 2), 200)
	change("remove", 5, 0, 200)
	b.request(t, "GET", stylePublic+incarnation(id, 6), nil, 404)
	change("enable", 6, 0, 409)
	change("restore", 6, 0, 200)
	change("bogus", 7, 0, 400)
	change("rollback", 7, 6, 404)
	for i := int64(7); i < 27; i++ {
		action := "disable"
		if i%2 == 0 {
			action = "enable"
		}
		change(action, i, 0, 200)
	}
	path := styleAdmin + "/history?themeId=" + id
	h := response[api.History](t, b, "GET", path, nil, 200)
	if len(h.Items) != 25 || h.Next != "3" || h.Items[0].Revision != 27 {
		t.Fatal(h)
	}
	h = response[api.History](t, b, "GET", path+"&before="+h.Next, nil, 200)
	if len(h.Items) != 2 || h.Next != "" || h.Items[1].Action != "install" {
		t.Fatal(h)
	}
	var editions int
	if err := s.pool.QueryRow(t.Context(), "SELECT count(*) FROM appearance.editions").Scan(&editions); err != nil || editions != 2 {
		t.Fatal(editions, err)
	}
}

func TestAppearancePackDraftAndRollback(t *testing.T) {
	t.Parallel()
	s := start(t)
	b := s.owner(t)
	guest := newBrowser(t, s.root)
	in := packFor(theme.Web)
	source, _ := json.Marshal(in.Pack)
	b.request(t, "POST", styleAdmin+"/inspect", api.Inspect{Source: string(source)}, 200)
	for _, bad := range []string{`{"id":"duplicate",` + string(source[1:]), `{"script":"alert()",` + string(source[1:]), string(source) + "{}"} {
		b.request(t, "POST", styleAdmin+"/inspect", api.Inspect{Source: bad}, 400)
	}
	bad := in
	bad.Pack.Tokens.Night = "#000000"
	b.request(t, "POST", packsPath, bad, 400)
	d := api.SaveDraft{Edit: in.Edit, DraftKey: api.DraftKey{CommandID: uuid.New()}}
	if got := simultaneous(t, b, "PUT", draftPath, d, d); !slices.Equal(got, []int{200, 200}) {
		t.Fatal(got)
	}
	d.CommandID = uuid.New()
	b.request(t, "PUT", draftPath, d, 409)
	read := func() api.Draft { return response[api.Draft](t, b, "GET", draftPath, nil, 200) }
	if v := read(); len(v.Entries) != 1 || v.Revision != 1 || !reflect.DeepEqual(v.Entries[0], in.Edit) {
		t.Fatal(v)
	}
	in.DraftRevision = 2
	b.request(t, "POST", packsPath, in, 409)
	in.DraftRevision = 1
	s.exec(t, "ALTER TABLE events.outbox ADD CONSTRAINT reject_pack CHECK (name<>'appearance.theme.published')")
	b.request(t, "POST", packsPath, in, 503)
	if v := read(); len(v.Entries) != 1 || v.Revision != 1 {
		t.Fatal("draft lost", v)
	}
	if c := response[api.Catalog](t, guest, "GET", stylePublic, nil, 200); len(c.Themes) != 0 {
		t.Fatal("leak", c)
	}
	s.exec(t, "ALTER TABLE events.outbox DROP CONSTRAINT reject_pack")
	ref := response[api.Reference](t, b, "POST", packsPath, in, 200)
	b.request(t, "POST", packsPath, in, 200)
	if v := read(); len(v.Entries) != 0 || v.Revision != 2 {
		t.Fatal(v)
	}
	d.ThemeID, d.BaseRevision, d.ExpectedRevision = ref.ID.String(), 1, 2
	d.Pack.Version = "2.0.0"
	b.request(t, "PUT", draftPath, d, 200)
	b.request(t, "POST", styleAdmin+"/discard", api.DraftKey{CommandID: uuid.New(), ExpectedRevision: 3}, 200)
	d.CommandID = uuid.New()
	b.request(t, "PUT", draftPath, d, 409)
	if v := read(); len(v.Entries) != 0 || v.Revision != 4 {
		t.Fatal(v)
	}
}

func TestAppearanceRejectsEmptyOverridesBeforeDecoding(t *testing.T) {
	t.Parallel()
	s := start(t)
	owner := s.owner(t)
	raw, err := theme.Encode(theme.New(theme.Admin, "staff"))
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"logo", "artwork"} {
		invalid := append([]byte(fmt.Sprintf(`{"%s":"",`, key)), raw[1:]...)
		owner.request(t, "POST", styleAdmin+"/inspect", api.Inspect{Source: string(invalid)}, 400)
		data := map[string]any{"pack": json.RawMessage(invalid), "commandId": uuid.New(), "baseRevision": 0}
		owner.request(t, "POST", packsPath, data, 400)
		data["expectedRevision"] = 0
		owner.request(t, "PUT", draftPath, data, 400)
	}
	if draft := response[api.Draft](t, owner, "GET", draftPath, nil, 200); draft.Revision != 0 {
		t.Fatal("invalid draft persisted")
	}
}
