import type { AcademicsManageTermsResult, AcademicsCreateTermInput } from "@campusos/api-client/admin";
import { ApiError } from "@campusos/http-client";
import { dateAfter } from "@campusos/ui";
import { errorMessage } from "../../../shared/api";

export type Term = AcademicsManageTermsResult["terms"][number];
export type CalendarForm = Omit<AcademicsCreateTermInput, "commandId">;

export function form(term?: Term): CalendarForm {
  return {
    expectedRevision: term?.revision ?? 0,
    name: term?.name ?? "", startsOn: term?.startsOn ?? "", weeks: term?.weeks ?? 18,
    closed: term?.closed ?? false,
    adjustments: term?.adjustments.map(a => ({ ...a })) ?? [],
  };
}
export function problem(error: unknown) {
  if (error instanceof ApiError && error.message === "term_would_exclude_entries") return "新日期范围将排除已有课程或个人安排，请保留原有日期范围。";
  return errorMessage(error);
}
export function validation(value: CalendarForm) {
  if (!value.name.trim() || Array.from(value.name.trim()).length > 48) return "学期名称需填写 1 到 48 个字符。";
  if (!dateAfter(value.startsOn, 0) || new Date(value.startsOn + "T00:00:00Z").getUTCDay() !== 1) return "起始日需要是周一。";
  if (!Number.isInteger(value.weeks) || value.weeks < 1 || value.weeks > 52) return "周数应在 1 到 52 之间。";
  const end = dateAfter(value.startsOn, value.weeks * 7 - 1);
  const within = (date: string) => dateAfter(date, 0) && date >= value.startsOn && date <= end;
  const dates = new Set<string>();
  for (const a of value.adjustments) {
    if (!within(a.date) || (a.follows && !within(a.follows))) return "调整日期和参照日期必须在学期内。";
    if (a.date === a.follows) return "参照日期不能和调整日期相同。";
    if (dates.has(a.date)) return "同一天只能设置一次调整。";
    if (!a.reason.trim() || Array.from(a.reason.trim()).length > 64) return "请填写 1 到 64 字的调整原因。";
    dates.add(a.date);
  }
  return "";
}
