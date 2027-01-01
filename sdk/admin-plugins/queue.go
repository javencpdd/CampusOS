package adminplugins

// Row is the full input available to a declarative queue rule. Slots are
// local to one invocation. No persistent identifier crosses this boundary.
type Row struct {
	Slot int
	Filter
}

type Match struct {
	Slot int
	Hint string
}

// FirstRule gives the zero-based rule index for one synthetic or live row.
// An unmatched row has no hint. Both the host and the offline preview call it.
func FirstRule(rules []Rule, row Filter) (int, bool) {
	for i, rule := range rules {
		f := rule.When
		if (f.State == "" || f.State == row.State) &&
			(f.CountBand == "" || f.CountBand == row.CountBand) &&
			(f.AgeBand == "" || f.AgeBand == row.AgeBand) {
			return i, true
		}
	}
	return -1, false
}

// Examples returns every combination defined by the v1 contract. Counts are
// coverage of the finite vocabulary, never statistics about actual cases.
func Examples() []Filter {
	conditions := make([]Filter, 0, len(states)*len(counts)*len(ages))
	for _, state := range states {
		for _, count := range counts {
			for _, age := range ages {
				conditions = append(conditions, Filter{State: state, CountBand: count, AgeBand: age})
			}
		}
	}
	return conditions
}
