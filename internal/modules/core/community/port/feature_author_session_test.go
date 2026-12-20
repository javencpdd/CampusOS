package port

import (
	"context"
	"errors"
	"reflect"
	"testing"

	identityport "github.com/campusos/CampusOS/internal/modules/core/identity/port"
)

func featureAuthorPrincipal() identityport.PrincipalContext {
	return identityport.PrincipalContext{Contract: identityport.PrincipalContract,
		Actor: identityport.PrincipalRef{Kind: "user", ID: "1001"}, Audience: "user",
		AuthenticationStrength: "password", CredentialID: "current-session"}
}

func TestFeatureAuthorSessionRechecksLiveFactsInTheCommandContext(t *testing.T) {
	type commandKey struct{}
	ctx := context.WithValue(context.Background(), commandKey{}, "initial")
	var calls []string
	resolve := func(ctx context.Context) (identityport.PrincipalContext, error) {
		calls = append(calls, "resolve:"+ctx.Value(commandKey{}).(string))
		return featureAuthorPrincipal(), nil
	}
	initial, bound, err := BindFeatureAuthorSession(ctx, resolve, func() error {
		calls = append(calls, "enabled")
		return nil
	}, func(ctx context.Context) error {
		calls = append(calls, "detail:"+ctx.Value(commandKey{}).(string))
		return nil
	})
	if err != nil || !reflect.DeepEqual(initial, featureAuthorPrincipal()) {
		t.Fatal(initial, err)
	}
	for _, phase := range []string{"transaction", "before-commit"} {
		if _, err := bound(context.WithValue(ctx, commandKey{}, phase)); err != nil {
			t.Fatal(err)
		}
	}
	want := []string{"resolve:initial", "enabled", "resolve:transaction", "detail:transaction", "enabled", "resolve:before-commit", "detail:before-commit"}
	if !reflect.DeepEqual(calls, want) {
		t.Fatalf("command reused a principal or escaped its context: %v", calls)
	}
}

func TestFeatureAuthorSessionRejectsMissingGuardsAndOtherIdentityDomains(t *testing.T) {
	for _, mode := range []string{"nil-proof", "nil-enabled", "nil-detail", "invalid", "same-ID-admin"} {
		t.Run(mode, func(t *testing.T) {
			resolve := identityport.SessionPrincipalResolver(func(context.Context) (identityport.PrincipalContext, error) {
				p := featureAuthorPrincipal()
				if mode == "invalid" {
					p.Contract = "untrusted"
				}
				if mode == "same-ID-admin" {
					p.Actor.Kind, p.Audience, p.AuthenticationStrength = "admin", "admin", "mfa"
				}
				return p, nil
			})
			enabled := func() error { return nil }
			detail := func(context.Context) error { return nil }
			want := identityport.ErrUserSessionPrincipalUnavailable
			switch mode {
			case "nil-proof":
				resolve = nil
			case "nil-enabled":
				enabled, want = nil, ErrAuthorCommandUnavailable
			case "nil-detail":
				detail, want = nil, ErrAuthorCommandUnavailable
			case "same-ID-admin":
				want = ErrAuthorCommandDenied
			}
			initial, bound, err := BindFeatureAuthorSession(context.Background(), resolve, enabled, detail)
			if !errors.Is(err, want) || bound != nil || initial.Contract != "" {
				t.Fatalf("invalid proof produced a binding: %+v %v", initial, err)
			}
		})
	}
}

func TestFeatureAuthorSessionRejectsCredentialAndGuardDrift(t *testing.T) {
	for _, mode := range []string{"actor", "credential", "strength", "feature-disabled", "detail-drift", "revoked"} {
		t.Run(mode, func(t *testing.T) {
			changed := false
			cause := errors.New("owned current-fact failure")
			detailCalls := 0
			_, bound, err := BindFeatureAuthorSession(context.Background(), func(context.Context) (identityport.PrincipalContext, error) {
				p := featureAuthorPrincipal()
				if changed {
					switch mode {
					case "actor":
						p.Actor.ID = "1002"
					case "credential":
						p.CredentialID = "another-session"
					case "strength":
						p.AuthenticationStrength = "mfa"
					case "revoked":
						return p, cause
					}
				}
				return p, nil
			}, func() error {
				if changed && mode == "feature-disabled" {
					return cause
				}
				return nil
			}, func(context.Context) error {
				detailCalls++
				if changed && mode == "detail-drift" {
					return cause
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
			changed = true
			principal, err := bound(context.Background())
			if err == nil || principal.Contract != "" {
				t.Fatal("stale proof was returned", principal, err)
			}
			if mode != "revoked" && !errors.Is(err, identityport.ErrPolicyFactsChanged) {
				t.Fatal("drift lost its conflict classification", err)
			}
			if (mode == "detail-drift" || mode == "feature-disabled" || mode == "revoked") && !errors.Is(err, cause) {
				t.Fatal("owning guard failure was lost", err)
			}
			if mode != "detail-drift" && detailCalls != 0 {
				t.Fatal("stale proof reached detail checks")
			}
		})
	}
}
