package usecase

import (
	"context"

	"github.com/google/uuid"

	assets "github.com/campusos/CampusOS/internal/domains/assets/api"
	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/publishing/api"
)

type Source struct {
	ID       uuid.UUID
	Review   bool
	Revision int64
}

// User reads must pass the current community rule. Review reads use only
// the evidence already granted for this specific case and independent
// reviewer. Both owners lock their facts through the enclosing transaction.
func (s Service) authorize(ctx context.Context, a identity.Actor, source Source) (api.Version, error) {
	if source.Review {
		detail, err := s.Reviews.Detail(ctx, a, source.ID)
		if err != nil {
			return api.Version{}, err
		}
		if detail.Case.Target.Kind != "thread" || detail.ContentKind != forum.Article ||
			detail.CurrentRevision != source.Revision || detail.Body == "" {
			return api.Version{}, api.ErrHidden
		}
		return api.Version{ID: detail.Case.Target.ID, Revision: source.Revision}, nil
	}
	t, err := s.Forum.Get(ctx, a, source.ID)
	if err != nil {
		return api.Version{}, err
	}
	if t.Kind != forum.Article || t.Revision != source.Revision {
		return api.Version{}, api.ErrHidden
	}
	return api.Version{ID: t.ID, Revision: t.Revision}, nil
}

func (s Service) Read(ctx context.Context, a identity.Actor, source Source) (api.Article, error) {
	var out api.Article
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		v, err := s.authorize(ctx, a, source)
		if err != nil {
			return err
		}
		blocks, err := s.Store.Document(ctx, v)
		if err != nil {
			return err
		}
		links, err := s.Store.Files(ctx, v.ID)
		if err != nil {
			return err
		}
		out = api.Article{Version: v, Blocks: blocks, Files: make([]api.Attachment, len(links))}
		for i, link := range links {
			out.Files[i] = link.Attachment
		}
		return nil
	})
	if err != nil {
		return api.Article{}, translate(err)
	}
	return out, nil
}

func (s Service) Open(ctx context.Context, a identity.Actor, source Source, fileID uuid.UUID) (assets.Opened, error) {
	var out assets.Opened
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		v, err := s.authorize(ctx, a, source)
		if err != nil {
			return err
		}
		links, err := s.Store.Files(ctx, v.ID)
		if err != nil {
			return err
		}
		for _, link := range links {
			if link.ID == fileID {
				out, err = s.Library.OpenBound(ctx, binding(link))
				return err
			}
		}
		return api.ErrHidden
	})
	if err != nil {
		if out.File != nil {
			out.File.Close()
		}
		return assets.Opened{}, translate(err)
	}
	return out, nil
}
