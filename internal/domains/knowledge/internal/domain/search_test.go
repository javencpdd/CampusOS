package domain

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

func TestTermsAndLiteralMatch(t *testing.T) {
	if !slices.Equal(Terms(" A  b  ", "中📕"), Terms("a b", "中📕", "中📕")) {
		t.Fatal("token folding")
	}
	if len(Terms("ab", "cd")) != 2 || len(Terms("aaaa")) != 1 {
		t.Fatal("cross-field or duplicate pair")
	}
	for _, q := range []string{"", "字", "a\x00b", "a\u202eb", strings.Repeat("文", 65)} {
		if _, err := Search(api.Search{Query: q, Area: "material"}, true); err == nil {
			t.Fatal("invalid query")
		}
	}
	if _, err := Search(api.Search{Query: "资料", Area: "all"}, true); err == nil {
		t.Fatal("guest scope")
	}
	doc := api.Reading{Title: "讲义", Origin: "Library", Body: strings.Repeat("中文ÁK ", 110) + "Hello\n   World" + strings.Repeat("后", 190)}
	match, ok := Match(doc, "hello world")
	if !ok || !strings.Contains(match.Summary, "Hello World") || !utf8.ValidString(match.Summary) || utf8.RuneCountInString(match.Summary) > 148 {
		t.Fatal(match)
	}
	deep := api.Reading{Body: strings.Repeat("📚   \t", 2300) + "命中词"}
	if v, ok := Match(deep, "命中词"); !ok || v.PassageStart != 2300*5-400 {
		t.Fatal("incorrect raw offset", v.PassageStart)
	}
	deep.Body = strings.Repeat(" ", 3000) + "短词"
	if v, ok := Match(deep, "短词"); !ok || v.PassageStart != 2600 {
		t.Fatal("leading whitespace", v.PassageStart)
	}
	if _, ok = Match(doc, "library"); !ok {
		t.Fatal("missing origin")
	}
	if _, ok = Match(api.Reading{Body: "ab and bc"}, "abc"); ok {
		t.Fatal("candidate is not an exact match")
	}
}
