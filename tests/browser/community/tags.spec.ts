import { strict as assert } from "node:assert";
import { test } from "node:test";
import { checkWidth, launch, login, screenshot, site } from "../helpers.ts";
import { audit } from "../visual/audit.ts";

test("普通帖标签、精确筛选、编辑与冲突保留", async () => {
  const browser = await launch();
  try {
    const p = await browser.newPage({ viewport: { width: 390, height: 920 }, locale: "zh-CN" });
    const errors: string[] = [];
    p.setDefaultTimeout(8500);
    p.on("pageerror", e => errors.push(e.message));
    const button = (name: string) => p.getByRole("button", { name, exact: true });
    const link = (name: string) => p.getByRole("link", { name, exact: true });
    await p.goto(site.root);
    await login(p, site.author);
    await link("发布帖子").click();
    await p.getByLabel("标题", { exact: true }).fill("图书馆周末活动");
    await p.getByLabel("正文", { exact: true }).fill("周末一起学习");
    await p.getByLabel("标签 1", { exact: true }).fill("ＡＩ");
    await button("添加标签").click();
    await p.getByLabel("标签 2", { exact: true }).fill("考研");
    await checkWidth(p);
    await button("确认发布").click();
    await link("按标签筛选 AI").click();
    const search = p.getByRole("searchbox", { name: "按标签筛选" });
    await search.waitFor();
    assert.equal(await search.inputValue(), "AI");
    await search.fill("ai");
    await button("筛选").click();
    await link("图书馆周末活动").waitFor();
    await checkWidth(p);
    await screenshot(p, "tags-list-390");
    assert.deepEqual((await audit(p)).errors, []);
    await link("图书馆周末活动").click();
    await button("编辑帖子").click();
    const dialog = p.getByRole("dialog");
    await dialog.getByLabel("标题", { exact: true }).fill("阅读与自习");
    await button("移除标签 1").click();
    await p.setViewportSize({ width: 320, height: 860 });
    await checkWidth(p);
    assert.ok(await dialog.evaluate(el => el.scrollWidth === el.clientWidth));
    await screenshot(p, "tags-edit-320", false);
    assert.deepEqual((await audit(p)).errors, []);
    await button("保存修改").click();
    await p.getByRole("heading", { name: "阅读与自习" }).waitFor();
    await link("按标签筛选 考研").waitFor();
    assert.equal(await link("按标签筛选 AI").count(), 0);

    await button("编辑帖子").click();
    await dialog.getByLabel("正文", { exact: true }).fill("保留本地改动");
    const id = new URL(p.url()).pathname.split("/").at(-1);
    const competing = await p.request.patch(site.root + "/api/threads/" + id, {
      data: { expectedRevision: 2, commandId: crypto.randomUUID(), body: "新内容" },
    });
    assert.equal(competing.status(), 200);
    await button("保存修改").click();
    await dialog.getByText("帖子已更新", { exact: false }).waitFor();
    assert.equal(await dialog.getByLabel("正文", { exact: true }).inputValue(), "保留本地改动");
    await p.keyboard.press("Escape");
    await button("刷新帖子").click();
    await p.getByText("新内容", { exact: true }).waitFor();
    assert.deepEqual(errors, []);
  } finally { await browser.close(); }
});
