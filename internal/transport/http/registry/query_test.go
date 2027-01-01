package registry

import (
	"net/http/httptest"
	"strings"
	"testing"
)

func TestTypedQueryEnforcesDeclaredInputs(t *testing.T) {
	type Query struct {
		Board  string `json:"board"`
		Cursor string `json:"cursor,omitempty"`
	}
	r := fixture()
	op := example()
	op.Method, op.MaxBytes, op.Retry = "GET", 0, "safe"
	Handle(r, op, func(c *Call, q Query) (input, error) { return input{Name: q.Board + q.Cursor}, nil })
	router, err := r.Finish()
	if err != nil {
		t.Fatal(err)
	}
	declared := router.Operations[0]
	if declared.Query == nil || declared.Input != nil {
		t.Fatal("GET body leaked")
	}
	for _, raw := range []string{"", "board=1&board=2", "board=1&other=2", "board=%ff", "board=%z", "board=" + strings.Repeat("x", MaxQueryBytes)} {
		recorder := httptest.NewRecorder()
		router.ServeHTTP(recorder, httptest.NewRequest("GET", "/api/demo?"+raw, nil))
		if recorder.Code != 400 {
			t.Errorf("accepted invalid query, status=%d", recorder.Code)
		}
	}
	w := httptest.NewRecorder()
	router.ServeHTTP(w, httptest.NewRequest("GET", "/api/demo?board=a%2Bb&cursor=%2F", nil))
	if w.Code != 200 || w.Body.String() != `{"name":"a+b/"}` {
		t.Errorf("unexpected query response: %d %s", w.Code, w.Body.String())
	}
}
