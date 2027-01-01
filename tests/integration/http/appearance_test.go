package http_test

import (
	"bytes"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/appearance/api"
)

const stylePublic = "/api/appearance"
const styleAdmin = "/api/admin/appearance"
const publishTheme = styleAdmin + "/themes"

func style() api.Publish {
	return api.Publish{CommandID: uuid.New(), Palette: api.Palette{Name: "湖畔", Accent: "#224E78", Corners: "soft", Enabled: true}}
}

func TestAppearancePublicAndAdministration(t *testing.T) {
	t.Parallel()
	s := start(t)
	guest := newBrowser(t, s.root)
	owner := s.owner(t)
	reviewer := s.withReviewer(t, owner)
	catalog := func() api.Catalog { return response[api.Catalog](t, guest, "GET", stylePublic, nil, 200) }
	if v := catalog(); v.Revision != 1 || v.Themes == nil || len(v.Themes) != 0 || v.Brand != "CampusOS" || v.ThemeID != "" {
		t.Fatal(v)
	}
	guest.request(t, "GET", styleAdmin, nil, 401)
	reviewer.request(t, "GET", styleAdmin, nil, 403)
	in := style()
	reviewer.request(t, "POST", publishTheme, in, 403)
	for _, value := range []string{"#ffffff", "url(file)", "#999999", "var(--brand)", "<script>", "#123456;"} {
		bad := style()
		bad.Accent = value
		owner.request(t, "POST", publishTheme, bad, 400)
	}
	s.exec(t, "ALTER TABLE events.outbox ADD CONSTRAINT reject_style CHECK (name<>'appearance.theme.published')")
	owner.request(t, "POST", publishTheme, in, 503)
	if len(catalog().Themes) != 0 {
		t.Fatal("uncommitted theme visible")
	}
	s.exec(t, "ALTER TABLE events.outbox DROP CONSTRAINT reject_style")
	v := response[api.Reference](t, owner, "POST", publishTheme, in, 200)
	if v.Revision != 1 || v.ID == uuid.Nil || v != response[api.Reference](t, owner, "POST", publishTheme, in, 200) {
		t.Fatal(v)
	}
	if c := catalog(); len(c.Themes) != 1 || c.Themes[0].Accent != "#224e78" || c.Themes[0].ID != v.ID {
		t.Fatal(c)
	}
	setting := api.Settings{Brand: "  学院社区  ", ExpectedRevision: 1, CommandID: uuid.New(), ThemeID: v.ID.String()}
	reviewer.request(t, "PUT", styleAdmin, setting, 403)
	owner.request(t, "PUT", styleAdmin, setting, 200)
	if c := catalog(); c.Brand != "学院社区" || c.ThemeID != v.ID.String() || c.Revision != 2 {
		t.Fatal(c)
	}
	setting.CommandID = uuid.New()
	owner.request(t, "PUT", styleAdmin, setting, 409)
	in.ExpectedRevision = 1
	in.ThemeID = v.ID.String()
	in.Enabled = false
	in.CommandID = uuid.New()
	owner.request(t, "POST", publishTheme, in, 200)
	raw, _ := guest.request(t, "GET", stylePublic, nil, 200)
	if c := catalog(); len(c.Themes) != 0 || c.ThemeID != "" || bytes.Contains(raw, []byte(v.ID.String())) {
		t.Fatal("disabled theme exposed", c)
	}
	if c := response[api.Catalog](t, owner, "GET", styleAdmin, nil, 200); len(c.Themes) != 1 || c.Themes[0].Enabled || c.Themes[0].Revision != 2 || c.ThemeID != in.ThemeID {
		t.Fatal(c)
	}
	setting.ExpectedRevision = 2
	owner.request(t, "PUT", styleAdmin, setting, 404)
	in.Enabled = true
	in.ExpectedRevision = 2
	in.CommandID = uuid.New()
	alt := in
	alt.Name = "苍青"
	alt.CommandID = uuid.New()
	if statuses := simultaneous(t, owner, "POST", publishTheme, in, alt); !slices.Equal(statuses, []int{200, 409}) {
		t.Fatal(statuses)
	}
	if c := catalog(); c.ThemeID != v.ID.String() || c.Themes[0].Revision != 3 {
		t.Fatal(c)
	}
	var releases int
	if err := s.pool.QueryRow(t.Context(), "SELECT count(*) FROM appearance.releases WHERE theme_id=$1", v.ID).Scan(&releases); err != nil || releases != 3 {
		t.Fatal(releases, err)
	}
}
