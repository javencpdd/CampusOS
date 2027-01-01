package domain

import (
	"github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/google/uuid"
)

type Intent struct {
	Grant, Target, Bound uuid.UUID
	Purpose              string
}

func Purpose(in api.PersonalReserve) (Intent, error) {
	v := Intent{Purpose: in.Purpose}
	switch in.Purpose {
	case api.Standalone, api.NewDocument:
		if in.DocumentID != "" {
			return Intent{}, api.ErrInvalid
		}
	case api.DocumentVersion:
		id, err := uuid.Parse(in.DocumentID)
		if err != nil || id == uuid.Nil || id.String() != in.DocumentID {
			return Intent{}, api.ErrInvalid
		}
		v.Target = id
	default:
		return Intent{}, api.ErrInvalid
	}
	return v, nil
}
