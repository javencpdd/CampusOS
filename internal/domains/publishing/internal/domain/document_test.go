package domain

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/publishing/api"
)

func TestPlainProjectionAndAllowedMarkup(t *testing.T) {
	valid := api.Manuscript{Title: "标题", Blocks: []api.Block{
		{Kind: "heading", Spans: []api.Span{{Text: "第一段"}}},
		{Kind: "paragraph", Spans: []api.Span{{Text: "详情", Bold: true, Link: "https://example.org/path?a=1"}}},
		{Kind: "bullet", Spans: []api.Span{{Text: "引用", Italic: true}}},
		{Kind: "quote", Spans: []api.Span{{Text: "原文"}}},
		{Kind: "code", Spans: []api.Span{{Text: "a\nb"}}},
	}}
	text, err := Text(valid)
	if err != nil || text != "第一段\n详情 <https://example.org/path?a=1>\n引用\n原文\na\nb" {
		t.Fatal(text, err)
	}
	for _, block := range []api.Block{
		{Kind: "html", Spans: []api.Span{{Text: "raw"}}},
		{Kind: "code", Spans: []api.Span{{Text: "x", Bold: true}}},
		{Kind: "paragraph", Spans: []api.Span{{Text: "x", Code: true, Italic: true}}},
		{Kind: "paragraph", Spans: []api.Span{{Text: "abc\x00"}}},
		{Kind: "heading", Spans: []api.Span{}},
		{Kind: "paragraph", Spans: []api.Span{{Text: strings.Repeat("书", 20001)}}},
		{Kind: "paragraph", Spans: []api.Span{{Text: "\n\t "}}},
		{Kind: "paragraph", Spans: make([]api.Span, MaxSpans+1)},
	} {
		if _, err = Text(api.Manuscript{Title: "标题", Blocks: []api.Block{block}}); err == nil {
			t.Fatal("unsupported content", block.Kind)
		}
	}
}

func TestLinkPolicy(t *testing.T) {
	for _, s := range []string{"http://example.org", "mailto:joe@example.org", "relative", "//example.org", "file:///etc/demo", "data:text/plain,hello", "javascript:void(0)", "https://", "https://name@example.org/x", "https://example.org/x y", "https://example.org\\file", "https://example.org:65536", "https://example.org:\n", "https://example.org/\u202eabc", "https://example.org/" + strings.Repeat("a", 2048)} {
		if ValidURL(s) {
			t.Errorf("accepted link %q", s)
		}
	}
	for _, s := range []string{"https://example.edu", "https://example.edu:8443/book?q=a%20b#jump", "https://example.edu/校园"} {
		if !ValidURL(s) {
			t.Errorf("rejected %q", s)
		}
	}
}

func TestAttachmentChoices(t *testing.T) {
	id := uuid.NewString()
	f := api.Selection{ObjectID: id, ObjectRevision: 2}
	for _, row := range [][]api.Selection{
		{f, f}, {{KeepID: id, ObjectID: id}}, {{KeepID: "bad"}}, {{ObjectID: id}}, make([]api.Selection, 9),
		{{ObjectID: id, ObjectRevision: 2, Caption: "text\ntext"}},
	} {
		if _, err := Choices(row, true); err == nil {
			t.Fatal("accepted invalid reference")
		}
	}
	if _, err := Choices([]api.Selection{{KeepID: id}}, false); err == nil {
		t.Fatal("foreign reference on publish")
	}
	if _, err := Choices([]api.Selection{f}, false); err != nil {
		t.Fatal(err)
	}
}
