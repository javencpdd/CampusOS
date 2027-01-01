package domain

import (
	"fmt"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"

	forum "github.com/campusos/CampusOS/internal/domains/community/api"
	identity "github.com/campusos/CampusOS/internal/domains/identity/api"
	"github.com/campusos/CampusOS/internal/domains/secondhand/api"
)

const (
	Available = "available"
	Reserved  = "reserved"
	Sold      = "sold"
	Closed    = "closed"
	MaxPrice  = 100_000_000
)

var conditions = map[string]string{"new": "全新", "like_new": "几乎全新", "good": "成色良好", "fair": "有使用痕迹"}
var methods = map[string]string{"in_person": "当面交接", "campus_dropoff": "校内送达"}
var labels = map[string]string{Available: "在售", Reserved: "已预留", Sold: "已成交", Closed: "已下架"}
var targets = map[string]string{"reserve": Reserved, "release": Available, "sell": Sold, "delist": Closed}

func Prepare(in api.Publish) (api.Publish, string, error) {
	in.Title = strings.TrimSpace(in.Title)
	in.Body = strings.TrimSpace(in.Body)
	in.Location = strings.TrimSpace(in.Location)
	if in.Body == "" || in.PriceFen < 0 || in.PriceFen > MaxPrice || conditions[in.Condition] == "" || methods[in.Method] == "" ||
		utf8.RuneCountInString(in.Location) > 80 || strings.IndexFunc(in.Location, unicode.IsControl) >= 0 {
		return api.Publish{}, "", forum.ErrInvalid
	}
	label := fmt.Sprintf("¥%d.%02d · %s · %s", in.PriceFen/100, in.PriceFen%100, conditions[in.Condition], methods[in.Method])
	if in.Location != "" {
		label += " · " + in.Location
	}
	return in, label + "\n" + in.Body, nil
}

func Actions(state string, mine bool) []string {
	if mine {
		switch state {
		case Available:
			return []string{"reserve", "sell", "delist"}
		case Reserved:
			return []string{"release", "sell", "delist"}
		}
	}
	return []string{}
}

func Feed(state string, revision int64) forum.FeedUpdate {
	return forum.FeedUpdate{Revision: revision, Label: labels[state], Archived: state == Sold || state == Closed}
}

func Next(state string, mine bool, action string) (string, error) {
	if !mine {
		return "", identity.ErrForbidden
	}
	if targets[action] == "" {
		return "", forum.ErrInvalid
	}
	if !slices.Contains(Actions(state, mine), action) {
		return "", forum.ErrConflict
	}
	return targets[action], nil
}
