import { describe, expect, it } from "vitest";
import { constrain, emptyResources, explainSelection, permissions, templates } from "../src/features/identity/model/devices";

describe("设备授权范围", () => {
  it("初始无权，移除对应能力时清空关联范围", () => {
    const selection = emptyResources();
    selection.documents.all = true;
    selection.files.ids.push("approved");
    selection.boards.all = true;
    selection.createDocuments = selection.createFiles = selection.createPosts = true;
    const onlyPosts = constrain(["posts.mine.read"], selection);
    expect(onlyPosts).toEqual({ ...emptyResources(), boards: { all: true, ids: [] } });
    expect(constrain(["profile.read"], selection)).toEqual(emptyResources());
    expect(constrain(["files.write"], onlyPosts)).toEqual(emptyResources());
  });
  it("常见用途只设置操作，选定具体资源之前不能签发", () => {
    for (const template of templates) {
      const scopes = [...template.scopes];
      const clean = constrain(scopes, emptyResources());
      expect(clean).toEqual(emptyResources());
      expect(explainSelection(scopes, clean)).toBeTruthy();
    }
    const selected = emptyResources();
    selected.boards.all = true;
    selected.createPosts = true;
    expect(permissions({ scopes: ["posts.mine.write"], resources: selected }))
      .toEqual(["编辑我的普通帖", "全部版块（含以后新增）", "允许发帖"]);
  });
  it("空范围不会自动解读为全量", () => {
    const none = emptyResources();
    expect(explainSelection([], none)).toBeTruthy();
    expect(explainSelection(["posts.campus.read"], none)).toContain("版块");
    expect(explainSelection(["files.list"], none)).toContain("文件");
    expect(explainSelection(["profile.read"], none)).toBe("");
    none.documents.ids.push("one");
    expect(explainSelection(["files.download"], none)).toBe("");
    expect(none.files.ids).toEqual([]);
  });
});
