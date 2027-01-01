package machine

import (
	"crypto/rand"
	"encoding/json"
	"fmt"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

func TestProvisionedPrincipal(t *testing.T) {
	key := rand.Text() + rand.Text()
	id := uuid.New()
	raw := fmt.Sprintf(`[{"id":"%s","label":"图书馆机器人","credential":"LIBRARY"}]`, id)
	lookup := func(name string) (string, bool) {
		if name != "CAMPUSOS_MACHINE_TOKEN_LIBRARY" {
			t.Fatal("unscoped lookup")
		}
		return key, true
	}
	d, err := Load(raw, lookup)
	if err != nil {
		t.Fatal(err)
	}
	current, err := d.ResolveMachine(t.Context(), key)
	if err != nil || current.ID != id || len(current.Digest) != 64 {
		t.Fatal("wrong machine")
	}
	data, _ := json.Marshal(d.Machines())
	if strings.Contains(string(data), key) || strings.Contains(string(data), "LIBRARY") {
		t.Fatal("operator material returned")
	}
	if _, err := d.ResolveMachine(t.Context(), rand.Text()+rand.Text()); err != api.ErrUnauthenticated {
		t.Fatal(err)
	}
	// Duplicate identity, label or shared credential must not be ambiguous.
	other := strings.NewReplacer(id.String(), uuid.NewString(), "图书馆机器人", "其他").Replace(raw)
	for _, v := range []string{raw[:len(raw)-1] + "," + other[1:], raw[:len(raw)-1] + "," + raw[1:], "[{}]", "null",
		strings.Replace(raw, "credential", "key", 1), strings.Replace(raw, "图书馆机器人", "", 1)} {
		if _, err := Load(v, lookup); err != ErrDirectory {
			t.Fatal("ambiguous catalog")
		}
	}
	if _, err := Load(raw, func(string) (string, bool) { return "short", true }); err != ErrDirectory {
		t.Fatal(err)
	}
	empty, err := Load("", lookup)
	if err != nil || len(empty.Machines()) > 0 {
		t.Fatal("not empty")
	}
	if _, err := empty.ResolveMachine(t.Context(), key); err != api.ErrUnauthenticated {
		t.Fatal(err)
	}
}
