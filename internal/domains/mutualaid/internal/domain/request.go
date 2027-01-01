package domain

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/mutualaid/api"
)

const (
	Open     = "open"
	Working  = "in_progress"
	Resolved = "resolved"
	Closed   = "closed"
)

type Record struct {
	ID                        uuid.UUID
	Category, Location, State string
	Participant               uuid.UUID
	Revision                  int64
	ChangedAt                 time.Time
}

var categories = map[string]string{"request": "求助", "offer": "提供帮助", "volunteer": "志愿协作", "resource_share": "资源分享"}
var labels = map[string]string{Open: "待参与", Working: "进行中", Resolved: "已完成", Closed: "已关闭"}

func Prepare(in api.Open) (api.Open, string, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Body = strings.TrimSpace(in.Body)
	in.Location = strings.TrimSpace(in.Location)
	name := categories[in.Category]
	if name == "" || in.Body == "" || utf8.RuneCountInString(in.Location) > 80 || strings.IndexFunc(in.Location, unicode.IsControl) >= 0 {
		return api.Open{}, "", forum.ErrInvalid
	}
	prefix := name
	if in.Location != "" {
		prefix += " · " + in.Location
	}
	// Include every user-authored field in the reviewed text.
	return in, prefix + "\n" + in.Body, nil
}

func (r Record) Feed() forum.FeedUpdate {
	return forum.FeedUpdate{Revision: r.Revision, Label: labels[r.State], Archived: r.State == Resolved || r.State == Closed}
}

func (r Record) Actions(a identity.Actor, mine bool) []string {
	switch r.State {
	case Open:
		if mine {
			return []string{"close"}
		}
		return []string{"accept"}
	case Working:
		if mine {
			return []string{"resolve", "release"}
		}
		if r.Participant == a.ID {
			return []string{"release"}
		}
	}
	return []string{}
}

func (r Record) Next(a identity.Actor, mine bool, action string) (Record, error) {
	switch action {
	case "accept":
		if mine {
			return Record{}, identity.ErrForbidden
		}
		if r.State != Open {
			return Record{}, forum.ErrConflict
		}
		r.State = Working
		r.Participant = a.ID
	case "release":
		if r.State != Working {
			return Record{}, forum.ErrConflict
		}
		if !mine && a.ID != r.Participant {
			return Record{}, identity.ErrForbidden
		}
		r.State = Open
		r.Participant = uuid.Nil
	case "resolve":
		if !mine {
			return Record{}, identity.ErrForbidden
		}
		if r.State != Working {
			return Record{}, forum.ErrConflict
		}
		r.State = Resolved
	case "close":
		if !mine {
			return Record{}, identity.ErrForbidden
		}
		if r.State != Open {
			return Record{}, forum.ErrConflict
		}
		r.State = Closed
	default:
		return Record{}, forum.ErrInvalid
	}
	r.Revision++
	return r, nil
}
