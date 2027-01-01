import { describe, expect, it } from "vitest";
import { checkTrial } from "../src/features/inference/model/trial";

describe("管理模型手工试用", () => {
  it("按 Unicode 码点计数，允许换行、制表和多语言正文", () => {
    expect(checkTrial("🌱".repeat(2000))).toEqual({ count: 2000, warning: "", ready: true });
    expect(checkTrial("🌱".repeat(2000) + "。").ready).toBe(false);
    expect(checkTrial("新学期\n\tمكتبة").ready).toBe(true);
    expect(checkTrial(" \r\n\t").ready).toBe(false);
  });

  it("拦截论坛凭据与方向控制字符，提示不包含原文", () => {
    for (const value of ["cosd1_marker", "Bearer CoSa1_marker", "\u202e标记", "\u200e", "\u2067", "\x7f", "\ud800"]) {
      const result = checkTrial(value);
      expect(result.ready).toBe(false);
      expect(result.warning.length).toBeGreaterThan(0);
      expect(result.warning).not.toContain(value);
    }
  });
});
