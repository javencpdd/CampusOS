import { strict as assert } from "node:assert";
import { readFile } from "node:fs/promises";
import { test } from "node:test";
import type { Page } from "playwright-core";
import { checkWidth, launch, login, logout, screenshot, site } from "../helpers.ts";

const title = "微积分 · 复习提纲";
const first = "微积分初稿.txt";
const revised = "微积分期末稿.txt";

async function pick(page: Page, name: string) {
  const dialog = page.getByRole("dialog");
  await dialog.getByLabel("选择本地文件").setInputFiles({ name, mimeType: "text/plain", buffer: Buffer.from(name) });
  await dialog.getByRole("button", { name: "上传到文件库" }).click();
  await dialog.getByRole("listitem").filter({ hasText: name }).getByRole("button", { name: "添加", exact: true }).click();
}

test("文档复用原件、重试、修订、还原和删除", async () => {
  const browser = await launch();
  try {
    const page = await browser.newPage({ viewport: { width: 1366, height: 890 }, locale: "zh-CN" });
    const errors: string[] = [];
    page.on("pageerror", e => errors.push(e.message));
    page.setDefaultTimeout(8_000);
    const button = (name: string) => page.getByRole("button", { name, exact: true });
    const dialog = page.getByRole("dialog");
    await page.goto(site.root);
    await login(page, site.author);
    await button("我的菜单").click();
    await page.getByRole("link", { name: "我的文档", exact: true }).click();
    await page.getByText("暂无文档", { exact: false }).waitFor();
    await button("新建文档").click();
    await pick(page, first);
    const field = page.getByLabel(/文档标题/);
    assert.equal(await field.inputValue(), "微积分初稿");
    await field.fill(title);
    const commands: string[] = [];
    await page.route("**/api/documents", async route => {
      if (route.request().method() !== "POST") return route.continue();
      commands.push(route.request().postDataJSON().commandId);
      if (commands.length > 1) return route.continue();
      const saved = await route.fetch();
      assert.equal(saved.status(), 201);
      await route.abort();
    });
    await button("创建文档").click();
    await dialog.getByRole("alert").waitFor();
    await button("创建文档").click();
    await page.getByRole("heading", { name: title }).waitFor();
    assert.equal(commands.length, 2);
    assert.equal(commands[0], commands[1]);
    await button("添加新版本").click();
    await pick(page, revised);
    await button("保存新版本").click();
    await page.getByText("已添加新版本").waitFor();
    await page.getByText("版本 2 · 更新于").waitFor();
    await button("添加新版本").click();
    await dialog.getByRole("listitem").filter({ hasText: first }).getByRole("button", { name: "添加", exact: true }).click();
    await button("保存新版本").click();
    await dialog.getByRole("alert").filter({ hasText: "这份原件已在文档中" }).waitFor();
    await page.keyboard.press("Escape");
    await dialog.waitFor({ state: "detached" });
    await button("版本记录").click();
    await button("设为当前").waitFor();
    await checkWidth(page);
    await screenshot(page, "document-history-1366");
    const download = page.waitForEvent("download");
    await dialog.getByRole("button", { name: "下载 " + first }).click();
    const data = await download;
    assert.equal(await readFile(await data.path(), "utf8"), first);
    await button("设为当前").click();
    await page.getByText("当前版本已切换").waitFor();
    await button("下载 " + first).waitFor();
    await button("重命名").click();
    await field.fill(title + "（修订）");
    await button("保存标题").click();
    await page.getByText("已修改标题").waitFor();
    for (const width of [1366, 390, 320]) {
      await page.setViewportSize({ width, height: 840 });
      await checkWidth(page);
      await screenshot(page, "documents-" + width);
    }
    await button("版本记录").click();
    await button("移除版本").click();
    await checkWidth(page);
    assert.equal(await dialog.evaluate(e => e.clientWidth === e.scrollWidth), true);
    await button("确认移除版本 2").click();
    await page.getByText("已移除历史版本").waitFor();
    await button("移入回收站").click();
    await button("确认移入").click();
    await page.getByText("已移入文档回收站").waitFor();
    await button("回收站").click();
    await button("还原").click();
    await page.getByText("已还原至我的文档").waitFor();
    await button("全部文档").click();
    await button("下载 " + first).waitFor();
    await logout(page);
    await login(page, site.reader);
    await page.getByText("暂无文档", { exact: false }).waitFor();
    assert.equal(await page.getByText(title, { exact: false }).count(), 0);
    await logout(page);
    await login(page, site.author);
    await button("移入回收站").click();
    await button("确认移入").click();
    await page.getByText("已移入文档回收站").waitFor();
    await button("回收站").click();
    await button("永久删除").click();
    await button("确认永久删除").click();
    await page.getByText("文档回收站为空").waitFor();
    await page.getByRole("link", { name: "我的文件", exact: true }).click();
    await button("下载 " + first).waitFor();
    await button("下载 " + revised).waitFor();
    assert.equal(await page.getByText(/已引用/).count(), 0);
    assert.deepEqual(errors, []);
  } finally { await browser.close(); }
});
