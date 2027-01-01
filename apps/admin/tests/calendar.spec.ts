import { describe, it, expect } from "vitest";
import { form, validation } from "../src/features/academics/model/term";
import { dateAfter } from "@campusos/ui";

describe("academic calendar input", () => {
  it("keeps civil dates across daylight saving and leap days", () => {
    expect(dateAfter("2024-02-26", 3)).toBe("2024-02-29");
    expect(dateAfter("2024-03-10", 1)).toBe("2024-03-11");
    expect(dateAfter("2025-02-29", 3)).toBe("");
  });
  it("prevents duplicate or out of range teaching dates", () => {
    const value = { ...form(), name: "春季", startsOn: "2027-03-01", weeks: 2 };
    expect(validation(value)).toBe("");
    const day = { date: "2027-03-06", follows: "2027-03-01", reason: "补课" };
    expect(validation({ ...value, adjustments: [day] })).toBe("");
    expect(validation({ ...value, adjustments: [day, day] })).toContain("一次");
    expect(validation({ ...value, adjustments: [{ ...day, date: "2027-03-15" }] })).toContain("学期内");
    expect(validation({ ...value, startsOn: "2027-03-02" })).toContain("周一");
  });
});
