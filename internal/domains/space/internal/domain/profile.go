package domain

import (
	"strconv"

	"github.com/google/uuid"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	"github.com/campusos/CampusOS/internal/domains/space/api"
)

type Profile struct {
	api.Reference
	Owner                        uuid.UUID
	Bio                          string
	Members                      bool
	ThemeID, BindingID, ObjectID uuid.UUID
	Presentation                 api.Presentation
}

func (p Profile) Binding() assets.Binding {
	return assets.Binding{ID: p.BindingID, Source: "space", ObjectID: p.ObjectID}
}
func (p Profile) Theme() string {
	if p.ThemeID == uuid.Nil {
		return ""
	}
	return p.ThemeID.String()
}

func Revision(s string) (int64, error) {
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n <= 0 || n > 1<<53-1 || strconv.FormatInt(n, 10) != s {
		return 0, api.ErrInvalid
	}
	return n, nil
}
func normalizeID(s string) (uuid.UUID, error) {
	if s == "" {
		return uuid.Nil, nil
	}
	id, err := uuid.Parse(s)
	if err != nil || id == uuid.Nil || s != id.String() {
		return uuid.Nil, api.ErrInvalid
	}
	return id, nil
}

type Update struct {
	api.Save
	Theme, Object, Template uuid.UUID
}

func Bio(s string) (string, bool) { return cleanText(s, 300) }
func Prepare(in api.Save) (Update, error) {
	var ok bool
	in.Bio, ok = Bio(in.Bio)
	if in.CommandID == uuid.Nil || in.ExpectedRevision < 0 || in.ExpectedRevision >= 1<<53-1 || !ok {
		return Update{}, api.ErrInvalid
	}
	if in.Presentation != nil {
		copy := *in.Presentation
		in.Presentation = &copy
	}
	template, err := presentation(in.Presentation)
	if err != nil {
		return Update{}, err
	}
	theme, err := normalizeID(in.ThemeID)
	if err != nil {
		return Update{}, err
	}
	object, err := normalizeID(in.FileID)
	if err != nil {
		return Update{}, err
	}
	switch in.Avatar {
	case "keep", "remove":
		if object != uuid.Nil || in.FileRevision != 0 {
			return Update{}, api.ErrInvalid
		}
	case "replace":
		if object == uuid.Nil || in.FileRevision < 1 {
			return Update{}, api.ErrInvalid
		}
	default:
		return Update{}, api.ErrInvalid
	}
	return Update{Save: in, Theme: theme, Object: object, Template: template}, nil
}
