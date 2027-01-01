package domain

import (
	"slices"
	"time"

	"github.com/google/uuid"

	"github.com/campusos/CampusOS/internal/connectors/api"
	knowledge "github.com/campusos/CampusOS/internal/domains/knowledge/api"
)

func Endpoint(in api.SubscriptionScope, list []api.Endpoint) (api.Endpoint, bool) {
	for _, v := range list {
		if v.ID == in.EndpointID && v.Digest == in.EndpointDigest {
			return v, true
		}
	}
	return api.Endpoint{}, false
}

func Active(in api.Subscription, d api.Webhooks) bool {
	target, ok := Endpoint(in.SubscriptionScope, d.Endpoints)
	return ok && in.Enabled && target.Idempotent == in.Idempotent && slices.ContainsFunc(d.Collections, func(c knowledge.Collection) bool { return c.Reference == in.Collection })
}

// Job contains only persisted facts, never an externally supplied URL.
type Job struct {
	ID           uuid.UUID
	Subscription api.Reference
	Scope        api.SubscriptionScope
	Idempotent   bool
	Publication  api.Publication
	State        string
	Generation   int
}

type Outcome struct {
	State  string
	Reason string
	Result string
	Delay  time.Duration
	Status int
}

func Finish(job Job, status int, reason string) Outcome {
	if status >= 200 && status < 300 {
		return Outcome{State: "sent", Status: status, Result: "sent"}
	}
	if status != 0 {
		reason = "status"
	}
	if reason == "" {
		reason = "unconfirmed"
	}
	out := Outcome{State: "unknown", Reason: reason, Result: reason, Status: status}
	if delay := RetryDelay(job.Idempotent, job.Generation, status); delay != 0 && reason != "interrupted" {
		out.State = "retry"
		out.Delay = delay
	}
	return out
}
