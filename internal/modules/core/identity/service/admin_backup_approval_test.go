package service

import (
	"context"
	"testing"

	"github.com/campusos/CampusOS/internal/modules/core/identity/repository"
)

func TestBackupScheduleApprovalCannotSurvivePermissionRemoveAndRegrant(t *testing.T) {
	ctx := context.Background()
	admin, _ := governanceAdminProof(t, "current")
	repo := admin.admins.(*repository.MemoryAdminDomainRepository)
	if e := repo.BindRole(ctx, repository.AdminDomainRoleBinding{ID: "backup-binding", AccountID: "22001", RoleID: "security_admin", GrantedBy: "22001"}); e != nil {
		t.Fatal(e)
	}
	code := []string{"platform.database_backup.manage"}
	if e := repo.ReplaceAdminRolePermissionFacts(ctx, "security_admin", code, "fixture"); e != nil {
		t.Fatal(e)
	}
	s := NewBoardGovernanceAuthorityService(nil, repo, admin)
	before, e := s.DatabaseBackupApproval(ctx, "22001", false)
	if e != nil || before == "" {
		t.Fatal(e)
	}
	if e = repo.ReplaceAdminRolePermissionFacts(ctx, "security_admin", nil, "fixture"); e != nil {
		t.Fatal(e)
	}
	if _, e = s.DatabaseBackupApproval(ctx, "22001", false); e == nil {
		t.Fatal("revoked approval survived")
	}
	if e = repo.ReplaceAdminRolePermissionFacts(ctx, "security_admin", code, "fixture"); e != nil {
		t.Fatal(e)
	}
	after, e := s.DatabaseBackupApproval(ctx, "22001", false)
	if e != nil || before == after {
		t.Fatal("remove/regrant replayed old approval", e)
	}
	if _, e = s.DatabaseBackupApproval(ctx, "22001", true); e == nil {
		t.Fatal("unlocked transaction claimed locked facts")
	}
}
