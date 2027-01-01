package fixtures

import (
	"context"
	"crypto/rand"
	_ "embed"
	"strings"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/community"
	posts "github.com/campusos/CampusOS/internal/domains/community/api"
	"github.com/campusos/CampusOS/internal/domains/identity"
	accounts "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/db"
)

// Shared by isolated browser and packaged deployment scenarios.
//
//go:embed reading.txt
var sharedReading string

type Person struct {
	Account  accounts.Account
	Login    string
	Password string
}

type Campus struct {
	Author, Reader, Admin Person
	Board                 posts.Board
	Shared, Private       posts.Reference
}

// Seed is only used with disposable test databases. There are no universal
// passwords. Setup is atomic across the identity and community owners.
func Seed(ctx context.Context, database *db.Database) (Campus, error) {
	users := identity.New(database)
	forum := community.New(database, users)
	var c Campus
	err := database.Within(ctx, func(ctx context.Context) error {
		var err error
		for _, in := range []struct {
			person      *Person
			kind        accounts.Kind
			login, name string
		}{
			{&c.Author, accounts.User, "author", "林同学"},
			{&c.Reader, accounts.User, "reader", "陈同学"},
			{&c.Admin, accounts.Admin, "author", "校园管理员"},
		} {
			p := in.person
			p.Login, p.Password = in.login, rand.Text()
			if in.kind == accounts.Admin {
				p.Account, err = users.BootstrapAdmin(ctx, accounts.SignUp{Login: p.Login, DisplayName: in.name, Password: p.Password})
			} else {
				p.Account, err = users.CreateAccount(ctx, accounts.CreateAccount{Kind: in.kind, Login: p.Login, DisplayName: in.name, Password: p.Password})
			}
			if err != nil {
				return err
			}
		}
		admin, err := users.SignIn(ctx, accounts.Admin, c.Admin.Login, c.Admin.Password)
		if err != nil {
			return err
		}
		board, err := forum.AddBoard(ctx, admin.Account.Actor, posts.NewBoard{CommandID: uuid.New(), Name: "校园生活"})
		if err != nil {
			return err
		}
		c.Board = posts.Board{ID: board.ID, Name: "校园生活"}
		err = users.SignOut(ctx, accounts.Admin, admin.Token)
		if err != nil {
			return err
		}
		login, err := users.SignIn(ctx, accounts.User, c.Author.Login, c.Author.Password)
		if err != nil {
			return err
		}
		title, body, _ := strings.Cut(strings.TrimSpace(sharedReading), "\n")
		c.Shared, err = forum.CreateThread(ctx, login.Account.Actor, posts.NewThread{CommandID: uuid.New(),
			BoardID: c.Board.ID, Title: title, Body: body, Visibility: posts.Members,
		})
		if err != nil {
			return err
		}
		c.Private, err = forum.CreateThread(ctx, login.Account.Actor, posts.NewThread{CommandID: uuid.New(),
			BoardID: c.Board.ID, Title: "我的读书笔记", Body: "仅自己可见的阅读清单", Visibility: posts.Owner,
		})
		if err != nil {
			return err
		}
		return users.SignOut(ctx, accounts.User, login.Token)
	})
	if err != nil {
		return Campus{}, err
	}
	return c, nil
}
