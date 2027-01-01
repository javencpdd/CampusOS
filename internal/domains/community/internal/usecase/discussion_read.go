package usecase

import (
	"context"
	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/paging"
	"github.com/google/uuid"
)

type profiles interface {
	Sessions
	DisplayNames(context.Context, []uuid.UUID) (map[uuid.UUID]string, error)
}
type comments interface {
	InteractionTarget(context.Context, string, uuid.UUID) (api.Evidence, error)
	ThreadLikes(context.Context, uuid.UUID, uuid.UUID) (api.Reaction, error)
	Replies(context.Context, uuid.UUID, uuid.UUID, uuid.UUID, paging.Position) ([]domain.ReplyRow, error)
}

func Discussion(ctx context.Context, d *db.Database, people profiles, store comments, a identity.Actor, thread uuid.UUID, q api.DiscussionQuery) (api.Discussion, error) {
	scope := "discussion/" + a.ID.String() + "/" + thread.String()
	pos, err := paging.Parse(scope, q.Cursor)
	if err != nil {
		return api.Discussion{}, api.ErrInvalid
	}
	var reply uuid.UUID
	if q.ReplyID != "" {
		reply, err = uuid.Parse(q.ReplyID)
		if q.Cursor != "" || err != nil || reply == uuid.Nil || reply.String() != q.ReplyID {
			return api.Discussion{}, api.ErrInvalid
		}
	}
	out := api.Discussion{Items: []api.Reply{}}
	err = d.Within(ctx, func(ctx context.Context) error {
		if err := RequireUser(ctx, people, a); err != nil {
			return err
		}
		post, err := store.InteractionTarget(ctx, "thread", thread)
		if err != nil {
			return err
		}
		out.ThreadRevision = post.Revision
		out.Like, err = store.ThreadLikes(ctx, a.ID, thread)
		if err != nil {
			return err
		}
		rows, err := store.Replies(ctx, a.ID, thread, reply, pos)
		if err != nil {
			return err
		}
		if reply != uuid.Nil && len(rows) == 0 {
			return api.ErrNotFound
		}
		if len(rows) > paging.Size {
			rows = rows[:paging.Size]
			last := rows[len(rows)-1].Reply
			out.NextCursor = paging.Format(scope, last.CreatedAt, last.ID)
		}
		ids := []uuid.UUID{post.AuthorID}
		for _, r := range rows {
			ids = append(ids, r.AuthorID)
		}
		names, err := people.DisplayNames(ctx, ids)
		if err != nil {
			return err
		}
		name := func(id uuid.UUID) string {
			if names[id] == "" {
				return "校园成员"
			}
			return names[id]
		}
		out.AuthorName = name(post.AuthorID)
		for _, r := range rows {
			r.Reply.DisplayName = name(r.AuthorID)
			out.Items = append(out.Items, r.Reply)
		}
		return nil
	})
	if err != nil {
		return api.Discussion{}, err
	}
	return out, nil
}
