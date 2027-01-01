import { describe, expect, it } from "vitest";
import { groupInput, status, type Material } from "../src/features/knowledge/model/materials";

describe("collection approval", () => {
  const first = "34567890-dead-4657-b012-000000001234";
  const second = "12345678-a00e-459a-8621-654987321000";
  it("submits an ordered, unique list only to a selected audience", () => {
    expect(groupInput(" 阅读 ", "selected", true, first + "，\n" + second, 2)).toEqual({
      name: "阅读", audience: "selected", enabled: true, members: [second, first], expectedRevision: 2,
    });
    expect(groupInput("阅读", "campus", false, first, 2).members).toEqual([]);
  });
  it("does not silently discard invalid or duplicate IDs", () => {
    expect(() => groupInput("阅读", "selected", true, first + " " + first.toUpperCase(), 0)).toThrow("重复");
    expect(() => groupInput("阅读", "selected", true, first + " z", 0)).toThrow("检查");
  });
  it("distinguishes revisions in progress from the current publication", () => {
    const entry: Material = { id: first, title: "校历", origin: "办公室", revision: 3, time: "", action: "draft", publishedRevision: 2 };
    expect(status(entry)).toContain("第 2 版");
    expect(status({ ...entry, action: "withdraw", publishedRevision: 0 })).toBe("已撤回");
    expect(status({ ...entry, action: "publish", publishedRevision: 3 })).toBe("已发布");
  });
});
