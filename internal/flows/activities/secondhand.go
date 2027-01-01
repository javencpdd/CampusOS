package activities

import (
	"context"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/secondhand/api"
)

type Market interface {
	Prepare(api.Publish) (api.Publish, string, error)
	Begin(context.Context, uuid.UUID, api.Publish) (forum.FeedUpdate, error)
	Describe(context.Context, forum.Activity) (api.Listing, error)
	Change(context.Context, forum.Activity, forum.ActivityChange) (forum.FeedUpdate, error)
}

func (s *Service) PublishListing(ctx context.Context, a identity.Actor, input api.Publish) (forum.Reference, error) {
	in, body, err := s.market.Prepare(input)
	if err != nil {
		return forum.Reference{}, err
	}
	c := command{operation: "secondhand.publish", event: contract.SecondhandListingPublished, key: in.CommandID, input: in}
	p := forum.Projection{Kind: forum.Secondhand, BoardID: in.BoardID, Title: in.Title, Body: body}
	return s.publish(ctx, a, c, p, func(ctx context.Context, id uuid.UUID) (forum.FeedUpdate, error) {
		return s.market.Begin(ctx, id, in)
	})
}

func (s *Service) ReadListing(ctx context.Context, a identity.Actor, id uuid.UUID) (api.Listing, error) {
	var result api.Listing
	err := s.database.Within(ctx, func(ctx context.Context) error {
		post, err := s.forum.Activity(ctx, a, id, forum.Secondhand, false)
		if err != nil {
			return err
		}
		result, err = s.market.Describe(ctx, post)
		return err
	})
	if err != nil {
		return api.Listing{}, err
	}
	return result, nil
}

func (s *Service) ChangeListing(ctx context.Context, a identity.Actor, id uuid.UUID, in forum.ActivityChange) (forum.Reference, error) {
	c := command{operation: "secondhand.change", event: contract.SecondhandListingChanged}
	return s.change(ctx, a, c, id, forum.Secondhand, in, func(ctx context.Context, t forum.Activity) (forum.FeedUpdate, error) {
		return s.market.Change(ctx, t, in)
	})
}
