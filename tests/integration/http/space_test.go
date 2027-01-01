package http_test

import (
	"bytes"
	"fmt"
	"image"
	"image/png"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	appearance "github.com/campusos/CampusOS/internal/domains/appearance/api"
	"github.com/campusos/CampusOS/internal/domains/space/api"
)

const spacePath = "/api/space"

func TestSpaceMemberViewAndAvatar(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	b := s.signedIn(t, s.data.Author)
	reader := s.signedIn(t, s.data.Reader)
	admin := s.owner(t)
	admin.request(t, "GET", spacePath, nil, 401)
	if me := response[api.Settings](t, b, "GET", spacePath, nil, 200); me.Revision != 0 || me.ID != uuid.Nil || me.Members || me.HasAvatar || me.DisplayName != s.data.Author.Account.DisplayName {
		t.Fatal(me)
	}
	var data bytes.Buffer
	if err := png.Encode(&data, image.NewRGBA(image.Rect(0, 0, 320, 300))); err != nil {
		t.Fatal(err)
	}
	data.WriteString("private metadata")
	photo := b.saveFile(t, "private-photo.png", data.Bytes())
	other := reader.saveFile(t, "other.png", data.Bytes())
	text := b.saveFile(t, "notes.txt", []byte("private"))
	in := api.Save{CommandID: uuid.New(), Bio: "  数学系\r\n读书会  ", Avatar: "replace", FileID: other.ID.String(), FileRevision: other.Revision}
	b.request(t, "PUT", spacePath, in, 404)
	in.FileID = text.ID.String()
	b.request(t, "PUT", spacePath, in, 400)
	in.FileID = photo.ID.String()
	v := response[api.Reference](t, b, "PUT", spacePath, in, 200)
	if v.ID == s.data.Author.Account.ID || v.Revision != 1 || v != response[api.Reference](t, b, "PUT", spacePath, in, 200) {
		t.Fatal(v)
	}
	path := "/api/people/" + v.ID.String()
	avatar := func(n int) string { return fmt.Sprintf("%s/avatar?revision=%d", path, n) }
	b.request(t, "GET", path, nil, 200)
	reader.request(t, "GET", path, nil, 404)
	reader.request(t, "GET", avatar(1), nil, 404)
	b.request(t, "GET", avatar(1), nil, 200)
	b.trash(t, photo, true)
	in = api.Save{CommandID: uuid.New(), Bio: "数学系\n读书会", Members: true, Avatar: "keep", ExpectedRevision: 1}
	b.request(t, "PUT", spacePath, in, 200)
	newBrowser(t, s.root).request(t, "GET", path, nil, 401)
	reader.request(t, "GET", avatar(1), nil, 404)
	raw, _ := reader.request(t, "GET", path, nil, 200)
	for _, private := range []string{"owner", "themeId", "fileId", s.data.Author.Login, s.data.Author.Account.ID.String(), photo.ID.String()} {
		if bytes.Contains(raw, []byte(private)) {
			t.Fatalf("private field %q in response", private)
		}
	}
	view := response[api.Profile](t, reader, "GET", path, nil, 200)
	if view.Bio != "数学系\n读书会" || !view.HasAvatar || view.Revision != 2 {
		t.Fatal(view)
	}
	thumb, _ := reader.request(t, "GET", avatar(2), nil, 200)
	pic, err := png.Decode(bytes.NewReader(thumb))
	if err != nil || pic.Bounds() != image.Rect(0, 0, 256, 256) || bytes.Contains(thumb, []byte("private metadata")) {
		t.Fatal("original returned", err)
	}
	reader.request(t, "GET", filePath(photo.ID), nil, 404)
	s.exec(t, "UPDATE identity.accounts SET enabled=false WHERE id=$1", s.data.Author.Account.ID)
	reader.request(t, "GET", path, nil, 404)
	reader.request(t, "GET", avatar(2), nil, 404)
	s.exec(t, "UPDATE identity.accounts SET enabled=true WHERE id=$1", s.data.Author.Account.ID)
	in.Members = false
	in.CommandID = uuid.New()
	in.ExpectedRevision = 2
	b.request(t, "PUT", spacePath, in, 200)
	reader.request(t, "GET", path, nil, 404)
	reader.request(t, "GET", avatar(2), nil, 404)
	b.request(t, "GET", avatar(3), nil, 200)
	in.ExpectedRevision = 3
	in.Avatar = "remove"
	in.CommandID = uuid.New()
	s.exec(t, "ALTER TABLE audit.entries ADD CONSTRAINT no_edit CHECK (action<>'space.save') NOT VALID")
	b.request(t, "PUT", spacePath, in, 503)
	s.exec(t, "ALTER TABLE audit.entries DROP CONSTRAINT no_edit")
	b.request(t, "GET", avatar(3), nil, 200)
	b.request(t, "PUT", spacePath, in, 200)
	b.request(t, "GET", avatar(4), nil, 404)
	var n int
	if err := s.pool.QueryRow(t.Context(), "SELECT count(*) FROM assets.bindings WHERE source='space'").Scan(&n); err != nil || n != 0 {
		t.Fatal(n, err)
	}
}

func TestSpacePreferenceAndFirstEdit(t *testing.T) {
	t.Parallel()
	s := start(t)
	b := s.signedIn(t, s.data.Author)
	other := s.signedIn(t, s.data.Reader)
	admin := s.owner(t)
	in := api.Save{CommandID: uuid.New(), Avatar: "keep", Bio: "初次保存"}
	alt := in
	alt.CommandID = uuid.New()
	alt.Bio = "第二个页面"
	if got := simultaneous(t, b, "PUT", spacePath, in, alt); !slices.Equal(got, []int{200, 409}) {
		t.Fatal(got)
	}
	in.CommandID = uuid.New()
	in.ExpectedRevision = 1
	in.Bio = strings.Repeat("字", 301)
	b.request(t, "PUT", spacePath, in, 400)
	in.Bio = "换主题"
	in.ThemeID = uuid.NewString()
	b.request(t, "PUT", spacePath, in, 404)
	release := style()
	theme := response[appearance.Reference](t, admin, "POST", publishTheme, release, 200)
	in.ThemeID = theme.ID.String()
	b.request(t, "PUT", spacePath, in, 200)
	pref := func(user browser) string {
		return response[api.Preference](t, user, "GET", spacePath+"/preference", nil, 200).ThemeID
	}
	if pref(b) != in.ThemeID || pref(other) != "" {
		t.Fatal("preferences crossed accounts")
	}
	release.CommandID = uuid.New()
	release.ExpectedRevision = 1
	release.ThemeID = in.ThemeID
	release.Enabled = false
	admin.request(t, "POST", publishTheme, release, 200)
	in.ExpectedRevision = 0
	other.request(t, "PUT", spacePath, in, 404)
	in.ExpectedRevision = 2
	in.CommandID = uuid.New()
	in.Bio = "保留偏好"
	b.request(t, "PUT", spacePath, in, 200)
	if pref(b) != theme.ID.String() {
		t.Fatal("preference unexpectedly cleared")
	}
	in.ExpectedRevision = 3
	in.ThemeID = ""
	in.CommandID = uuid.New()
	b.request(t, "PUT", spacePath, in, 200)
	if pref(b) != "" {
		t.Fatal("preference not cleared")
	}
}
