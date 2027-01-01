import { dateAfter } from "@campusos/ui";
import { ApiError } from "@campusos/http-client";
import type { AcademicsTermsResult, AcademicsTimetableResult, AcademicsAddEntryInput } from "@campusos/api-client/web";

export type Table = AcademicsTimetableResult;
export type Entry = Table["entries"][number];
export const weekdays = ["周一", "周二", "周三", "周四", "周五", "周六", "周日"];

export function initialTerm({ today, terms }: AcademicsTermsResult) {
  const open = terms.filter(term => !term.closed);
  const current = open.find(term => term.startsOn <= today && today < dateAfter(term.startsOn, term.weeks * 7));
  const upcoming = open.filter(term => term.startsOn > today).at(-1);
  return current ?? upcoming ?? open[0] ?? terms[0];
}

export function scheduleLabel(e: Entry) {
  return e.date ?? (weekdays[(e.weekday ?? 1) - 1] + " · 第 " + e.firstWeek + "–" + e.lastWeek + " 周" + (e.step === 2 ? " · 隔周" : ""));
}

export function describe(err: unknown) {
  if (err instanceof ApiError) {
    if (err.message === "term_closed") return "学期已关闭，当前课表只读，请刷新。";
    if (err.message === "schedule_overlap") return "与课程或个人安排冲突，请检查整个学期的上课日期和时间。";
    if (err.status === 400) return "请检查学期、时间范围和名称长度。";
    if (err.status === 409 || err.status === 404) return "校历或个人课表已变更，请刷新后重试。";
  }
  return "请求结果未确认，请重试或刷新核对。";
}
export function versions(t: Table) {
  return { termRevision: t.term.revision, expectedRevision: t.revision };
}

export function payload(t: Table, item: Entry, personal: boolean): Omit<AcademicsAddEntryInput, "commandId"> {
  const common = { ...versions(t), title: item.title.trim(), location: item.location?.trim(),
    begins: item.begins, ends: item.ends };
  return personal ? { ...common, date: item.date } : { ...common, teacher: item.teacher?.trim(),
    weekday: item.weekday, firstWeek: item.firstWeek, lastWeek: item.lastWeek, step: item.step };
}
