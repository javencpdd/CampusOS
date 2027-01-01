package domain

import (
	"github.com/google/uuid"

	api "github.com/campusos/CampusOS/internal/domains/assets/api"
)

type Hold struct {
	api.Reference
	Source   string
	Readable bool
}

func (h Hold) Matches(v api.Reference) bool {
	if !h.Readable || v.OwnerID == uuid.Nil || v.ObjectID == uuid.Nil || h.ID != v.ID || h.ObjectID != v.ObjectID || h.OwnerID != v.OwnerID {
		return false
	}
	if v.Size == 0 && v.Name == "" && v.MediaType == "" {
		return true
	}
	return v.Size == h.Size && v.Name == h.Name && v.MediaType == h.MediaType
}
