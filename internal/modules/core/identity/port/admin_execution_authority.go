package port

import (
	"context"
	"reflect"
)

// Identity supplies current independent Admin execution facts. The business
// owner supplies the actual scope and applies its named resource policy.
type AdminExecutionQuery struct {
	PermissionCode string
	Scope          PolicyResourceRef
}

func (q AdminExecutionQuery) Validate() error {
	switch q.PermissionCode {
	case "plugin.plugin.read", "plugin.plugin.install", "plugin.plugin.configure", "plugin.plugin.lifecycle", "plugin.plugin.uninstall":
		if q.Scope.Kind != "plugin.installation_inventory" || q.Scope.ID != "all" {
			return ErrResourcePolicyInvalid
		}
	case "ai.ai.read", "ai.ai.manage":
		if q.Scope.Kind != "ai.profile_inventory" || q.Scope.ID != "all" {
			return ErrResourcePolicyInvalid
		}
	case "knowledge.collection.read", "knowledge.collection.manage":
		if q.Scope.Kind != "knowledge.collection_inventory" || q.Scope.ID != "all" {
			return ErrResourcePolicyInvalid
		}
	case "identity.integration.read", "identity.integration.manage":
		if q.Scope.Kind != "identity.integration_inventory" || q.Scope.ID != "all" {
			return ErrResourcePolicyInvalid
		}
	case "community.thread.read":
		if q.Scope.Kind == "community.thread_inventory" && q.Scope.ID == "all" {
			return nil
		}
		if q.Scope.Kind != "community.board" || !validOpaqueID(q.Scope.ID) {
			return ErrResourcePolicyInvalid
		}
	case "community.thread.pin", "community.thread.lock", "community.thread.review", "community.thread.trash", "community.thread.direct_restore", "community.thread.restore", "community.thread.purge":
		if q.Scope.Kind != "community.board" || !validOpaqueID(q.Scope.ID) {
			return ErrResourcePolicyInvalid
		}
	case "platform.runtime_config.read", "platform.runtime_config.manage":
		if q.Scope.Kind != "platform.runtime_config" || q.Scope.ID != "current" {
			return ErrResourcePolicyInvalid
		}
	case "platform.database_backup.read", "platform.database_backup.manage", "platform.database_backup.export":
		if q.Scope.Kind != "platform.database_backup" || q.Scope.ID != "current" {
			return ErrResourcePolicyInvalid
		}
	case "platform.reliability.read":
		if q.Scope.Kind != "platform.event_metadata" || q.Scope.ID != "recent" {
			return ErrResourcePolicyInvalid
		}
	case "personal_space.asset.manage":
		if q.Scope.Kind != "richtext.user_asset" || !validOpaqueID(q.Scope.ID) {
			return ErrResourcePolicyInvalid
		}
	case "personal_space.asset.read_audit":
		if q.Scope.Kind != "richtext.asset_governance" || q.Scope.ID != "summary" {
			return ErrResourcePolicyInvalid
		}
	case "personal_space.space.manage":
		switch q.Scope.Kind {
		case "personal_space.space", "personal_space.storage_quota", "personal_space.storage_status":
			if !validOpaqueID(q.Scope.ID) {
				return ErrResourcePolicyInvalid
			}
		case "personal_space.space_summary":
			if q.Scope.ID != "summary" {
				return ErrResourcePolicyInvalid
			}
		default:
			return ErrResourcePolicyInvalid
		}
	default:
		return ErrResourcePolicyUnknownAction
	}
	return nil
}
func (q AdminExecutionQuery) RequiresCurrentMFA() bool {
	if q.PermissionCode == "platform.database_backup.read" {
		return false
	}
	if q.PermissionCode == "personal_space.space.manage" && (q.Scope.Kind == "personal_space.storage_status" || q.Scope.Kind == "personal_space.space_summary") {
		return false
	}
	return q.PermissionCode != "platform.runtime_config.read" && q.PermissionCode != "ai.ai.read" && q.PermissionCode != "knowledge.collection.read" && q.PermissionCode != "plugin.plugin.read" && q.PermissionCode != "identity.integration.read" && q.PermissionCode != "community.thread.read" && q.PermissionCode != "platform.reliability.read" && q.PermissionCode != "personal_space.asset.read_audit"
}

type AdminExecutionAuthority struct {
	Principal   PrincipalContext    `json:"-"`
	Query       AdminExecutionQuery `json:"-"`
	Allowed     bool                `json:"-"`
	ExpiresAtMS int64               `json:"-"`
	Binding     any                 `json:"-"`
}
type AdminExecutionAuthorityReader interface {
	LoadAdminExecutionAuthority(context.Context, AdminExecutionQuery, SessionPrincipalResolver, bool) (AdminExecutionAuthority, error)
}

type AdminDatabaseBackupApprovalReader interface {
	DatabaseBackupApproval(context.Context, string, bool) (string, error)
}

func CheckAdminExecutionAuthority(expected, current AdminExecutionAuthority) error {
	if expected.Query.Validate() != nil || expected.Principal.Validate() != nil || expected.Principal.Actor.Kind != "admin" || nilUserSessionAdapter(expected.Binding) || nilUserSessionAdapter(current.Binding) || !reflect.DeepEqual(expected, current) {
		return ErrPolicyFactsChanged
	}
	return nil
}
