// Package activities coordinates the public post and the separately
// versioned aid request or listing. Rules and SQL stay with their owners.
package activities

import (
	"context"
	"errors"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
	"github.com/campusos/CampusOS/internal/platform/db"
)

type Accounts interface {
	CheckSession(context.Context, identity.Actor) error
}
type Community interface {
	CheckBoard(context.Context, uuid.UUID) error
	Project(context.Context, identity.Actor, forum.Projection) (forum.Reference, error)
	Activity(context.Context, identity.Actor, uuid.UUID, string, bool) (forum.Activity, error)
	SetActivity(context.Context, forum.Reference, string, forum.FeedUpdate) error
}

type Service struct {
	database *db.Database
	accounts Accounts
	forum    Community
	aid      Aid
	market   Market
}

func New(d *db.Database, accounts Accounts, forum Community, aid Aid, market Market) *Service {
	return &Service{d, accounts, forum, aid, market}
}

type command struct {
	operation string
	event     contract.Name
	key       uuid.UUID
	input     any
	check     commands.Check
	apply     commands.Apply
}

func (s *Service) commit(ctx context.Context, a identity.Actor, c command) (forum.Reference, error) {
	if !a.Is(identity.User) {
		return forum.Reference{}, identity.ErrForbidden
	}
	if c.key == uuid.Nil {
		return forum.Reference{}, forum.ErrInvalid
	}
	key := commands.Key{ID: c.key, Actor: audit.Actor{Kind: string(a.Kind), ID: a.ID}, Operation: c.operation}
	result, err := commands.Execute(ctx, s.database, key, c.input, c.event, c.check, c.apply)
	if errors.Is(err, commands.ErrConflict) {
		err = forum.ErrConflict
	}
	if err != nil {
		return forum.Reference{}, err
	}
	return forum.Reference{ID: result.ID, Revision: result.Revision}, nil
}

type begin func(context.Context, uuid.UUID) (forum.FeedUpdate, error)

func (s *Service) publish(ctx context.Context, a identity.Actor, c command, p forum.Projection, insert begin) (forum.Reference, error) {
	if p.BoardID == uuid.Nil {
		return forum.Reference{}, forum.ErrInvalid
	}
	p.Visibility = forum.Members
	c.check = func(ctx context.Context) error {
		if err := s.accounts.CheckSession(ctx, a); err != nil {
			return err
		}
		return s.forum.CheckBoard(ctx, p.BoardID)
	}
	c.apply = func(ctx context.Context) (commands.Result, error) {
		post, err := s.forum.Project(ctx, a, p)
		if err != nil {
			return commands.Result{}, err
		}
		feed, err := insert(ctx, post.ID)
		if err != nil {
			return commands.Result{}, err
		}
		return commands.Result{ID: post.ID, Revision: feed.Revision}, s.forum.SetActivity(ctx, post, p.Kind, feed)
	}
	return s.commit(ctx, a, c)
}

type advance func(context.Context, forum.Activity) (forum.FeedUpdate, error)

func (s *Service) change(ctx context.Context, a identity.Actor, c command, id uuid.UUID, kind string, in forum.ActivityChange, apply advance) (forum.Reference, error) {
	if id == uuid.Nil || in.ThreadRevision < 1 || in.ExpectedRevision < 1 || in.Action == "" {
		return forum.Reference{}, forum.ErrInvalid
	}
	c.key = in.CommandID
	c.input = struct {
		ID uuid.UUID
		forum.ActivityChange
	}{id, in}
	// Lock the visible thread first, in the same order as moderation.
	// A completed transition may be replayed, even if it archived the post.
	var post forum.Activity
	c.check = func(ctx context.Context) error {
		var err error
		post, err = s.forum.Activity(ctx, a, id, kind, true)
		return err
	}
	c.apply = func(ctx context.Context) (commands.Result, error) {
		if post.Revision != in.ThreadRevision || post.Archived {
			return commands.Result{}, forum.ErrConflict
		}
		feed, err := apply(ctx, post)
		if err != nil {
			return commands.Result{}, err
		}
		return commands.Result{ID: id, Revision: feed.Revision}, s.forum.SetActivity(ctx, post.Reference, kind, feed)
	}
	return s.commit(ctx, a, c)
}
