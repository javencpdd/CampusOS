package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"sort"

	identityport "github.com/campusos/CampusOS/internal/modules/core/identity/port"
	"github.com/campusos/CampusOS/internal/modules/core/identity/repository"
	"github.com/campusos/CampusOS/internal/platform/transaction"
)

// DatabaseBackupApproval is a current-account policy witness, not a session or
// an Admin login. Only the trusted scheduler consumes the approved fingerprint.
func (s *BoardGovernanceAuthorityService) DatabaseBackupApproval(ctx context.Context, account string, lock bool) (string, error) {
	if s == nil || nilGovernanceAdapter(s.admins) || account == "" || lock && !transaction.Active(ctx) {
		return "", identityport.ErrGovernanceAuthorityUnavailable
	}
	get := s.admins.GetAccountByID
	if lock {
		locker, ok := s.admins.(repository.AdminAccountAuthorityLocker)
		if !ok {
			return "", identityport.ErrGovernanceAuthorityUnavailable
		}
		get = locker.GetAccountByIDForUpdate
	}
	a, e := get(ctx, account)
	if e != nil || a.Status != "active" || a.RevokedAt != nil || a.Version < 1 {
		return "", identityport.ErrGovernanceAuthorityUnavailable
	}
	reader, ok := s.admins.(repository.AdminRoleExecutionFactsReader)
	if !ok {
		return "", identityport.ErrGovernanceAuthorityUnavailable
	}
	rows, e := reader.LoadAdminRoleExecutionFacts(ctx, account, lock)
	if e != nil {
		return "", e
	}
	facts := []repository.AdminRoleExecutionFact{}
	for _, f := range rows {
		if f.PermissionCode == "platform.database_backup.manage" {
			facts = append(facts, f)
		}
	}
	if len(facts) == 0 {
		return "", identityport.ErrGovernanceAuthorityUnavailable
	}
	sort.Slice(facts, func(i, j int) bool { return facts[i].Binding.ID < facts[j].Binding.ID })
	b, e := json.Marshal(struct {
		Account string
		Version int64
		Facts   []repository.AdminRoleExecutionFact
	}{a.ID, a.Version, facts})
	if e != nil {
		return "", e
	}
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:]), nil
}
