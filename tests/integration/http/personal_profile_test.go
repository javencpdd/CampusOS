package http_test

import (
	"bytes"
	"image"
	"image/png"
	"reflect"
	"testing"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
	space "github.com/campusos/CampusOS/internal/domains/space/api"
	"github.com/google/uuid"
)

func TestPersonalProfileWhitelist(t *testing.T) {
	t.Parallel()
	s := startConfigured(t, pause)
	configurePersonal(t, s.owner(t), true)
	b := s.signedIn(t, s.data.Reader)
	_, d := personalDevice(t, b, s.data.Reader, access(api.ProfileRead, api.ProfileWrite))
	_, reader := d.exchange(t, access(api.ProfileRead))
	_, writer := d.exchange(t, access(api.ProfileWrite))
	path := personalBase + "/me/profile"
	reader.request(t, "GET", path, nil, 200)
	writer.request(t, "GET", path, nil, 403)
	var avatar bytes.Buffer
	if err := png.Encode(&avatar, image.NewRGBA(image.Rect(0, 0, 40, 40))); err != nil {
		t.Fatal(err)
	}
	file := b.saveFile(t, "avatar.png", avatar.Bytes())
	save := space.Save{CommandID: uuid.New(), Bio: "原来的简介", Members: true, Avatar: "replace", FileID: file.ID.String(), FileRevision: file.Revision, Presentation: &space.Presentation{Note: "这段文字不会通过个人 API 返回"}}
	b.request(t, "PUT", spacePath, save, 200)
	initial := response[space.Settings](t, b, "GET", spacePath, nil, 200)
	raw := reader.request(t, "GET", path, nil, 200)
	for _, field := range []string{"presentation", "themeId", "members", "hasAvatar", "login", file.ID.String(), save.Presentation.Note} {
		if bytes.Contains(raw, []byte(field)) {
			t.Fatal("unexpected field in profile")
		}
	}
	for _, field := range []string{"avatar", "members", "themeId", "presentation", "login", "password", "id", "displayname", "accountId"} {
		writer.request(t, "PATCH", path, map[string]any{"commandId": uuid.New(), "expectedRevision": 1, field: "x", "bio": "rejected"}, 400)
	}
	name, bio := "新名字", "新简介"
	in := space.PatchProfile{CommandID: uuid.New(), ExpectedRevision: 1, DisplayName: &name, Bio: &bio}
	reader.request(t, "PATCH", path, in, 403)
	changed := personalResponse[space.Reference](t, writer, "PATCH", path, in, 200)
	if changed.Revision != 2 || changed != personalResponse[space.Reference](t, writer, "PATCH", path, in, 200) {
		t.Fatal("profile replay")
	}
	in.CommandID = uuid.New()
	writer.request(t, "PATCH", path, in, 409)
	initial.DisplayName, initial.Bio, initial.Revision = name, bio, 2
	after := response[space.Settings](t, b, "GET", spacePath, nil, 200)
	if !reflect.DeepEqual(initial, after) {
		t.Fatal("changed unrelated settings")
	}
	empty := ""
	writer.request(t, "PATCH", path, space.PatchProfile{CommandID: uuid.New(), ExpectedRevision: 2, DisplayName: &empty}, 400)
	writer.request(t, "PATCH", path, space.PatchProfile{CommandID: uuid.New(), ExpectedRevision: 2, Bio: &empty}, 200)
	p := personalResponse[space.PersonalProfile](t, reader, "GET", path, nil, 200)
	if p.Bio != "" || p.DisplayName != name || p.Revision != 3 {
		t.Fatal("did not retain omitted nickname")
	}
}
