package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	docs "github.com/campusos/CampusOS/internal/domains/documents/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/api"
	"github.com/campusos/CampusOS/internal/domains/knowledge/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
)

type DocumentSelections interface {
	Choice(context.Context, uuid.UUID, uuid.UUID, bool) (api.DocumentChoice, error)
	Selected(context.Context, uuid.UUID) ([]api.DocumentChoice, error)
	SaveChoice(context.Context, uuid.UUID, uuid.UUID, api.ChooseDocument) (api.Reference, error)
	Invalidate(context.Context, uuid.UUID, int64) error
}

type Filters interface {
	Run(context.Context)
	Candidate(uuid.UUID, api.DocumentChoice, string) (bool, bool)
	Put(uuid.UUID, api.DocumentChoice, string, string)
	Forget(uuid.UUID)
}

func (s Service) member(ctx context.Context, a identity.Actor) error {
	if !a.Is(identity.User) {
		return identity.ErrForbidden
	}
	return s.Accounts.CheckSession(ctx, a)
}

func (s Service) Choice(ctx context.Context, a identity.Actor, id uuid.UUID) (api.DocumentChoice, error) {
	var out api.DocumentChoice
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.member(ctx, a); err != nil {
			return err
		}
		v, err := s.Store.Choice(ctx, a.ID, id, false)
		out = v
		return err
	})
	if err != nil {
		return api.DocumentChoice{}, err
	}
	return out, nil
}

func (s Service) Choices(ctx context.Context, a identity.Actor) (api.Choices, error) {
	out := api.Choices{Items: []api.SelectedDocument{}}
	err := s.DB.Within(ctx, func(ctx context.Context) error {
		if err := s.member(ctx, a); err != nil {
			return err
		}
		chosen, err := s.Store.Selected(ctx, a.ID)
		if err != nil {
			return err
		}
		for _, c := range chosen {
			v, err := s.Documents.IndexText(ctx, a, docs.Reference{ID: c.ID, Revision: c.DocumentRevision}, false)
			if err != nil && !errors.Is(err, docs.ErrHidden) {
				return err
			}
			item := api.SelectedDocument{DocumentChoice: c, Current: err == nil}
			if item.Current {
				item.Title = v.Title
			}
			out.Items = append(out.Items, item)
		}
		return nil
	})
	if err != nil {
		return api.Choices{}, err
	}
	return out, nil
}

func (s Service) Choose(ctx context.Context, a identity.Actor, id uuid.UUID, in api.ChooseDocument) (api.Reference, error) {
	if err := domain.Selection(id, in); err != nil {
		return api.Reference{}, err
	}
	key := commands.Key{Actor: audit.Actor{Kind: "user", ID: a.ID}, Operation: "knowledge.chooseDocument", ID: in.CommandID}
	payload := struct {
		ID    uuid.UUID
		Input api.ChooseDocument
	}{id, in}
	v, err := commands.Execute(ctx, s.DB, key, payload, contract.KnowledgeDocumentChanged, func(ctx context.Context) error {
		return s.member(ctx, a)
	}, func(ctx context.Context) (commands.Result, error) {
		old, err := s.Store.Choice(ctx, a.ID, id, true)
		if err != nil {
			return commands.Result{}, err
		}
		if old.Revision != in.ExpectedRevision {
			return commands.Result{}, api.ErrConflict
		}
		if in.Mode == domain.Off {
			// Allow withdrawal even after removal or a version change.
			if old.Mode == domain.Off || old.DocumentRevision != in.DocumentRevision {
				return commands.Result{}, api.ErrConflict
			}
		} else {
			if old.Mode == in.Mode && old.DocumentRevision == in.DocumentRevision {
				return commands.Result{}, api.ErrConflict
			}
			_, err := s.Documents.IndexText(ctx, a, docs.Reference{ID: id, Revision: in.DocumentRevision}, in.Mode == domain.Text)
			if err != nil {
				return commands.Result{}, documentError(err)
			}
		}
		ref, err := s.Store.SaveChoice(ctx, a.ID, id, in)
		return commands.Result(ref), err
	})
	if errors.Is(err, commands.ErrConflict) {
		err = api.ErrConflict
	}
	if err != nil {
		return api.Reference{}, err
	}
	s.Filters.Forget(id)
	return api.Reference(v), nil
}

func documentError(err error) error {
	if errors.Is(err, docs.ErrHidden) {
		return api.ErrHidden
	}
	if errors.Is(err, docs.ErrTextUnavailable) {
		return api.ErrText
	}
	return err
}

func (s Service) readDocument(ctx context.Context, a identity.Actor, c api.DocumentChoice) (api.Reading, error) {
	if c.Mode != domain.Title && c.Mode != domain.Text {
		return api.Reading{}, api.ErrHidden
	}
	v, err := s.Documents.IndexText(ctx, a, docs.Reference{ID: c.ID, Revision: c.DocumentRevision}, c.Mode == domain.Text)
	if err != nil {
		return api.Reading{}, documentError(err)
	}
	src := api.Citation{Kind: domain.Documents, ID: c.ID, Revision: c.DocumentRevision, ScopeRevision: c.Revision}
	return api.Reading{Source: src, Title: v.Title, Origin: "我的文档", Time: v.Time, Body: v.Body}, nil
}

func (s Service) resolveDocument(ctx context.Context, a identity.Actor, ref api.Citation) (api.Reading, error) {
	if !a.Is(identity.User) {
		return api.Reading{}, api.ErrHidden
	}
	c, err := s.Store.Choice(ctx, a.ID, ref.ID, false)
	if err != nil {
		return api.Reading{}, err
	}
	if !domain.Current(ref, c) {
		return api.Reading{}, api.ErrHidden
	}
	return s.readDocument(ctx, a, c)
}
