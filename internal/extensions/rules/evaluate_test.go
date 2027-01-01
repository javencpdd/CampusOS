package rules

import (
	"context"
	sdk "github.com/campusos/CampusOS/sdk/admin-plugins"
	"testing"
)

func TestClosedOrderedRules(t *testing.T) {
	rules := []sdk.Rule{
		{When: sdk.Filter{State: "pending", CountBand: "five-plus", AgeBand: "over-24h"}, Hint: "backlog"},
		{When: sdk.Filter{CountBand: "five-plus"}, Hint: "multiple-reports"},
	}
	rows := []sdk.Row{{Slot: 0, Filter: sdk.Filter{State: "pending", CountBand: "five-plus", AgeBand: "over-24h"}}, {Slot: 1, Filter: sdk.Filter{CountBand: "one"}}, {Slot: 2, Filter: sdk.Filter{CountBand: "five-plus"}}}
	data, err := Evaluate(t.Context(), rules, rows)
	if err != nil || len(data) != 2 || data[0].Hint != "backlog" || data[1].Slot != 2 || data[1].Hint != "multiple-reports" {
		t.Fatal(data, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := Evaluate(ctx, rules, rows); err == nil {
		t.Fatal("ignored cancellation")
	}
	if _, err := Evaluate(t.Context(), rules, make([]sdk.Row, 21)); err == nil {
		t.Fatal("ignored page bound")
	}
}
