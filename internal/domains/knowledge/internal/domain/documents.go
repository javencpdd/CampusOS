package domain

import (
	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

const (
	Documents     = "document"
	MaxSelections = 32
	Off           = "off"
	Title         = "title"
	Text          = "text"
)

func Selection(id uuid.UUID, in api.ChooseDocument) error {
	if id == uuid.Nil || in.CommandID == uuid.Nil || in.ExpectedRevision < 0 || in.ExpectedRevision >= 1<<53 ||
		in.DocumentRevision < 1 || in.DocumentRevision >= 1<<53 {
		return api.ErrInvalid
	}
	if in.Mode != Off && in.Mode != Title && in.Mode != Text {
		return api.ErrInvalid
	}
	return nil
}

func Current(c api.Citation, choice api.DocumentChoice) bool {
	return choice.Mode != Off && c.Kind == Documents && choice.ID == c.ID && choice.Revision == c.ScopeRevision && choice.DocumentRevision == c.Revision
}
