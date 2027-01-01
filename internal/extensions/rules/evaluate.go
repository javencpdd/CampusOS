// Package rules evaluates only the closed management DSL. Its production
// imports are checked independently from the rest of the extension host.
package rules

import (
	"context"

	sdk "github.com/campusos/CampusOS/sdk/admin-plugins"
)

func Evaluate(ctx context.Context, rules []sdk.Rule, rows []sdk.Row) ([]sdk.Match, error) {
	if len(rows) > 20 || len(rules) > sdk.MaxRules || len(rules) == 0 {
		return nil, sdk.ErrManifest
	}
	out := make([]sdk.Match, 0, len(rows))
	for _, row := range rows {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		if index, ok := sdk.FirstRule(rules, row.Filter); ok {
			out = append(out, sdk.Match{Slot: row.Slot, Hint: rules[index].Hint})
		}
	}
	return out, nil
}
