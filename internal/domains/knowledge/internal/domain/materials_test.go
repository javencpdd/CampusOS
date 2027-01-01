package domain

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

func TestAudiencePolicy(t *testing.T) {
	a, b := uuid.MustParse("10000000-0000-4000-8000-000000000001"), uuid.MustParse("20000000-0000-4000-8000-000000000001")
	in := api.SetCollection{CollectionInfo: api.CollectionInfo{Name: "  校历 ", Audience: "selected"}, Members: []uuid.UUID{b, a}}
	ordered, err := Collection(in)
	if err != nil || ordered.Name != "校历" || !slices.Equal(ordered.Members, []uuid.UUID{a, b}) || in.Members[0] != b {
		t.Fatal(ordered, err)
	}
	for _, mode := range []string{"public", "campus", "unregistered"} {
		in.Audience = mode
		if _, err = Collection(in); err == nil {
			t.Fatal(mode)
		}
	}
	in.Audience = "selected"
	for _, ids := range [][]uuid.UUID{{a, a}, {uuid.Nil}, make([]uuid.UUID, MaxMembers+1)} {
		in.Members = ids
		if _, err = Collection(in); err == nil {
			t.Fatal("invalid group")
		}
	}
}

func TestMaterialsNormalizeBeforeCommand(t *testing.T) {
	in := api.Write{Collection: api.Reference{ID: uuid.New(), Revision: 1}, Action: "publish", Content: api.Content{Title: "  校历 ", Origin: " 教务处 ", Body: "  新学期\r\n第 1 周 "}}
	got, err := Material(in)
	if err != nil || got.Title != "校历" || got.Origin != "教务处" || got.Body != "新学期\n第 1 周" {
		t.Fatal(got, err)
	}
	for _, bad := range []string{" ", "\x00", "文字\u202e文本", strings.Repeat("文", 20001)} {
		test := in
		test.Body = bad
		if _, err := Material(test); err == nil {
			t.Fatal("invalid body")
		}
	}
	in.Action = "withdraw"
	if _, err := Material(in); err == nil {
		t.Fatal("inline withdrawal")
	}
	for _, n := range []string{"-1", "0", "01", "1.5", "9007199254740992"} {
		if _, err := Number(n); err == nil {
			t.Fatal(n)
		}
	}
}
