package api

import (
	"context"
	"time"

	"github.com/google/uuid"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

type Forum interface {
	PersonalCampus(context.Context, identity.Actor, forum.PersonalFilter) (forum.PostPage, error)
	PersonalSelection(context.Context, identity.Actor, forum.PersonalFilter) (forum.PostSelection, error)
	PersonalBatch(context.Context, identity.Actor, forum.PostSelection, []uuid.UUID) ([]forum.LivePost, error)
	Boards(context.Context, identity.Actor) (forum.BoardList, error)
	IndexThreadIDs(context.Context, uuid.UUID, uuid.UUID, int) ([]uuid.UUID, error)
	CampusTexts(context.Context, []uuid.UUID) ([]forum.CampusText, error)
}

type Rebuild struct {
	CommandID uuid.UUID `json:"commandId"`
	Kind      string    `json:"kind"`
}

type Progress struct {
	Reference
	Kind      string    `json:"kind"`
	Processed int64     `json:"processed"`
	Finished  bool      `json:"finished"`
	UpdatedAt time.Time `json:"updatedAt"`
}

type IndexStatus struct {
	Runs          []Progress `json:"runs"`
	PendingScopes int64      `json:"pendingScopes"`
}
