package usecase

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/community/internal/domain"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

type userSession struct{ err error }

func (s userSession) CheckSession(context.Context, identity.Actor) error { return s.err }

type unfiltered struct {
	domain.Record
	called bool
}

func (s *unfiltered) ReadThread(context.Context, uuid.UUID, uuid.UUID) (domain.Record, error) {
	s.called = true
	return s.Record, nil
}

func TestNeverExposeAStaleOrOverbroadRow(t *testing.T) {
	actor := identity.Actor{ID: uuid.New(), Kind: identity.User, Revision: 1, SessionID: uuid.New()}
	post := api.Thread{Reference: api.Reference{ID: uuid.New(), Revision: 1}, Body: "private"}
	store := &unfiltered{Record: domain.Record{Access: domain.Access{AuthorID: uuid.New(), BoardEnabled: true, Visibility: api.Owner, Status: "published"}, Post: post}}
	got, err := Get(t.Context(), userSession{identity.ErrUnauthenticated}, store, actor, post.ID)
	if store.called || !errors.Is(err, identity.ErrUnauthenticated) || !reflect.DeepEqual(got, api.Thread{}) {
		t.Fatal("read without active session")
	}
	got, err = Get(t.Context(), userSession{}, store, actor, post.ID)
	if !store.called || !errors.Is(err, api.ErrNotFound) || !reflect.DeepEqual(got, api.Thread{}) {
		t.Fatal("returned another person's private post")
	}
	store.Visibility = api.Members
	got, err = Get(t.Context(), userSession{}, store, actor, uuid.New())
	if !errors.Is(err, api.ErrNotFound) || !reflect.DeepEqual(got, api.Thread{}) {
		t.Fatal("returned wrong resource")
	}
}
