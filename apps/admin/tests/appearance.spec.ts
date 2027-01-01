import { describe, expect, it } from "vitest";
import { accepted, type Theme } from "@campusos/theme-schema";
import { templates } from "../src/features/appearance/library/templates";
import { starter, suggestId } from "../src/features/appearance/editor/new";
import { undoable } from "../src/features/appearance/editor/history";
import { blocker, current, prepare } from "../src/features/appearance/model/directory";
import { checkSource } from "../src/features/appearance/model/transfer";

describe("风格包编辑", () => {
  it("官方模板均可独立校验且在各目标内有结构差异", () => {
    const profiles = { web: new Set<string>(), admin: new Set<string>(), "personal-space": new Set<string>() };
    for (const item of templates) {
      const target = item.target as keyof typeof profiles;
      expect(accepted(item,target),item.id).toBe(true);
      profiles[target].add([item.layout.desktop,item.surfaces.list,item.surfaces.profile,item.surfaces.records].join("/"));
    }
    expect(Object.values(profiles).map(group => group.size)).toEqual([6,3,3]);
  });
  it("三个目标各自符合合同，标识避开保留记录", () => {
    for (const target of ["web","admin","personal-space"] as const) {
      const pack = starter(target, "my-style-1");
      expect(accepted(pack, target)).toBe(true);
      expect(checkSource(JSON.stringify(pack))).toBe("");
    }
    expect(suggestId(["my-style-1","my-style-3"])).toBe("my-style-2");
    expect(checkSource("字".repeat(90000))).toMatch("256 KiB");
    expect(checkSource("{")).toMatch("JSON");
  });
  it("撤销重做不修改原稿，连续输入合并，新编辑切断重做链", () => {
    const pack = starter("web", "test");
    const editor = undoable(pack);
    editor.patch({ name: "新" }, "name");
    editor.patch({ name: "新作" }, "name");
    editor.undo();
    expect(editor.value.value).toBe(pack);
    expect(editor.canUndo.value).toBe(false);
    editor.redo();
    expect(editor.value.value.name).toBe("新作");
    editor.undo();
    editor.patch({ version: "1.1.0" });
    expect(editor.canRedo.value).toBe(false);
    for (let i = 0; i < 55; i++) editor.patch({ name: String(i) });
    for (let i = 0; i < 55; i++) editor.undo();
    expect(editor.value.value.name).toBe("14");
    expect(pack.version).toBe("1.0.0");
  });
  it("按目标匹配，卸载保留身份，回滚不能使已用版本号重新生效", () => {
    const pack = starter("admin", "test");
    const item: Theme = { id: "a", target: "admin", slug: "test", name: pack.name, accent: pack.tokens.accent,
      enabled: true, corners: "soft", revision: 5, version: "1.0.0", latest: "1.0.3" };
    const site = { revision: 1, adminThemeId: "a", themeId: "", brand: "Campus", themes: [item] };
    expect(current(site,"web")).toBe("");
    expect(current(site,"admin")).toBe("a");
    expect(prepare(site,starter("web","test")).themeId).toBeUndefined();
    const source = prepare(site,pack);
    expect(blocker(site,source)).toMatch("1.0.3");
    expect(blocker(site,source,false)).toBe("");
    expect(blocker(site,{ ...source, pack: { ...pack, version: "1.0.4" } })).toBe("");
    item.revision++;
    expect(blocker(site,source,false)).toMatch("不一致");
    item.removed = true;
    expect(blocker(site,source)).toMatch("卸载");
  });
});
