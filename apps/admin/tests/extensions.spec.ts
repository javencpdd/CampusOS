import { describe, expect, it } from "vitest";
import { versions, describe as explain, type Installation, type Package } from "../src/features/extensions/model/directory";
import { coverage, selectRule } from "../src/features/extensions/model/preview";
import { annotation } from "../src/features/moderation/model/hints";

describe("管理插件", () => {
  it("升级按语义版本比较，回退只列曾获批的受信版本", () => {
    const current = { publisher: "campus", plugin: "review", version: "1.9.0", trusted: true } as Package;
    const versionsOf = ["1.10.0", "1.8.0", "1.7.0"].map((version, index) => ({ ...current, version, id: String(index) }));
    const all = [...versionsOf, { ...current, publisher: "other", version: "2.0.0" }, { ...current, trusted: false, version: "2.0.0" }];
    const i = { previous: ["1"] } as Installation;
    expect(versions(i, current, all, "upgrade")).toEqual([versionsOf[0]]);
    expect(versions(i, current, all, "rollback")).toEqual([versionsOf[1]]);
  });
  it("规则文字说明以建案时间为准", () => {
    expect(explain({ when: { ageBand: "over-24h" }, hint: "backlog" })).toBe("建案超过 24 小时 → 积压待办");
  });
  it("按顺序覆盖，条件变化只统计实际提示差异", () => {
    const first = { when: { state: "appealed" }, hint: "independent-review" };
    const both = { when: { state: "appealed", countBand: "five-plus" }, hint: "backlog" };
    const input = { state: "appealed", countBand: "five-plus", ageBand: "over-24h" };
    expect(selectRule([first, both], input)).toEqual({ rule: 1, hint: first.hint });
    expect(selectRule([first, both], { ...input, state: "pending" })).toBeUndefined();
    expect(coverage([first, both])).toMatchObject({ withHint: 9, cases: 63, firstHits: [9, 0], shadowed: [2] });
    expect(coverage([both, first], [first, both]).changed).toHaveLength(3);
    expect(coverage([first, both], [first]).changed).toHaveLength(0);
    expect(coverage([], [first]).changed).toHaveLength(9);
    expect(coverage([first], []).changed).toHaveLength(9);
    expect(coverage(Array.from({ length: 64 }, () => first)).shadowed).toHaveLength(63);
  });
  it("仅在同页同修订下展示提示", () => {
    const p = { hintRef: "r", items: [] };
    const row = { id: "id", revision: 1 } as Parameters<typeof annotation>[1];
    const hints = { reference: "r", items: [{ ...row, hint: "independent-review" }] };
    expect(annotation(p, row, hints)).toBe("建议独立复核");
    expect(annotation({ ...p, hintRef: "next" }, row, hints)).toBe("");
    expect(annotation(p, { ...row, revision: 2 }, hints)).toBe("");
  });
});
