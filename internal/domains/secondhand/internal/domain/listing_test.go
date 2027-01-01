package domain

import (
	"slices"
	"testing"

	"github.com/campusos/CampusOS/internal/domains/secondhand/api"
)

func TestActionsAndTerminalStates(t *testing.T) {
	for _, state := range []string{Available, Reserved, Sold, Closed} {
		for _, mine := range []bool{false, true} {
			permitted := Actions(state, mine)
			for _, action := range []string{"reserve", "release", "sell", "delist", "pay"} {
				next, err := Next(state, mine, action)
				if (err == nil) != slices.Contains(permitted, action) {
					t.Fatal(state, mine, action, err)
				}
				if err == nil && (Feed(next, 2).Label == "" || !mine || Feed(state, 1).Archived) {
					t.Fatal(state, next, mine)
				}
			}
		}
	}
}

func TestPriceInFen(t *testing.T) {
	for _, tc := range []struct {
		price int64
		want  string
	}{{0, "¥0.00"}, {1, "¥0.01"}, {101, "¥1.01"}, {MaxPrice, "¥1000000.00"}} {
		in := api.Publish{PriceFen: tc.price, Condition: "new", Method: "campus_dropoff", Body: " 谢谢 "}
		_, text, err := Prepare(in)
		if err != nil || text != tc.want+" · 全新 · 校内送达\n谢谢" {
			t.Fatal(text, err)
		}
	}
}
