package domain

import (
	"strings"
	"testing"
)

func TestExactTags(t *testing.T) {
	tags, err := Tags([]string{"　ＡＩ ", "ai", "考研", "Straße", "STRASSE", "e\u0301", "É", "读书"})
	if err != nil || len(tags) != 5 || tags[0] != (Tag{Norm: "ai", Display: "AI"}) || tags[3].Display != "é" {
		t.Fatal(tags, err)
	}
	for _, raw := range [][]string{{"a", "b", "c", "d", "e", "f"}, {" "}, {"\t亮点"}, {"\u202e文本"}, {"\u200b"}, {strings.Repeat("五", 25)}, {"\xff"}} {
		if _, err := Tags(raw); err == nil {
			t.Fatal("accepted invalid tag")
		}
	}
}
