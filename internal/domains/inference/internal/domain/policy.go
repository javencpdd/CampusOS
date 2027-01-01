package domain

import (
	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/domains/inference/api"
)

type Usage struct {
	Day                                 string
	Total, Personal, Active, Unresolved int
}

func Valid(change api.Change) bool {
	return change.CommandID != uuid.Nil && change.ExpectedRevision > 0 && change.ExpectedRevision < 1<<53
}

func Approved(settings api.Settings, targets []api.Target) (api.Target, bool) {
	if !settings.Enabled {
		return api.Target{}, false
	}
	for _, t := range targets {
		if t.Ready && t.ProviderID == settings.ProviderID && t.MaxTokens >= settings.OutputTokens && t.ID == settings.TargetID && t.Digest == settings.TargetDigest {
			return t, true
		}
	}
	return api.Target{}, false
}

func Check(in api.Configure, targets []api.Target) error {
	if !Valid(in.Change) || in.DailyLimit < 1 || in.DailyLimit > 10000 || in.PerAdmin < 1 || in.PerAdmin > in.DailyLimit ||
		in.ConcurrentLimit < 1 || in.ConcurrentLimit > 16 || in.TimeoutSeconds < 1 || in.TimeoutSeconds > 20 || in.OutputTokens < 32 || in.OutputTokens > 2048 {
		return api.ErrInvalid
	}
	if !in.Enabled {
		if in.ProviderID != "" || in.TargetID != "" || in.TargetDigest != "" {
			return api.ErrInvalid
		}
		return nil
	}
	if _, ok := Approved(in.Settings, targets); !ok {
		return api.ErrConflict
	}
	return nil
}

func Remaining(p api.Policy, u Usage) int {
	return max(0, min(p.DailyLimit-u.Total, p.PerAdmin-u.Personal))
}
