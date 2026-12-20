package port

import (
	"context"
	"errors"
	"reflect"

	identityport "github.com/campusos/CampusOS/internal/modules/core/identity/port"
)

// BindFeatureAuthorSession pins the current User identity for a structured
// creation. It grants no posting authority: Core must still run its checked
// creator, and the Feature owns its enabled/detail checks and typed participant.
// Both callbacks are mandatory and run around every subsequent resolution.
// Detail checks and resolution use the caller's required-audit transaction context.
func BindFeatureAuthorSession(ctx context.Context, resolve identityport.SessionPrincipalResolver, enabled func() error, detailUnchanged func(context.Context) error) (identityport.PrincipalContext, identityport.SessionPrincipalResolver, error) {
	var empty identityport.PrincipalContext
	if resolve == nil {
		return empty, nil, identityport.ErrUserSessionPrincipalUnavailable
	}
	if enabled == nil || detailUnchanged == nil {
		return empty, nil, ErrAuthorCommandUnavailable
	}
	initial, err := resolve(ctx)
	if err != nil {
		return empty, nil, err
	}
	if initial.Validate() != nil {
		return empty, nil, identityport.ErrUserSessionPrincipalUnavailable
	}
	if initial.Actor.Kind != "user" || initial.Audience != "user" {
		return empty, nil, ErrAuthorCommandDenied
	}
	bound := func(ctx context.Context) (identityport.PrincipalContext, error) {
		if err := enabled(); err != nil {
			return empty, errors.Join(identityport.ErrPolicyFactsChanged, err)
		}
		current, err := resolve(ctx)
		if err != nil {
			return empty, err
		}
		if !reflect.DeepEqual(current, initial) {
			return empty, identityport.ErrPolicyFactsChanged
		}
		if err := detailUnchanged(ctx); err != nil {
			return empty, errors.Join(identityport.ErrPolicyFactsChanged, err)
		}
		return current, nil
	}
	return initial, bound, nil
}
