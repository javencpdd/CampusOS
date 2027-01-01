import { describe, expect, it } from "vitest";
import { availablePages, matchesPage } from "../src/layouts/pages";

function results(query: string, owner = true, reviewer = false) {
  return availablePages(owner, reviewer).filter(p => matchesPage(p, p.group === "system" ? "系统管理" : "", query))
    .map(p => p.to);
}

describe("管理功能搜索", () => {
  it("按关键词、分组与名称组合筛选，接受全角和紧凑写法", () => {
    expect(results("系统 扩展")).toEqual(["/extensions"]);
    expect(results("  Ａｉ模型  服务商 ")).toEqual(["/inference"]);
    expect(results("邮箱 验证码")).toEqual(["/registration"]);
    expect(results("授权")).toEqual(["/personal-access", "/roles"]);
    expect(results("模型 插件")).toEqual([]);
    expect(results("  ")).toHaveLength(availablePages(true, false).length);
  });

  it("审核账号的搜索范围只包含当前获准的页面", () => {
    expect(results("", false, true)).toEqual(["/review"]);
    expect(results("管理包", false, true)).toEqual([]);
    expect(results("注册", false, true)).toEqual([]);
    expect(results("模型", false, true)).toEqual([]);
    expect(results("", false, false)).toEqual([]);
  });
});
