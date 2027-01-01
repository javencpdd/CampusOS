package usecase

import (
	"context"
	"errors"

	"github.com/google/uuid"

	contract "github.com/campusos/CampusOS/contracts/events"
	community "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	moderation "github.com/campusos/CampusOS/internal/domains/moderation/api"
	"github.com/campusos/CampusOS/internal/domains/notifications/api"
	"github.com/campusos/CampusOS/internal/domains/notifications/internal/domain"
	"github.com/campusos/CampusOS/internal/platform/audit"
	"github.com/campusos/CampusOS/internal/platform/commands"
	"github.com/campusos/CampusOS/internal/platform/db"
	"github.com/campusos/CampusOS/internal/platform/paging"
)

type Store interface {
	Deliver(context.Context, contract.Envelope, string, []uuid.UUID) error
	List(context.Context, uuid.UUID, bool, paging.Position) ([]domain.Notice, error)
	Mark(context.Context, uuid.UUID, uuid.UUID) error
	Preferences(context.Context, uuid.UUID) (api.Preferences, error)
	Change(context.Context, uuid.UUID, api.Update) (int64, error)
}

type Inbox struct {
	Aid      api.AidUpdates
	DB       *db.Database
	Store    Store
	Sessions interface {
		CheckSession(context.Context, identity.Actor) error
	}
	Forum interface {
		NoticeFacts(context.Context, []community.NoticeKey) (map[community.NoticeKey]community.Notice, error)
	}
	Cases interface {
		NoticeRecipients(context.Context, uuid.UUID, int64) (moderation.Recipients, error)
		Outcomes(context.Context, uuid.UUID, []uuid.UUID) (map[uuid.UUID]moderation.Outcome, error)
	}
}

func (i Inbox) current(ctx context.Context, a identity.Actor) error {
	if !a.Is(identity.User) {
		return identity.ErrForbidden
	}
	return i.Sessions.CheckSession(ctx, a)
}

func (i Inbox) List(ctx context.Context, a identity.Actor, q api.Query) (api.Page, error) {
	if err := i.current(ctx, a); err != nil {
		return api.Page{}, err
	}
	if q.View == "" {
		q.View = "all"
	}
	if q.View != "all" && q.View != "unread" {
		return api.Page{}, api.ErrInvalid
	}
	scope := "notifications/" + a.ID.String() + "/" + q.View
	pos, err := paging.Parse(scope, q.Cursor)
	if err != nil {
		return api.Page{}, api.ErrInvalid
	}
	rows, err := i.Store.List(ctx, a.ID, q.View == "unread", pos)
	if err != nil {
		return api.Page{}, err
	}
	page := api.Page{Items: []api.Item{}}
	// A fully filtered page still advances: never loop indefinitely or scan
	// an unbounded history to find twenty currently visible notifications.
	if len(rows) > paging.Size {
		rows = rows[:paging.Size]
		last := rows[len(rows)-1]
		page.NextCursor = paging.Format(scope, last.OccurredAt, last.ID)
	}
	var social []community.NoticeKey
	var cases []uuid.UUID
	for _, r := range rows {
		if r.Social() {
			social = append(social, r.Key())
		} else {
			cases = append(cases, r.ResourceID)
		}
	}
	outcomes, err := i.Cases.Outcomes(ctx, a.ID, cases)
	if err != nil {
		return api.Page{}, err
	}
	facts, states, err := i.socialFacts(ctx, social)
	if err != nil {
		return api.Page{}, err
	}
	for _, n := range rows {
		if v, ok := n.Render(a.ID, facts, outcomes); ok {
			if n.Kind == "aid" {
				v.State = states[n.Key()]
			}
			page.Items = append(page.Items, v)
		}
	}
	return page, nil
}

func (i Inbox) Mark(ctx context.Context, a identity.Actor, id uuid.UUID) error {
	return i.DB.Within(ctx, func(ctx context.Context) error {
		if err := i.current(ctx, a); err != nil {
			return err
		}
		return i.Store.Mark(ctx, a.ID, id)
	})
}

func (i Inbox) Preferences(ctx context.Context, a identity.Actor) (api.Preferences, error) {
	if err := i.current(ctx, a); err != nil {
		return api.Preferences{}, err
	}
	return i.Store.Preferences(ctx, a.ID)
}

func (i Inbox) Change(ctx context.Context, a identity.Actor, in api.Update) (api.Preferences, error) {
	if !a.Is(identity.User) {
		return api.Preferences{}, identity.ErrForbidden
	}
	if in.CommandID == uuid.Nil || in.ExpectedRevision < 0 {
		return api.Preferences{}, api.ErrInvalid
	}
	key := commands.Key{Actor: audit.Actor{Kind: string(a.Kind), ID: a.ID}, Operation: "notifications.updatePreferences", ID: in.CommandID}
	out, err := commands.Execute(ctx, i.DB, key, in, contract.NotificationsPreferencesChanged, func(ctx context.Context) error { return i.current(ctx, a) }, func(ctx context.Context) (commands.Result, error) {
		version, err := i.Store.Change(ctx, a.ID, in)
		return commands.Result{ID: a.ID, Revision: version}, err
	})
	if errors.Is(err, commands.ErrConflict) {
		return api.Preferences{}, api.ErrConflict
	}
	return api.Preferences{Replies: in.Replies, Likes: in.Likes, Aid: in.Aid, Revision: out.Revision}, err
}
