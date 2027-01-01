// Civil dates are transported without a time zone. Arithmetic in UTC keeps
// displayed days unchanged across DST transitions and browser locations.
export function dateAfter(value: string, days: number): string {
  if (!/^\d{4}-\d{2}-\d{2}$/.test(value) || !Number.isInteger(days)) return "";
  const date = new Date(value + "T00:00:00Z");
  if (!Number.isFinite(date.getTime()) || date.toISOString().slice(0, 10) !== value) return "";
  date.setUTCDate(date.getUTCDate() + days);
  if (!Number.isFinite(date.getTime()) || date.getUTCFullYear() > 9999 || date.getUTCFullYear() < 1) return "";
  return date.toISOString().slice(0, 10);
}
