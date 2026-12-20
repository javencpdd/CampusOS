package projectaudit

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestDatabaseBackupGeneratedContractMatchesCurrentAdminScope(t *testing.T) {
	root, e := FindRepositoryRoot(".")
	if e != nil {
		t.Fatal(e)
	}
	routes, e := ParseServerRoutes(filepath.Join(root, "internal/transport/httpapi/router.go"))
	if e != nil {
		t.Fatal(e)
	}
	found := 0
	for _, r := range routes {
		if !strings.HasPrefix(r.OperationCode, "http.platform.database_backup.") {
			continue
		}
		found++
		if r.Scope != "platform.database_backup/current" || !strings.Contains(r.Auth, "current-admin-session") {
			t.Fatal("stale backup authority contract", r)
		}
		p := profileFor(r)
		if r.Method != "GET" && (!strings.Contains(r.Auth, "recent-mfa+browser-csrf") || p.NoBody || p.RequestSchema == "" || r.Audit != "required-intent-audit+outbox") {
			t.Fatal("missing protected backup request contract", r)
		}
		if r.OperationCode == "http.platform.database_backup.export" && p.ResponseContentType != "application/x-tar" {
			t.Fatal("binary export described as JSON")
		}
	}
	if found != 4 {
		t.Fatal("missing backup contracts", found)
	}
}
