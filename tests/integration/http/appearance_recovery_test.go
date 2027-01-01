package http_test

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/app"
	"github.com/campusos/CampusOS/internal/app/maintenance"
	"github.com/campusos/CampusOS/internal/domains/appearance/api"
	space "github.com/campusos/CampusOS/internal/domains/space/api"
	"github.com/campusos/CampusOS/internal/operations/backup"
	"github.com/campusos/CampusOS/internal/operations/restore"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/sdk/theme"
	"github.com/campusos/CampusOS/tests/fixtures"
)

// Exercise the same HTTP and offline operations as the two applications.
// All state is created by public commands, including the embedded PNG, the
// release pointer back to edition 1, and the still-unpublished draft.
func TestAppearanceRecovery(t *testing.T) {
	t.Parallel()
	ctx := t.Context()
	source, pool := fixtures.Instance(t)
	data, err := fixtures.Seed(ctx, db.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	pool.Close()
	online := func(cfg config.Config, use func(instance)) {
		t.Helper()
		server, err := app.Start(ctx, cfg)
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := server.Stop(); err != nil {
				t.Error(err)
			}
		}()
		use(instance{root: "http://" + server.Addr().String(), data: data})
	}

	var img bytes.Buffer
	if err := png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 12, 12))); err != nil {
		t.Fatal(err)
	}
	web := packFor(theme.Web)
	web.Pack.Logo = base64.StdEncoding.EncodeToString(img.Bytes())
	defaults := map[string]string{}
	var profile string
	var draft api.Edit
	online(source, func(s instance) {
		admin := s.owner(t)
		for i, input := range []api.Install{web, packFor(theme.Admin), packFor(theme.Space)} {
			ref := response[api.Reference](t, admin, "POST", packsPath, input, 200)
			id, target := ref.ID.String(), input.Pack.Target
			defaults[target] = id
			admin.request(t, "PUT", defaultsPath, chooseTheme(target, id, int64(i+1)), 200)
		}
		id := defaults[theme.Web]
		newer := web
		newer.ThemeID, newer.BaseRevision, newer.CommandID = id, 1, uuid.New()
		newer.Pack.Version, newer.Pack.Logo = "1.1.0", ""
		admin.request(t, "POST", packsPath, newer, 200)
		admin.request(t, "POST", changePath, api.Change{CommandID: uuid.New(), ThemeID: id,
			ExpectedRevision: 2, Revision: 1, Action: "rollback"}, 200)
		draft = newer.Edit
		draft.BaseRevision, draft.Pack.Version, draft.Pack.Name = 3, "1.2.0", "个人草稿"
		admin.request(t, "PUT", draftPath, api.SaveDraft{DraftKey: api.DraftKey{CommandID: uuid.New()}, Edit: draft}, 200)

		author := s.signedIn(t, data.Author)
		ref := response[space.Reference](t, author, "PUT", spacePath, space.Save{
			CommandID: uuid.New(), ThemeID: id, Bio: "看得见的简介", Members: true, Avatar: "keep",
			Presentation: &space.Presentation{TemplateID: defaults[theme.Space], Note: "仍然隐藏", Hidden: []string{"note"}},
		}, 200)
		profile = "/api/people/" + ref.ID.String()
	})
	path := filepath.Join(t.TempDir(), "snapshot")
	snapshot, err := backup.Create(ctx, source, path, maintenance.InspectSnapshot)
	if err != nil {
		t.Fatal(err)
	}
	target := fixtures.Database(t)
	report, err := restore.Restore(ctx, target, path, snapshot.Digest, maintenance.InspectSnapshot, maintenance.RecoveryPolicy())
	if err != nil || report.State != "quarantined" || report.Objects != 0 {
		t.Fatal("restore failed or package leaked into original files", err)
	}
	approval := restore.Approval{Path: path, Manifest: snapshot.Digest, Epoch: report.Epoch, Review: report.Review}
	handoff, err := restore.Activate(ctx, source, target, approval, maintenance.InspectSnapshot)
	if err != nil || handoff.SourceState != "sealed" || handoff.TargetState != "active" {
		t.Fatal("handoff", err)
	}

	online(target, func(s instance) {
		admin := s.owner(t)
		author, reader := s.signedIn(t, data.Author), s.signedIn(t, data.Reader)
		guest := newBrowser(t, s.root)
		id := defaults[theme.Web]
		catalog := response[api.Catalog](t, admin, "GET", styleAdmin, nil, 200)
		if catalog.ThemeID != id || catalog.AdminThemeID != defaults[theme.Admin] || catalog.SpaceThemeID != defaults[theme.Space] || len(catalog.Themes) != 3 {
			t.Fatal("defaults changed")
		}
		previous := response[theme.Pack](t, admin, "GET", styleAdmin+incarnation(id, 2), nil, 200)
		current := response[theme.Pack](t, guest, "GET", stylePublic+incarnation(id, 3), nil, 200)
		history := response[api.History](t, admin, "GET", styleAdmin+"/history?themeId="+id, nil, 200)
		if !reflect.DeepEqual(current, web.Pack) || previous.Version != "1.1.0" || previous.Logo != "" ||
			len(history.Items) != 3 || history.Items[0].Action != "rollback" || history.Items[0].Version != web.Pack.Version {
			t.Fatal("published documents or release pointers changed")
		}
		guest.request(t, "GET", stylePublic+incarnation(id, 2), nil, 404)
		guest.request(t, "GET", stylePublic+incarnation(defaults[theme.Admin], 1), nil, 404)
		reader.request(t, "GET", draftPath, nil, 401)
		saved := response[api.Draft](t, admin, "GET", draftPath, nil, 200)
		if saved.Revision != 1 || !reflect.DeepEqual(saved.Entries, []api.Edit{draft}) {
			t.Fatal("private draft changed")
		}
		own := response[space.Settings](t, author, "GET", spacePath, nil, 200)
		public := response[space.Profile](t, reader, "GET", profile, nil, 200)
		if own.ThemeID != id || own.Presentation.Note != "仍然隐藏" || public.Presentation.Note != "" ||
			public.Bio != "看得见的简介" || public.Presentation.TemplateID != defaults[theme.Space] {
			t.Fatal("profile presentation or privacy changed")
		}
		guest.request(t, "GET", profile, nil, 401)
		// The saved base and draft revisions remain usable on the new writer.
		admin.request(t, "POST", packsPath, api.Install{Edit: draft, CommandID: uuid.New(), DraftRevision: 1}, 200)
		published := response[theme.Pack](t, guest, "GET", stylePublic+incarnation(id, 4), nil, 200)
		if !reflect.DeepEqual(published, draft.Pack) {
			t.Fatal("draft publication after activation")
		}
	})
}
