package main

import (
	"strings"
	"testing"
)

func TestArtifactTraversal(t *testing.T) {
	const entry = "cmd/campusosctl"
	edges := imports{entry: {"os", host + "internal/platform/config"}, "internal/platform/config": {host + "internal/platform/version"}, "internal/platform/version": nil}
	if err := edges.checkArtifact(entry); err != nil {
		t.Fatal(err)
	}
	if err := edges.checkArtifact("cmd/server"); err == nil {
		t.Fatal("missing command accepted")
	}
	for _, bad := range []string{"internal/operations/dbbackup", "internal/operations/recovery", "internal/server", "internal/modules/features/community", "internal/plugin", "internal/platform/runtimeconfig", "internal/transport/httpapi", "pkg/config", "tests/fixtures"} {
		edges["internal/platform/version"] = []string{host + bad}
		edges[bad] = nil
		if err := edges.checkArtifact(entry); err == nil || !strings.Contains(err.Error(), "outside the modular release") {
			t.Errorf("accepted indirect dependency %s", bad)
		}
	}
}
