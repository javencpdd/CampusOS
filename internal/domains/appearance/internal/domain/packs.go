package domain

import (
	"github.com/campusos/CampusOS/internal/domains/appearance/api"
	"github.com/campusos/CampusOS/sdk/theme"
	"github.com/google/uuid"
	"strconv"
)

func Positive(s string) (int64, error) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 || n > 1<<53-1 || strconv.FormatInt(n, 10) != s {
		return 0, api.ErrInvalid
	}
	return n, nil
}

func ValidateEdit(edit api.Edit) (uuid.UUID, error) {
	id, err := ID(edit.ThemeID)
	if err != nil || edit.BaseRevision < 0 || edit.BaseRevision >= 1<<53-1 || (edit.BaseRevision == 0) != (id == uuid.Nil) || theme.Validate(edit.Pack) != nil {
		return uuid.Nil, api.ErrInvalid
	}
	return id, nil
}
func ValidateChange(in api.Change) (uuid.UUID, error) {
	id, err := ID(in.ThemeID)
	if err != nil || id == uuid.Nil || in.ExpectedRevision < 1 || in.ExpectedRevision >= 1<<53-1 || in.CommandID == uuid.Nil {
		return uuid.Nil, api.ErrInvalid
	}
	switch in.Action {
	case "rollback":
		if in.Revision < 1 || in.Revision >= in.ExpectedRevision {
			return uuid.Nil, api.ErrInvalid
		}
	case "enable", "disable", "remove", "restore":
		if in.Revision != 0 {
			return uuid.Nil, api.ErrInvalid
		}
	default:
		return uuid.Nil, api.ErrInvalid
	}
	return id, nil
}
