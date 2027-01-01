package domain

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/inference/api"
)

func TestManualTrialInput(t *testing.T) {
	in := api.Trial{Change: api.Change{CommandID: uuid.New(), ExpectedRevision: 1},
		SceneID: api.Scene, Confirmed: true, TargetDigest: strings.Repeat("a", 64)}
	for _, prompt := range []string{"两行\n\t测试", strings.Repeat("🌱", 2000), "مكتبة 校园"} {
		in.Prompt = prompt
		if err := ValidateTrial(in); err != nil {
			t.Fatal("rejected ordinary manual text", err)
		}
	}
	for _, prompt := range []string{"  ", strings.Repeat("🌱", 2001), "设备 cosd1_example", "Bearer COSA1_example",
		"隐藏\u202e方向", "\u2067a", "a\x00b", "a\x7fb", "a\u009fb", "\xff"} {
		in.Prompt = prompt
		if err := ValidateTrial(in); err != api.ErrInvalid {
			t.Error("accepted invalid manual input", err)
		}
	}
}
