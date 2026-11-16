package httpapi

import (
	"strings"
	"testing"
)

func TestDatabaseBackupRoutesRemainIndependentAdminOperations(t *testing.T) {
	router := Build(Dependencies{})
	found := 0
	for _, r := range router.RouteDescriptors() {
		if !strings.HasPrefix(r.OperationCode, "http.platform.database_backup.") {
			continue
		}
		found++
		if r.Owner != "core.platform-api" || r.Audience != "admin" || !strings.HasPrefix(r.PermissionCode, "platform.database_backup.") || !strings.Contains(r.Auth, "current-admin-session") {
			t.Fatal("backup crosses identity/module boundary", r)
		}
		if r.Method != "GET" && (!strings.Contains(r.Auth, "recent-mfa+browser-csrf") || r.Audit != "required-intent-audit+outbox") {
			t.Fatal("write/export omitted current authority or audit", r)
		}
	}
	if found != 4 {
		t.Fatal("backup route inventory incomplete", found)
	}
}
