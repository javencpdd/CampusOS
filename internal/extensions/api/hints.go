package api

import (
	sdk "github.com/campusos/CampusOS/sdk/admin-plugins"
	"github.com/google/uuid"
)

type Binding struct {
	Installation uuid.UUID
	Board        uuid.UUID
	Revision     int64
	Epoch        int64
	Digest       string
}

type Row = sdk.Row
type Filter = sdk.Filter
type Match = sdk.Match
