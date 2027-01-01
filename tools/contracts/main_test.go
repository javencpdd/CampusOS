package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/campusos/CampusOS/internal/app"
)

func TestGeneratedContractsAreCurrent(t *testing.T) {
	if err := run("../..", false); err != nil {
		t.Fatal(err)
	}
}

func TestCheckDetectsMissingRoutesAudienceAndShapeDrift(t *testing.T) {
	root := t.TempDir()
	if err := run(root, true); err != nil {
		t.Fatal(err)
	}
	for _, change := range []string{"missing", "audience", "response", "request", "unknown"} {
		ops, err := app.Operations()
		if err != nil {
			t.Fatal(err)
		}
		switch change {
		case "missing":
			ops = ops[1:]
		case "audience":
			ops[0].Audience = "guest"
		case "response":
			for _, op := range ops {
				if op.ID == "community.getThread" {
					op.Output.Properties["title"].Type = "integer"
				}
			}
		case "request":
			for _, op := range ops {
				if op.ID == "identity.signIn" {
					delete(op.Input.Properties, "password")
				}
			}
		case "unknown":
			ops = append(ops, ops[0])
			ops[len(ops)-1].ID = "community.nonexistent"
		}
		if err := emit(root, ops, false); err == nil {
			t.Errorf("accepted %s drift", change)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "packages/api-client/src/web/generated.ts"), []byte("// stale"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := run(root, false); err == nil {
		t.Fatal("accepted stale client")
	}
}
