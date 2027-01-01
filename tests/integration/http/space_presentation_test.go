package http_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/google/uuid"

	appearance "github.com/campusos/CampusOS/internal/domains/appearance/api"
	"github.com/campusos/CampusOS/internal/domains/space/api"
	"github.com/campusos/CampusOS/sdk/theme"
)

func TestSpacePresentationAndHiddenFields(t *testing.T) {
	t.Parallel()
	s := start(t)
	owner, author, viewer := s.owner(t), s.signedIn(t, s.data.Author), s.signedIn(t, s.data.Reader)
	install := func(target string) string {
		return response[appearance.Reference](t, owner, "POST", packsPath, packFor(target), 200).ID.String()
	}
	web, space, console := install(theme.Web), install(theme.Space), install(theme.Admin)
	in := api.Save{CommandID: uuid.New(), Avatar: "keep", Members: true, ThemeID: web, Bio: "隐藏简介"}
	for _, id := range []string{web, console, uuid.NewString()} {
		in.Presentation = &api.Presentation{TemplateID: id}
		author.request(t, "PUT", spacePath, in, 404)
	}
	for _, bad := range []api.Presentation{
		{TemplateID: "none"}, {Cover: "url(https://invalid.test)"}, {Accent: "red"}, {Card: "html"},
		{Note: strings.Repeat("字", 161)}, {Interests: strings.Repeat("人", 101)}, {Interests: "a\u202eb"},
		{Order: []string{"note"}}, {Order: []string{"bio", "bio", "note"}}, {Hidden: []string{"note", "note"}}, {Hidden: []string{"login"}},
	} {
		in.Presentation = &bad
		author.request(t, "PUT", spacePath, in, 400)
	}
	for _, value := range []any{nil, "", map[string]any{"html": "other"}} {
		author.request(t, "PUT", spacePath, map[string]any{"avatar": "keep", "bio": "", "members": true, "themeId": "", "commandId": uuid.NewString(), "expectedRevision": 0, "presentation": value}, 400)
	}
	in.Presentation = &api.Presentation{TemplateID: space, Cover: "books", Accent: "ocean", Card: "postcard", Order: []string{"note", "interests", "bio"}, Hidden: []string{"note", "bio"}, Note: "  私人留言  ", Interests: "古典文学"}
	ref := response[api.Reference](t, author, "PUT", spacePath, in, 200)
	if again := response[api.Reference](t, author, "PUT", spacePath, in, 200); again != ref {
		t.Fatal("replay")
	}
	path := "/api/people/" + ref.ID.String()
	for _, client := range []browser{author, viewer} {
		raw, _ := client.request(t, "GET", path, nil, 200)
		for _, text := range []string{"私人留言", "隐藏简介", web, "themeId", "fileId"} {
			if bytes.Contains(raw, []byte(text)) {
				t.Fatalf("public profile leaks %s", text)
			}
		}
		page := response[api.Profile](t, client, "GET", path, nil, 200)
		if page.Presentation.Interests != "古典文学" || page.Presentation.TemplateID != space || page.Presentation.Card != "postcard" {
			t.Fatal(page)
		}
	}
	owner.request(t, "POST", changePath, appearance.Change{ThemeID: space, Action: "disable", CommandID: uuid.New(), ExpectedRevision: 1}, 200)
	if public := response[api.Profile](t, viewer, "GET", path, nil, 200); public.Presentation.TemplateID != "" {
		t.Fatal("exposed disabled template")
	}
	// A legacy client can update the biography without changing any decoration.
	in.CommandID = uuid.New()
	in.ExpectedRevision = 1
	in.Presentation = nil
	in.Bio = "更新简介"
	author.request(t, "PUT", spacePath, in, 200)
	me := response[api.Settings](t, author, "GET", spacePath, nil, 200)
	if me.ThemeID != web || me.Bio != "更新简介" || me.Presentation.Note != "私人留言" || me.Presentation.TemplateID != space {
		t.Fatal(me)
	}
	in.ExpectedRevision = 2
	in.CommandID = uuid.New()
	in.Presentation = &me.Presentation
	author.request(t, "PUT", spacePath, in, 200)
	in.CommandID = uuid.New()
	in.ExpectedRevision = 3
	in.Presentation = &api.Presentation{}
	in.Members = false
	author.request(t, "PUT", spacePath, in, 200)
	viewer.request(t, "GET", path, nil, 404)
	final := response[api.Settings](t, author, "GET", spacePath, nil, 200)
	if final.Presentation.TemplateID != "" || final.Presentation.Note != "" || len(final.Presentation.Hidden) > 0 || final.ThemeID != web {
		t.Fatal(final)
	}
}
