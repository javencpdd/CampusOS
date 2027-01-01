package domain

import (
	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

// The caller cannot select a principal independently of the role. There
// is no transition into or out of the global owner role via this command.
func NormalizeChange(in api.RoleChange) (api.RoleChange, api.Kind, error) {
	in.Login = NormalizeLogin(in.Login)
	if in.BoardID == uuid.Nil || in.CommandID == uuid.Nil || !loginPattern.MatchString(in.Login) ||
		in.ExpectedRevision < 0 || (in.ExpectedRevision == 0 && !in.Active) {
		return api.RoleChange{}, "", api.ErrInvalid
	}
	switch in.Role {
	case api.Moderator:
		return in, api.User, nil
	case api.Reviewer:
		return in, api.Admin, nil
	default:
		return api.RoleChange{}, "", api.ErrInvalid
	}
}
