package activities

import (
	"context"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/mutualaid/api"
)

type Aid interface {
	Prepare(api.Open) (api.Open, string, error)
	Begin(context.Context, uuid.UUID, api.Open) (forum.FeedUpdate, error)
	Describe(context.Context, identity.Actor, forum.Activity) (api.Request, error)
	Change(context.Context, identity.Actor, forum.Activity, forum.ActivityChange) (forum.FeedUpdate, error)
}

func (s *Service) OpenRequest(ctx context.Context, a identity.Actor, input api.Open) (forum.Reference, error) {
	in, body, err := s.aid.Prepare(input)
	if err != nil {
		return forum.Reference{}, err
	}
	c := command{operation: "mutualaid.open", event: contract.MutualaidRequestOpened, key: in.CommandID, input: in}
	p := forum.Projection{Kind: forum.MutualAid, BoardID: in.BoardID, Title: in.Title, Body: body}
	return s.publish(ctx, a, c, p, func(ctx context.Context, id uuid.UUID) (forum.FeedUpdate, error) {
		return s.aid.Begin(ctx, id, in)
	})
}

func (s *Service) ReadRequest(ctx context.Context, a identity.Actor, id uuid.UUID) (api.Request, error) {
	var result api.Request
	err := s.database.Within(ctx, func(ctx context.Context) error {
		post, err := s.forum.Activity(ctx, a, id, forum.MutualAid, false)
		if err != nil {
			return err
		}
		result, err = s.aid.Describe(ctx, a, post)
		return err
	})
	if err != nil {
		return api.Request{}, err
	}
	return result, nil
}

func (s *Service) ChangeRequest(ctx context.Context, a identity.Actor, id uuid.UUID, in forum.ActivityChange) (forum.Reference, error) {
	c := command{operation: "mutualaid.change", event: contract.MutualaidRequestChanged}
	return s.change(ctx, a, c, id, forum.MutualAid, in, func(ctx context.Context, t forum.Activity) (forum.FeedUpdate, error) {
		return s.aid.Change(ctx, a, t, in)
	})
}
