package http_test

import (
	"net/http"
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/connectors/api"
	knowledge "github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

// The test client signs the requests emitted by the common concurrency
// helpers without adding a browser cookie jar.
func (m machineClient) RoundTrip(r *http.Request) (*http.Response, error) {
	req := r.Clone(r.Context())
	req.Header.Set("Authorization", "Bearer "+m.key)
	return http.DefaultTransport.RoundTrip(req)
}

func TestConnectorsBindingOrder(t *testing.T) {
	s, m := startMachine(t)
	owner := s.owner(t)
	c := response[knowledge.Reference](t, owner, "POST", collections, grouping("public"), 201)
	b := response[api.Reference](t, owner, "PUT", bindings, binding(t, owner, c), 200)
	find := api.Search{RequestID: uuid.New(), Query: "图书馆"}
	client := browser{root: s.root, client: &http.Client{Transport: m}}
	if got := simultaneous(t, client, "POST", lookup, find, find, find); !slices.Equal(got, []int{200, 200, 200}) {
		t.Fatal(got)
	}
	if page := response[api.Page](t, owner, "GET", connections+"/receipts", nil, 200); len(page.Items) != 1 {
		t.Fatal(page)
	}
	first, second := s.orderedOnRow(t, "SELECT id FROM connectors.bindings WHERE id=$1 FOR UPDATE", b.ID,
		func() <-chan int {
			return sendCommand(t, owner, "POST", bindings+"/"+b.ID.String()+"/disable", connectionChange(b.Revision), nil)
		},
		func() <-chan int { return sendCommand(t, client, "POST", lookup, find, nil) })
	if first != 200 || second != 403 {
		t.Fatal(first, second)
	}
}
