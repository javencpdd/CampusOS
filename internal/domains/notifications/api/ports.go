package api

import (
	"context"

	community "github.com/campusos/CampusOS/internal/domains/community/api"
	aid "github.com/campusos/CampusOS/internal/domains/mutualaid/api"
)

type AidUpdates interface {
	UpdateTargets(context.Context, []community.NoticeKey) (map[community.NoticeKey]aid.Target, error)
}
