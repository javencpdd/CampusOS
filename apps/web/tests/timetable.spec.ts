import { describe, expect, it } from "vitest";
import { initialTerm, payload, scheduleLabel, type Entry, type Table } from "../src/features/academics/model/timetable";

const term = { name: "春季", startsOn: "2027-03-01", weeks: 16, adjustments: [], closed: false, revision: 8, id: "spring" };
const other = { ...term, id: "fall", name: "秋季", startsOn: "2027-09-06" };
const table: Table = { term, days: [], today: "2027-03-01", revision: 2, week: 1, entries: [] };
const entry: Entry = { title: "数据结构", id: "item", begins: "08:00", ends: "09:30", firstWeek: 2,
  lastWeek: 16, step: 2, weekday: 4, date: "2027-04-05", teacher: "张老师" };
describe("managed terms and personal edits", () => {
  it("chooses a current open term or the nearest future term", () => {
    const terms = [other, term];
    expect(initialTerm({ terms, today: "2026-12-30" })?.id).toBe("spring");
    expect(initialTerm({ terms, today: "2027-06-20" })?.id).toBe("spring");
    expect(initialTerm({ terms, today: "2027-06-21" })?.id).toBe("fall");
    expect(initialTerm({ terms: [], today: "2027-03-01" })).toBeUndefined();
  });
  it("keeps both revisions and separates calendar dates from recurring weeks", () => {
    const course = payload(table, entry, false);
    expect(course).toMatchObject({ expectedRevision: 2, termRevision: 8, step: 2, firstWeek: 2 });
    expect(course).not.toHaveProperty("date");
    const event = payload(table, entry, true);
    expect(event).not.toHaveProperty("weekday");
    expect(event).not.toHaveProperty("teacher");
    expect(event.date).toBe("2027-04-05");
    expect(scheduleLabel({ ...entry, date: undefined })).toContain("隔周");
  });
});
