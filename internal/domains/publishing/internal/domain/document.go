package domain

import (
	"net/url"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/publishing/api"
)

const (
	MaxBlocks = 300
	MaxSpans  = 2000
	MaxFiles  = 8
)

type Link struct {
	api.Attachment
	ObjectID uuid.UUID
}

type Choice struct {
	ID       uuid.UUID
	Existing bool
	Input    api.Selection
}

func ValidURL(raw string) bool {
	if len(raw) > 2048 || !utf8.ValidString(raw) || !strings.HasPrefix(raw, "https://") ||
		strings.ContainsAny(raw, "\\") || strings.IndexFunc(raw, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) >= 0 {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Opaque != "" || strings.HasSuffix(u.Host, ":") {
		return false
	}
	if port := u.Port(); port != "" {
		n, err := strconv.ParseUint(port, 10, 16)
		if err != nil || n == 0 {
			return false
		}
	}
	return true
}

func valid(s string, single bool) bool {
	return utf8.ValidString(s) && strings.IndexFunc(s, func(r rune) bool {
		return unicode.IsControl(r) && (single || r != '\n' && r != '\t')
	}) < 0
}

// Text validates every mark and produces the same plain-text projection
// for listing, reviewing and indexing. Keep link targets visible to reviewers.
func Text(in api.Manuscript) (string, error) {
	if len(in.Blocks) == 0 || len(in.Blocks) > MaxBlocks || !valid(in.Title, true) || strings.TrimSpace(in.Title) == "" || utf8.RuneCountInString(strings.TrimSpace(in.Title)) > 160 {
		return "", api.ErrInvalid
	}
	var out strings.Builder
	spans := 0
	for i, b := range in.Blocks {
		switch b.Kind {
		case "paragraph", "heading", "quote", "bullet", "code":
		default:
			return "", api.ErrInvalid
		}
		if i > 0 {
			out.WriteByte('\n')
		}
		spans += len(b.Spans)
		if spans > MaxSpans || b.Spans == nil || len(b.Spans) == 0 && b.Kind != "paragraph" {
			return "", api.ErrInvalid
		}
		for _, s := range b.Spans {
			if s.Text == "" || !valid(s.Text, false) || s.Link != "" && !ValidURL(s.Link) {
				return "", api.ErrInvalid
			}
			if (b.Kind == "code" && (s.Code || s.Link != "" || s.Bold || s.Italic)) || s.Code && (s.Link != "" || s.Bold || s.Italic) {
				return "", api.ErrInvalid
			}
			out.WriteString(s.Text)
			if s.Link != "" {
				out.WriteString(" <" + s.Link + ">")
			}
		}
	}
	value := strings.TrimSpace(out.String())
	if value == "" || utf8.RuneCountInString(out.String()) > 20000 {
		return "", api.ErrInvalid
	}
	return value, nil
}

func Choices(files []api.Selection, editing bool) ([]Choice, error) {
	if len(files) > MaxFiles {
		return nil, api.ErrInvalid
	}
	result := make([]Choice, len(files))
	seen := map[uuid.UUID]bool{}
	for i, v := range files {
		v.Caption = strings.TrimSpace(v.Caption)
		if !valid(v.Caption, true) || utf8.RuneCountInString(v.Caption) > 120 {
			return nil, api.ErrInvalid
		}
		key := v.ObjectID
		keep := v.KeepID != ""
		if keep {
			if !editing || v.ObjectID != "" || v.ObjectRevision != 0 {
				return nil, api.ErrInvalid
			}
			key = v.KeepID
		} else if v.ObjectRevision < 1 {
			return nil, api.ErrInvalid
		}
		id, err := uuid.Parse(key)
		if err != nil || id == uuid.Nil || id.String() != key || seen[id] {
			return nil, api.ErrInvalid
		}
		seen[id] = true
		result[i] = Choice{ID: id, Input: v, Existing: keep}
	}
	return result, nil
}

func Revision(q api.Check) (int64, error) {
	n, err := strconv.ParseInt(q.Revision, 10, 64)
	if err != nil || n < 1 || n > 1<<53-1 || strconv.FormatInt(n, 10) != q.Revision {
		return 0, api.ErrInvalid
	}
	return n, nil
}
