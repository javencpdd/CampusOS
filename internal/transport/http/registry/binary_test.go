package registry

import (
	"context"
	"io"
	"mime"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

type authorized struct{}

func (authorized) Resolve(_ context.Context, k identity.Kind, token string) (identity.Session, error) {
	if token != "current" {
		return identity.Session{}, identity.ErrUnauthenticated
	}
	a := identity.Actor{ID: uuid.New(), Kind: k, SessionID: uuid.New(), Revision: 1}
	return identity.Session{Account: identity.Account{Actor: a}}, nil
}

type stream struct {
	io.Reader
	closed bool
}

func (s *stream) Close() error { s.closed = true; return nil }

func TestBinaryRequestAndAttachment(t *testing.T) {
	r := fixture()
	r.sessions = authorized{}
	op := example()
	op.Audience = User
	op.Method = "PUT"
	op.MaxBytes = 8
	Handle(r, op, func(_ *Call, in Upload) (input, error) {
		data, err := io.ReadAll(in.Reader)
		if err != nil || int64(len(data)) != in.Size {
			return input{}, BadInput
		}
		return input{Name: string(data)}, nil
	})
	op.Method = "GET"
	op.ID = "demo.read"
	op.MaxBytes = 0
	var source *stream
	name := "学期.pdf"
	Handle(r, op, func(_ *Call, _ Empty) (Attachment, error) {
		source = &stream{Reader: strings.NewReader("file")}
		return Attachment{File: source, Name: name, Size: 4}, nil
	})
	router, err := r.Finish()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		typ, body string
		length    int64
		want      int
	}{
		{octets, "hello", 5, 200}, {octets, "123456789", 9, 413}, {"application/json", "abc", 3, 415},
		{octets, "", -1, 400}, {octets, "", 0, 400}, {octets, "a", 2, 400},
	} {
		req := httptest.NewRequest("PUT", op.Path, strings.NewReader(tc.body))
		req.Header.Set("Content-Type", tc.typ)
		req.Header.Set("Cookie", "campusos_user=current")
		req.ContentLength = tc.length
		out := httptest.NewRecorder()
		router.ServeHTTP(out, req)
		if out.Code != tc.want {
			t.Errorf("response=%d, case=%+v", out.Code, tc)
		}
	}
	download := func(token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest("GET", op.Path, nil)
		req.Header.Set("Cookie", "campusos_user="+token)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		return w
	}
	if download("missing").Code != 401 || source != nil {
		t.Fatal("unauthorized file access")
	}
	w := download("current")
	disp, params, err := mime.ParseMediaType(w.Header().Get("Content-Disposition"))
	if err != nil || disp != "attachment" || params["filename"] != name || w.Code != 200 || w.Body.String() != "file" || !source.closed ||
		w.Header().Get("Cache-Control") != "no-store" || w.Header().Get("Content-Type") != octets || w.Header().Get("Content-Length") != "4" {
		t.Fatal(w.Code, w.Header())
	}
	for _, bad := range []string{"", "../file", "line\nbreak", "a\\b"} {
		name = bad
		if download("current").Code != 500 || !source.closed {
			t.Fatal("invalid filename accepted")
		}
	}
}

func TestBinaryTypesCannotBypassDeclarations(t *testing.T) {
	for _, method := range []string{"GET", "POST", "PUT"} {
		op := example()
		op.Method = method
		r := fixture()
		Handle(r, op, func(_ *Call, _ Upload) (input, error) { return input{}, nil })
		if _, err := r.Finish(); err == nil {
			t.Fatal("unexpected guest upload")
		}
	}
	op := example()
	op.Method = "GET"
	op.MaxBytes = 0
	r := fixture()
	Handle(r, op, func(_ *Call, _ Empty) (Attachment, error) { return Attachment{}, nil })
	if _, err := r.Finish(); err == nil {
		t.Fatal("unexpected guest download")
	}
}
