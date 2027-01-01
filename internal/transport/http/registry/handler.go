package registry

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"time"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/platform/observability/trace"
	"github.com/campusos/CampusOS/internal/transport/http/middleware"
)

type Problem struct {
	Status    int    `json:"-"`
	Code      string `json:"code"`
	RequestID string `json:"requestId"`
}

func (p Problem) Error() string { return p.Code }

var (
	BadInput      = Problem{Status: 400, Code: "invalid_input"}
	LoginRequired = Problem{Status: 401, Code: "authentication_required"}
	Forbidden     = Problem{Status: 403, Code: "forbidden"}
	NotFound      = Problem{Status: 404, Code: "not_found"}
	Conflict      = Problem{Status: 409, Code: "conflict"}
	TooLarge      = Problem{Status: 413, Code: "body_too_large"}
	Unsupported   = Problem{Status: 415, Code: "json_required"}
	Busy          = Problem{Status: 429, Code: "busy"}
	Unavailable   = Problem{Status: 503, Code: "unavailable"}
	Internal      = Problem{Status: 500, Code: "internal_error"}
)

type Call struct {
	context.Context
	Request       *http.Request
	RequestID     string
	Session       identity.Session
	Machine       identity.Machine
	Personal      identity.Actor
	cookie        *http.Cookie
	secureCookies bool
}

// Session changes are applied only after the handler has returned success.
func (c *Call) SetSession(kind identity.Kind, s identity.Session) {
	c.cookie = middleware.SessionCookie(kind, s.Token, s.ExpiresAt, c.secureCookies || c.Request.TLS != nil)
}

func problem(err error) Problem {
	var p Problem
	switch {
	case errors.As(err, &p):
		return p
	case errors.Is(err, identity.ErrPersonalLimit):
		return Busy
	case errors.Is(err, identity.ErrPersonalMissing):
		return NotFound
	case errors.Is(err, identity.ErrUnauthenticated):
		return LoginRequired
	case errors.Is(err, identity.ErrForbidden):
		return Forbidden
	case errors.Is(err, identity.ErrConflict):
		return Conflict
	case errors.Is(err, identity.ErrInvalid):
		return BadInput
	default:
		return Unavailable
	}
}

var origin = http.NewCrossOriginProtection()

func bind[I, O any](op Operation, sessions middleware.Sessions, machines middleware.Machines, personal PersonalDirectory, h Handler[I, O], secure bool, meter *trace.Meter) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		ctx, span := trace.Start(r.Context())
		r = r.WithContext(ctx)
		call := &Call{Context: ctx, Request: r, RequestID: span.ID, secureCookies: secure}
		w.Header().Set("X-Request-ID", call.RequestID)
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		status := op.Status
		streaming := false
		fail := func(err error) {
			p := problem(err)
			if !slices.Contains(op.Errors, p.Status) {
				p = Internal
			}
			status = p.Status
			if status == 429 {
				w.Header().Set("Retry-After", "60")
			}
			p.RequestID = call.RequestID
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			w.WriteHeader(status)
			_ = json.NewEncoder(w).Encode(p)
		}
		defer func() {
			if recover() != nil {
				if streaming {
					status = 500
				} else {
					fail(Internal)
				}
			}
			queries, elapsed := span.SQL()
			duration := time.Since(start)
			meter.Record(status, duration, elapsed, queries)
			slog.InfoContext(ctx, "request", "sql_count", queries, "sql_us", elapsed.Microseconds(), "request_id", call.RequestID, "operation", op.ID, "status", status, "duration_us", duration.Microseconds())
		}()
		if origin.Check(r) != nil {
			fail(Forbidden)
			return
		}
		if op.Audience != Personal && op.Audience != Machine && len(r.Header.Values("Authorization")) != 0 {
			if op.Audience == Guest {
				fail(Forbidden)
			} else {
				fail(LoginRequired)
			}
			return
		}
		if op.Audience == Personal {
			a, err := personalPrincipal(r, personal, op)
			if err != nil {
				if errors.Is(err, identity.ErrUnauthenticated) {
					w.Header().Set("WWW-Authenticate", `Bearer realm="personal-v1"`)
				}
				fail(err)
				return
			}
			if r.Method != op.Method || op.Query == nil && r.URL.RawQuery != "" {
				fail(BadInput)
				return
			}
			call.Personal = a
		} else if op.Audience == Machine {
			current, err := middleware.AuthenticateMachine(r, machines)
			if err != nil {
				if errors.Is(err, identity.ErrUnauthenticated) {
					w.Header().Set("WWW-Authenticate", `Bearer realm="campusos"`)
				}
				fail(err)
				return
			}
			call.Machine = current
		} else if op.Audience != Guest {
			kind := identity.Kind(op.Audience)
			state, err := sessions.Resolve(r.Context(), kind, middleware.Token(r, kind))
			if err != nil {
				fail(err)
				return
			}
			if !state.Account.Is(kind) || state.Account.SessionID == uuid.Nil {
				fail(LoginRequired)
				return
			}
			call.Session = state
		}
		var input I
		if err := decode(r, op, &input); err != nil {
			fail(err)
			return
		}
		result, err := h(call, input)
		file, binary := any(result).(Attachment)
		if binary && file.File != nil {
			defer file.File.Close()
		}
		if err != nil {
			fail(err)
			return
		}
		if binary {
			if file.File == nil || file.headers(w.Header()) != nil {
				fail(Internal)
				return
			}
			streaming = true
			w.WriteHeader(status)
			if r.Method != http.MethodHead {
				if _, err := io.CopyN(w, file.File, file.Size); err != nil {
					// Headers have been sent. A short body is detectable using the
					// declared length. Never append a JSON error to file bytes.
					status = 500
				}
			}
			return
		}
		var data []byte
		if op.Output != nil {
			data, err = json.Marshal(result)
			if err != nil {
				fail(Internal)
				return
			}
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
		}
		if call.cookie != nil {
			http.SetCookie(w, call.cookie)
		}
		w.WriteHeader(status)
		if data != nil {
			_, _ = w.Write(data)
		}
	})
}
