package usecase

import (
	"context"
	"io"
	"unicode/utf8"

	"github.com/campusos/CampusOS/internal/domains/documents/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

// IndexText must run inside the same transaction as the selection check.
// Title-only access never opens a file. No PDF or image parser runs here.
func (s Service) IndexText(ctx context.Context, a identity.Actor, ref api.Reference, full bool) (api.IndexText, error) {
	if !s.DB.InTransaction(ctx) {
		return api.IndexText{}, api.ErrInvalid
	}
	h, err := s.check(ctx, a, ref)
	if err != nil {
		return api.IndexText{}, err
	}
	v, err := s.Store.File(ctx, h.ID, h.Current)
	if err != nil {
		return api.IndexText{}, err
	}
	out := api.IndexText{Title: h.Title, Time: v.CreatedAt}
	if !full {
		return out, nil
	}
	if v.MediaType != "text/plain" || v.Size > api.TextLimit {
		return api.IndexText{}, api.ErrTextUnavailable
	}
	file, err := s.Library.OpenBound(ctx, v.Binding())
	if err != nil {
		return api.IndexText{}, translate(err)
	}
	defer file.File.Close()
	if file.ID != v.ObjectID || file.Size != v.Size || file.MediaType != v.MediaType {
		return api.IndexText{}, api.ErrHidden
	}
	text, err := io.ReadAll(io.LimitReader(file.File, api.TextLimit+1))
	if err != nil {
		return api.IndexText{}, err
	}
	if int64(len(text)) != v.Size || !utf8.Valid(text) {
		return api.IndexText{}, api.ErrHidden
	}
	out.Body = string(text)
	return out, nil
}
