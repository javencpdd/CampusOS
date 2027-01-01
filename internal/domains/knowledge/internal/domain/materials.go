package domain

import (
	"bytes"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

const MaxCollections = 100
const MaxMembers = 200

func Change(id uuid.UUID, c api.Change) bool {
	return c.CommandID != uuid.Nil && c.ExpectedRevision >= 0 && c.ExpectedRevision < 1<<53 && (c.ExpectedRevision == 0) == (id == uuid.Nil)
}

func Valid(r api.Reference) bool {
	return r.ID != uuid.Nil && r.Revision > 0 && r.Revision < 1<<53
}

func Number(raw string) (int64, error) {
	n, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || n < 1 || n >= 1<<53 || strconv.FormatInt(n, 10) != raw {
		return 0, api.ErrInvalid
	}
	return n, nil
}

func text(s string, limit int, lines bool) bool {
	if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > limit {
		return false
	}
	for _, r := range s {
		if lines && (r == '\n' || r == '\t') {
			continue
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Bidi_Control, r) {
			return false
		}
	}
	return true
}

func Collection(in api.SetCollection) (api.SetCollection, error) {
	in.Name = strings.TrimSpace(in.Name)
	if !text(in.Name, 64, false) || len(in.Members) > MaxMembers {
		return api.SetCollection{}, api.ErrInvalid
	}
	switch in.Audience {
	case "public", "campus":
		if len(in.Members) != 0 {
			return api.SetCollection{}, api.ErrInvalid
		}
	case "selected":
		in.Members = slices.Clone(in.Members)
		slices.SortFunc(in.Members, func(a, b uuid.UUID) int { return bytes.Compare(a[:], b[:]) })
		for i, id := range in.Members {
			if id == uuid.Nil || (i > 0 && in.Members[i-1] == id) {
				return api.SetCollection{}, api.ErrInvalid
			}
		}
	default:
		return api.SetCollection{}, api.ErrInvalid
	}
	return in, nil
}

func Material(in api.Write) (api.Write, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Origin = strings.TrimSpace(in.Origin)
	in.Body = strings.TrimSpace(strings.ReplaceAll(in.Body, "\r\n", "\n"))
	if !Valid(in.Collection) || (in.Action != "draft" && in.Action != "publish") || !text(in.Title, 160, false) || !text(in.Origin, 160, false) || !text(in.Body, 20000, true) {
		return api.Write{}, api.ErrInvalid
	}
	return in, nil
}
