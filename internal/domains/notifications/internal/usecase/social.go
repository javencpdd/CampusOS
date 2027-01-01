package usecase

import (
	"context"

	community "github.com/campusos/CampusOS/internal/domains/community/api"
)

// Both the delivery worker and the inbox use this path. An aid event has
// two independent revisions. Never substitute one for the other, even if
// they happen to have the same numeric value.
func (i Inbox) socialFacts(ctx context.Context, keys []community.NoticeKey) (map[community.NoticeKey]community.Notice, map[community.NoticeKey]string, error) {
	var updates, check []community.NoticeKey
	for _, k := range keys {
		if k.Kind == "aid" {
			updates = append(updates, k)
		} else {
			check = append(check, k)
		}
	}
	if len(updates) == 0 {
		facts, err := i.Forum.NoticeFacts(ctx, check)
		return facts, nil, err
	}
	targets, err := i.Aid.UpdateTargets(ctx, updates)
	if err != nil {
		return nil, nil, err
	}
	// A restored post has a newer content revision. Old progress events may
	// no longer carry its title to a former participant.
	for k, target := range targets {
		k.Revision = target.ThreadRevision
		check = append(check, k)
	}
	current, err := i.Forum.NoticeFacts(ctx, check)
	if err != nil {
		return nil, nil, err
	}
	facts := make(map[community.NoticeKey]community.Notice, len(keys))
	states := make(map[community.NoticeKey]string, len(targets))
	for _, k := range keys {
		lookup := k
		if k.Kind == "aid" {
			target, ok := targets[k]
			if !ok {
				continue
			}
			lookup.Revision = target.ThreadRevision
		}
		value, ok := current[lookup]
		if !ok {
			continue
		}
		if k.Kind == "aid" {
			target := targets[k]
			value.RecipientID = target.RecipientID
			states[k] = target.State
		}
		facts[k] = value
	}
	return facts, states, nil
}
