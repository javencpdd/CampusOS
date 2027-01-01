package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/identity/api"
)

type Machines interface {
	ResolveMachine(context.Context, string) (api.Machine, error)
}

// This principal is intentionally separate from both session kinds.
func AuthenticateMachine(r *http.Request, m Machines) (api.Machine, error) {
	headers := r.Header.Values("Authorization")
	if len(headers) != 1 || len(r.Header.Values("Cookie")) > 0 || m == nil {
		return api.Machine{}, api.ErrUnauthenticated
	}
	scheme, token, ok := strings.Cut(headers[0], " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") || token == "" {
		return api.Machine{}, api.ErrUnauthenticated
	}
	who, err := m.ResolveMachine(r.Context(), token)
	if err != nil {
		return api.Machine{}, err
	}
	if who.ID == uuid.Nil || who.Digest == "" {
		return api.Machine{}, api.ErrUnauthenticated
	}
	return who, nil
}
