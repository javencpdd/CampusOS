import { describe, expect, it } from "vitest";
import { parts, validate } from "../src/features/knowledge/model/sources";

describe("library query and snippets", () => {
  it("uses a bounded number of code points after whitespace folding", () => {
    expect(validate("   参考 \n 资料 ").query).toBe("参考 资料");
    expect(validate(" 📘 ").problem).toBeTruthy();
    expect(validate("📘".repeat(64)).problem).toBe("");
    expect(validate("a".repeat(65)).problem).toBeTruthy();
  });
  it("does not interpret patterns or rich text in a query", () => {
    expect(parts("参考 <A.*> 资料", "<a.*>")).toEqual({ before: "参考 ", match: "<A.*>", after: " 资料" });
    expect(parts("ABC", ".*").match).toBe("");
    expect(parts("a\u0130BC", "bc").before).toBe("a\u0130BC");
  });
});
