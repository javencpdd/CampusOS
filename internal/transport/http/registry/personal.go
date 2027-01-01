package registry

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
)

const Personal Audience = "personal"

type PersonalDirectory interface {
	ResolvePersonal(context.Context, string, string, string, string) (identity.Actor, error)
}

func (r *Registry) UsePersonal(p PersonalDirectory) {
	if len(r.operations) != 0 || r.personal != nil || p == nil {
		r.err = errors.New("personal directory must be configured once before routing")
		return
	}
	r.personal = p
}

func personalRoute(op Operation) bool {
	if !strings.HasPrefix(op.Path, "/api/personal/v1/") {
		return false
	}
	switch op.Permission {
	case identity.PersonalInspect:
		return op.Method == "GET" && op.Path == "/api/personal/v1/device"
	case identity.PersonalExchange:
		return op.Method == "POST" && op.Path == "/api/personal/v1/tokens"
	case identity.PersonalRevoke:
		return op.Method == "DELETE" && op.Path == "/api/personal/v1/grants/{grantId}"
	case identity.PersonalForget:
		return op.Method == "DELETE" && op.Path == "/api/personal/v1/device"
	case identity.PersonalSession:
		return op.Method == "GET" && op.Path == "/api/personal/v1/session"
	case identity.PersonalDiscover:
		return op.Method == "GET" && (op.Path == "/api/personal/v1/boards" || op.Path == "/api/personal/v1/tags")
	}
	return identity.IsPersonalScope(op.Permission)
}

func personalPrincipal(r *http.Request, directory PersonalDirectory, op Operation) (identity.Actor, error) {
	values := r.Header.Values("Authorization")
	if len(values) != 1 || len(r.Header.Values("Cookie")) != 0 || len(r.Header.Values("Origin")) != 0 || directory == nil {
		return identity.Actor{}, identity.ErrUnauthenticated
	}
	scheme, token, ok := strings.Cut(values[0], " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" || len(token) > 128 || strings.ContainsAny(token, " ,\t") {
		return identity.Actor{}, identity.ErrUnauthenticated
	}
	// Never pass the bearer to a business handler or an outbound adapter.
	r.Header.Del("Authorization")
	a, err := directory.ResolvePersonal(r.Context(), token, op.Permission, op.ID, op.Method)
	if err != nil {
		return identity.Actor{}, err
	}
	if !a.Is(identity.User) || a.Personal == nil || a.SessionID != uuid.Nil || a.Personal.Action != op.Permission ||
		a.Personal.DeviceID == uuid.Nil || identity.IsDeviceAction(op.Permission) != (a.Personal.TokenID == uuid.Nil) {
		return identity.Actor{}, identity.ErrUnauthenticated
	}
	return a, nil
}

// PersonalOperation sets the common version, audience and error contract.
// Each domain still declares the exact permission and resource semantics.
func PersonalOperation(owner, name, summary, method, path, scope string, status int, limit int64, retry string) Operation {
	return Operation{ID: owner + "." + name, Owner: owner, Summary: summary, Audience: Personal, Method: method, Path: "/api/personal/v1" + path,
		Permission: scope, Retry: retry, Status: status, MaxBytes: limit, Errors: []int{404, 409, 429}}
}
