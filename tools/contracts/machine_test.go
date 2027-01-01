package main

import (
	"strings"
	"testing"

	"github.com/campusos/CampusOS/internal/app"
	"github.com/campusos/CampusOS/internal/transport/http/registry"
)

func TestGeneratedClientsCannotCallAnotherAudience(t *testing.T) {
	ops, err := app.Operations()
	if err != nil {
		t.Fatal(err)
	}
	groups, err := groupOperations(ops)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"web", "admin", "machine"} {
		group := groups[name]
		if len(group) == 0 {
			t.Fatal("missing group", name)
		}
		src, err := typescript(group, factories[name])
		if err != nil {
			t.Fatal(err)
		}
		for _, op := range ops {
			domain, verb, _ := strings.Cut(op.ID, ".")
			method := "    " + domain + upper(verb) + ": ("
			want := "web"
			if strings.HasPrefix(op.Path, "/api/admin/") {
				want = "admin"
			}
			if strings.HasPrefix(op.Path, "/api/machines/") {
				want = "machine"
			}
			if op.Audience == registry.Personal {
				want = "personal-v1"
			}
			if strings.Contains(string(src), method) != (want == name) {
				t.Errorf("incorrect audience for %s in %s", op.ID, name)
			}
			if (op.Owner == "extensions" || op.Owner == "inference") && op.Audience != registry.Admin {
				t.Fatalf("exposed execution path: %s", op.Path)
			}
		}
	}
	schema := openapi(ops)
	schemes := schema["components"].(object)["securitySchemes"].(object)
	if schemes["machine"].(object)["scheme"] != "bearer" {
		t.Fatal("missing machine bearer scheme")
	}
}
