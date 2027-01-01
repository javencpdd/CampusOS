package domain

import (
	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

type Access struct {
	AuthorID     uuid.UUID
	Visibility   api.Visibility
	Status       string
	BoardEnabled bool
}

func (a Access) ReadableBy(viewer identity.Actor) bool {
	if !viewer.Is(identity.User) || !a.BoardEnabled || a.Status != "published" {
		return false
	}
	switch a.Visibility {
	case api.Members:
		return true
	case api.Owner:
		return a.AuthorID == viewer.ID
	default:
		return false
	}
}

type Record struct {
	Access
	Post api.Thread
}
