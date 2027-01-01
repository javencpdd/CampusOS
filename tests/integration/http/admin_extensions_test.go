package http_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/app"
	ext "github.com/campusos/CampusOS/internal/extensions/api"
	"github.com/campusos/CampusOS/internal/platform/config"
	"github.com/campusos/CampusOS/internal/platform/db"
	sdk "github.com/campusos/CampusOS/sdk/admin-plugins"
	"github.com/campusos/CampusOS/tests/fixtures"
)

const extURL = "/api/admin/extensions"

func extDirectory(t *testing.T, b browser) ext.Directory {
	t.Helper()
	return response[ext.Directory](t, b, "GET", extURL, nil, 200)
}
func addPackage(t *testing.T, b browser, bundle string) ext.Candidate {
	t.Helper()
	input := ext.Add{CommandID: uuid.New(), Bundle: bundle}
	r := response[ext.Reference](t, b, "POST", extURL+"/packages", input, 201)
	d := extDirectory(t, b)
	for _, p := range d.Packages {
		if p.ID == r.ID && p.Trusted && len(p.Rules) > 0 && len(p.Digest) == 64 {
			return ext.Candidate{PackageID: p.ID, Digest: p.Digest}
		}
	}
	t.Fatal("verified package missing")
	return ext.Candidate{}
}
func installPackage(t *testing.T, b browser, p ext.Candidate, name string) string {
	t.Helper()
	r := response[ext.Reference](t, b, "POST", extURL+"/installations", ext.Create{CommandID: uuid.New(), Label: name, Candidate: p}, 201)
	return extURL + "/installations/" + r.ID.String() + "/"
}
func extAction(n int64) ext.Action { return ext.Action{CommandID: uuid.New(), ExpectedRevision: n} }
func approval(n int64, p ext.Candidate, boards ...uuid.UUID) ext.Approval {
	return ext.Approval{Action: extAction(n), Digest: p.Digest, Boards: boards}
}
func startExtensions(t *testing.T) (instance, browser, fixtures.Publisher) {
	t.Helper()
	pub := fixtures.NewPublisher(t)
	s := startConfigured(t, func(c *config.Config) { c.AdminExtensionKeys = pub.Trust })
	return s, s.owner(t), pub
}
func TestAdminExtensionsLifecycle(t *testing.T) {
	t.Parallel()
	s, b, pub := startExtensions(t)
	reviewer := s.withReviewer(t, b)
	reviewer.request(t, "GET", extURL, nil, 403)
	s.signedIn(t, s.data.Author).request(t, "GET", extURL, nil, 401)
	raw := pub.Bundle(t, "1.9.0")
	p := addPackage(t, b, raw)
	if addPackage(t, b, raw) != p {
		t.Fatal("duplicate created")
	}
	var n int
	if err := s.pool.QueryRow(t.Context(), "SELECT count(*) FROM events.outbox WHERE resource_id=$1", p.PackageID).Scan(&n); err != nil || n != 1 {
		t.Fatal("duplicate event", n, err)
	}
	for _, input := range []string{fixtures.NewPublisher(t).Bundle(t, "1.9.0"), strings.Replace(raw, `"payload"`, `"keyId":"campus","payload"`, 1), "{}", strings.Repeat("a", sdk.MaxEnvelope+1)} {
		b.request(t, "POST", extURL+"/packages", ext.Add{CommandID: uuid.New(), Bundle: input}, 400)
	}
	different := pub.Bundle(t, "1.9.0", func(m *sdk.Manifest) { m.Rules = m.Rules[1:] })
	b.request(t, "POST", extURL+"/packages", ext.Add{CommandID: uuid.New(), Bundle: different}, 409)
	fake := p
	fake.Digest = strings.Repeat("0", 64)
	b.request(t, "POST", extURL+"/installations", ext.Create{CommandID: uuid.New(), Label: "x", Candidate: fake}, 409)
	path := installPackage(t, b, p, "申诉复核")
	board := s.data.Board.ID
	reviewer.request(t, "POST", path+"approve", approval(1, p, board), 403)
	b.request(t, "POST", path+"enable", extAction(1), 409)
	b.request(t, "POST", path+"approve", approval(1, p, board, board), 400)
	b.request(t, "POST", path+"approve", approval(1, p, uuid.New()), 404)
	in := approval(1, p, board)
	for range 2 {
		b.request(t, "POST", path+"approve", in, 200)
	}
	in.Digest = "mismatch"
	b.request(t, "POST", path+"approve", in, 409)
	b.request(t, "POST", path+"enable", extAction(2), 200)
	i := extDirectory(t, b).Installations[0]
	if i.GrantEpoch != 1 || i.Revision != 3 || i.Status != "enabled" || !slices.Equal(i.Boards, []uuid.UUID{board}) {
		t.Fatal(i)
	}
	other := addPackage(t, b, pub.Bundle(t, "1.8.0"))
	b.request(t, "POST", path+"rollback", ext.Change{Action: extAction(3), Candidate: other}, 400)
	newer := addPackage(t, b, pub.Bundle(t, "1.10.0"))
	b.request(t, "POST", path+"upgrade", ext.Change{Action: extAction(3), Candidate: newer}, 200)
	b.request(t, "POST", path+"enable", extAction(4), 409)
	b.request(t, "POST", path+"approve", approval(4, p, board), 409)
	b.request(t, "POST", path+"approve", approval(4, newer, board), 200)
	b.request(t, "POST", path+"enable", extAction(5), 200)
	b.request(t, "POST", path+"rollback", ext.Change{Action: extAction(6), Candidate: p}, 200)
	i = extDirectory(t, b).Installations[0]
	if i.GrantEpoch != 3 || i.Revision != 7 || i.Status != "disabled" || len(i.Boards) != 0 || i.PackageID != p.PackageID {
		t.Fatal(i)
	}
	b.request(t, "POST", path+"approve", approval(7, p, board), 200)
	b.request(t, "POST", path+"disable", extAction(8), 200)
	b.request(t, "POST", path+"enable", extAction(9), 409)
	b.request(t, "POST", extURL+"/packages/"+p.PackageID.String()+"/clear", extAction(1), 409)
	b.request(t, "POST", path+"remove", extAction(9), 200)
	dir := extDirectory(t, b)
	if len(dir.Installations) != 0 || len(dir.Packages) != 1 {
		t.Fatal("unreferenced installed bytes retained")
	}
	b.request(t, "POST", extURL+"/packages/"+other.PackageID.String()+"/clear", extAction(1), 200)
	b.request(t, "POST", extURL+"/packages", ext.Add{CommandID: uuid.New(), Bundle: different}, 409)
	if addPackage(t, b, raw) != p {
		t.Fatal("tombstone replaced")
	}
}

func TestAdminExtensionsOneBindingPerBoard(t *testing.T) {
	t.Parallel()
	s, b, pub := startExtensions(t)
	p := addPackage(t, b, pub.Bundle(t, "1.0.0"))
	start := make(chan struct{})
	var results []<-chan int
	for _, label := range []string{"A", "B"} {
		path := installPackage(t, b, p, label)
		b.request(t, "POST", path+"approve", approval(1, p, s.data.Board.ID), 200)
		results = append(results, sendCommand(t, b, "POST", path+"enable", extAction(2), start))
	}
	close(start)
	a, c := <-results[0], <-results[1]
	if !(a == 200 && c == 409 || a == 409 && c == 200) {
		t.Fatalf("got %d and %d", a, c)
	}
}

func TestAdminExtensionsTrustLossSurvivesRestart(t *testing.T) {
	cfg, pool := fixtures.Instance(t)
	data, err := fixtures.Seed(t.Context(), db.New(pool))
	if err != nil {
		t.Fatal(err)
	}
	pub := fixtures.NewPublisher(t)
	for n, keys := range []string{pub.Trust, "", pub.Trust, "bad"} {
		func() {
			cfg.AdminExtensionKeys = keys
			srv, err := app.Start(t.Context(), cfg)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := srv.Stop(); err != nil {
					t.Error(err)
				}
			}()
			s := instance{"http://" + srv.Addr().String(), pool, data}
			b := s.owner(t)
			if n == 0 {
				p := addPackage(t, b, pub.Bundle(t, "1.0.0"))
				path := installPackage(t, b, p, "审核")
				b.request(t, "POST", path+"approve", approval(1, p, data.Board.ID), 200)
				b.request(t, "POST", path+"enable", extAction(2), 200)
				return
			}
			d := extDirectory(t, b)
			i := d.Installations[0]
			if i.Status != "disabled" || i.Revision != 4 || i.GrantEpoch != 2 || len(i.Boards) != 0 || (i.Quarantine != "") != (n != 2) || d.InvalidTrust != (n == 3) {
				t.Fatal(n, i)
			}
			if n == 3 {
				b.request(t, "POST", extURL+"/installations/"+i.ID.String()+"/remove", extAction(4), 200)
			}
		}()
	}
}
