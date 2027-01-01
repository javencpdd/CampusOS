import type { Package } from "./directory";

type Rules = Package["rules"];
type Rule = Rules[number];
export type Conditions = Required<Rule["when"]>;

export const states = ["pending", "appealed", "escalated", "dismissed", "withdrawn", "restored", "upheld"];
export const counts = ["one", "two-four", "five-plus"];
export const ages = ["under-1h", "one-24h", "over-24h"];

// No queue data, page references or account fields enter the rehearsal.
const combinations: Conditions[] = states.flatMap(state => counts.flatMap(countBand =>
  ages.map(ageBand => ({ state, countBand, ageBand }))));

export function selectRule(rules: Rules, input: Conditions) {
  const index = rules.findIndex(({ when }) =>
    (!when.state || when.state === input.state) &&
    (!when.countBand || when.countBand === input.countBand) &&
    (!when.ageBand || when.ageBand === input.ageBand));
  return index < 0 ? undefined : { rule: index + 1, hint: rules[index].hint };
}

export function coverage(rules: Rules, previous?: Rules) {
  const firstHits = rules.map(() => 0);
  const changed: Conditions[] = [];
  let withHint = 0;
  for (const input of combinations) {
    const match = selectRule(rules, input);
    if (match) {
      firstHits[match.rule - 1]++;
      withHint++;
    }
    if (previous && match?.hint !== selectRule(previous, input)?.hint) changed.push(input);
  }
  return {
    cases: combinations.length, firstHits, withHint, changed,
    shadowed: firstHits.flatMap((hits, i) => hits ? [] : [i + 1]),
  };
}
