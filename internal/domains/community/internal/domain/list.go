package domain

import (
	"encoding/base64"
	"encoding/binary"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

const PageSize = 20

type Selection struct {
	Tag      string
	Kind     string
	BoardID  uuid.UUID
	Mine     bool
	Before   time.Time
	BeforeID uuid.UUID
}

type ListRow struct {
	Access
	Summary api.ThreadSummary
}

func (s Selection) Allows(actor identity.Actor, r ListRow) bool {
	if !r.Access.ReadableBy(actor) || (s.Kind != "" && r.Summary.Kind != s.Kind) || (s.BoardID != uuid.Nil && s.BoardID != r.Summary.Board.ID) {
		return false
	}
	if s.Mine {
		return actor.ID == r.AuthorID
	}
	return r.Visibility == api.Members && !r.Summary.Archived
}

// The cursor contains only a position and the chosen filters. It conveys
// no authority. PostgreSQL uses microsecond precision for timestamptz.
func (s Selection) Cursor(last api.ThreadSummary) string {
	var raw [41]byte
	if s.Mine {
		raw[0] = 1
	}
	// The low bit records scope. Every allowed kind has its own tag so
	// the unfiltered cursor format stays compatible.
	switch s.Kind {
	case api.Post:
		raw[0] |= 2
	case api.Article:
		raw[0] |= 4
	case api.MutualAid:
		raw[0] |= 6
	case api.Secondhand:
		raw[0] |= 8
	}
	copy(raw[1:17], s.BoardID[:])
	binary.BigEndian.PutUint64(raw[17:25], uint64(last.CreatedAt.UnixMicro()))
	copy(raw[25:], last.ID[:])
	return base64.RawURLEncoding.EncodeToString(raw[:])
}

func (s Selection) TagScope() string {
	scope := "members/"
	if s.Mine {
		scope = "mine/"
	}
	return scope + s.BoardID.String() + "/" + s.Kind + "/" + s.Tag
}
func Select(q api.ThreadQuery) (Selection, error) {
	s := Selection{Mine: q.Scope == "mine", Kind: q.Kind}
	switch q.Kind {
	case "", api.Post, api.Article, api.MutualAid, api.Secondhand:
	default:
		return Selection{}, api.ErrInvalid
	}
	if q.Scope != "" && q.Scope != "members" && !s.Mine {
		return Selection{}, api.ErrInvalid
	}
	if q.BoardID != "" {
		id, err := uuid.Parse(q.BoardID)
		if err != nil || id == uuid.Nil || id.String() != q.BoardID {
			return Selection{}, api.ErrInvalid
		}
		s.BoardID = id
	}
	if q.Tag != "" {
		t, err := ParseTag(q.Tag)
		if err != nil {
			return Selection{}, err
		}
		s.Tag = t.Norm
		if q.Cursor != "" {
			return Selection{}, api.ErrInvalid
		}
		return s, nil
	}
	if q.Cursor != "" {
		raw, err := base64.RawURLEncoding.Strict().DecodeString(q.Cursor)
		if err != nil || len(raw) != 41 {
			return Selection{}, api.ErrInvalid
		}
		s.Before = time.UnixMicro(int64(binary.BigEndian.Uint64(raw[17:25]))).UTC()
		copy(s.BeforeID[:], raw[25:])
		last := api.ThreadSummary{Reference: api.Reference{ID: s.BeforeID}, CreatedAt: s.Before}
		if s.Before.Year() < 1 || s.Before.Year() > 9999 || s.BeforeID == uuid.Nil || s.Cursor(last) != q.Cursor {
			return Selection{}, api.ErrInvalid
		}
	}
	return s, nil
}
