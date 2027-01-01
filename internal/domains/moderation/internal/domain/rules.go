package domain

import (
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"

	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/moderation/api"
)

func Reason(text string) (string, error) {
	s := strings.TrimSpace(text)
	if s == "" || !utf8.ValidString(s) || utf8.RuneCountInString(s) > 500 || strings.ContainsRune(s, 0) {
		return "", api.ErrInvalid
	}
	return s, nil
}

func Report(in api.Report) (api.Report, error) {
	if in.CommandID == uuid.Nil || in.Target.ID == uuid.Nil || in.Target.Revision < 1 || (in.Target.Kind != "thread" && in.Target.Kind != "reply") {
		return api.Report{}, api.ErrInvalid
	}
	var err error
	in.Reason, err = Reason(in.Reason)
	return in, err
}

func Decision(in api.Decision) (api.Decision, error) {
	if in.CommandID == uuid.Nil || in.TargetRevision < 1 || in.ExpectedRevision < 1 {
		return api.Decision{}, api.ErrInvalid
	}
	switch in.Action {
	case "dismiss", "escalate", "withdraw", "restore", "uphold":
	default:
		return api.Decision{}, api.ErrInvalid
	}
	var err error
	in.Reason, err = Reason(in.Reason)
	return in, err
}

// A moderator may dismiss or pass a report to an administrator. Only
// the separate administrator principal may change visibility. An appeal
// requires another administrator to review the original withdrawal.
func Actions(r api.Record, actor identity.Actor) []string {
	switch r.State {
	case api.Pending:
		if actor.Is(identity.User) && !r.Conflict(actor) {
			return []string{"escalate", "dismiss"}
		}
		if actor.Is(identity.Admin) {
			return []string{"withdraw", "dismiss"}
		}
	case api.Escalated:
		if actor.Is(identity.Admin) {
			return []string{"withdraw", "dismiss"}
		}
	case api.Appealed:
		if actor.Is(identity.Admin) && actor.ID != r.WithdrawnBy {
			return []string{"restore", "uphold"}
		}
	}
	return []string{}
}

func Decide(r api.Record, actor identity.Actor, in api.Decision) (api.Transition, error) {
	if in.ExpectedRevision != r.Revision || in.TargetRevision != r.CurrentRevision() {
		return api.Transition{}, api.ErrConflict
	}
	if actor.Is(identity.User) && r.Conflict(actor) {
		return api.Transition{}, identity.ErrForbidden
	}
	if !actor.Is(identity.Admin) && in.Action != "escalate" && in.Action != "dismiss" {
		return api.Transition{}, identity.ErrForbidden
	}
	if r.State == api.Appealed && r.WithdrawnBy == actor.ID {
		return api.Transition{}, identity.ErrForbidden
	}
	for _, action := range Actions(r, actor) {
		if in.Action == action {
			states := map[string]api.State{"withdraw": api.Withdrawn, "dismiss": api.Dismissed, "escalate": api.Escalated, "restore": api.Restored, "uphold": api.Upheld}
			return api.Transition{State: states[action], ExpectedTargetRevision: in.TargetRevision, ChangeVisibility: action == "withdraw" || action == "restore"}, nil
		}
	}
	return api.Transition{}, api.ErrConflict
}
