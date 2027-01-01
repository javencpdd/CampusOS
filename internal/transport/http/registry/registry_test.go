package registry

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/campusos/CampusOS/internal/platform/descriptor"
)

type input struct {
	Name string `json:"name"`
}

func echo(_ *Call, body input) (input, error) { return body, nil }
func example() Operation {
	return Operation{ID: "demo.submit", Owner: "demo", Method: "POST", Path: "/api/demo", Audience: Guest,
		Permission: "demo.write", Summary: "Submit", Retry: "never", Status: 200, MaxBytes: 64}
}

func fixture() *Registry { return New(descriptor.Catalog{"demo": {ID: "demo", Name: "Example"}}, nil) }

func TestRejectIncompleteOrConflictingDeclarations(t *testing.T) {
	for _, change := range []func(*Operation){
		func(o *Operation) { o.Audience = "" },
		func(o *Operation) { o.Audience = User },
		func(o *Operation) { o.Path = "/api/machines/demo" },
		func(o *Operation) { o.Path = "/api/machines/demo"; o.Audience = Machine },
		func(o *Operation) { o.Permission = "" },
		func(o *Operation) { o.MaxBytes = 0 },
		func(o *Operation) { o.Method = "GET" },
		func(o *Operation) { o.Owner = "unknown" },
		func(o *Operation) { o.Status = 204 },
		func(o *Operation) { o.Retry = "" },
		func(o *Operation) { o.Retry = "key" },
		func(o *Operation) { o.Input = &Schema{Type: "string"} },
		func(o *Operation) { o.Query = &Schema{Type: "object"} },
		func(o *Operation) { o.Output = &Schema{Type: "integer"} },
	} {
		op := example()
		change(&op)
		r := fixture()
		Handle(r, op, echo)
		if _, err := r.Finish(); err == nil {
			t.Errorf("accepted %+v", op)
		}
	}
	for _, test := range []struct{ id, path string }{
		{"demo.other", "/api/demo/{id}"},
		{"demo.other", "/api/demo/{different}"},
		{"demo.submit", "/api/not-the-same"},
	} {
		r := fixture()
		a, b := example(), example()
		a.Path = "/api/demo/{id}"
		b.ID, b.Path = test.id, test.path
		Handle(r, a, echo)
		Handle(r, b, echo)
		if _, err := r.Finish(); err == nil {
			t.Errorf("accepted %s %s", test.id, test.path)
		}
	}
	r := fixture()
	Handle[input, input](r, example(), nil)
	if _, err := r.Finish(); err == nil {
		t.Fatal("accepted missing handler")
	}
	r = fixture()
	Handle(r, example(), func(_ *Call, _ map[string]any) (input, error) { return input{}, nil })
	if _, err := r.Finish(); err == nil {
		t.Fatal("accepted generic request body")
	}
	r = fixture()
	type unsafe struct {
		Value any `json:"value"`
	}
	Handle(r, example(), func(_ *Call, _ input) (unsafe, error) { return unsafe{}, nil })
	if _, err := r.Finish(); err == nil {
		t.Fatal("accepted untyped response")
	}
}

func TestRequestBodyContractIsEnforced(t *testing.T) {
	r := fixture()
	Handle(r, example(), echo)
	router, err := r.Finish()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		body   string
		status int
	}{
		{`{"name":"ok"}`, 200},
		{`{"name":"ok","extra":true}`, 400},
		{`{"Name":"ok"}`, 400},
		{`{"name":"ok","name":"later"}`, 400},
		{`{"name":null}`, 400},
		{`{"name":{}}`, 400},
		{`{}`, 400},
		{`{"name":"ok"} {}`, 400},
		{strings.Repeat("x", 65), 413},
	} {
		req := httptest.NewRequest(http.MethodPost, "/api/demo", strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json; charset=utf-8")
		req.ContentLength = -1
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		if w.Code != tc.status {
			t.Errorf("body %q: status %d", tc.body, w.Code)
		}
	}
}
