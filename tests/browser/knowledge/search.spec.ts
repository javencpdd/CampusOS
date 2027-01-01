import { strict as assert } from "node:assert";
import { randomUUID } from "node:crypto";
import { test } from "node:test";
import type { Page } from "playwright-core";
import { checkWidth, launch, login, screenshot, site } from "../helpers.ts";

const button = (p: Page, name: string) => p.getByRole("button", { name, exact: true });
const guide = "图书馆阅览室开放安排";
const text = "东区图书馆提供自习座位，周末照常开放。";
async function write(p: Page, path: string, extra: object) {
  const response = await p.request.post(site.root + "/api/admin/knowledge/" + path,
    { data: { commandId: randomUUID(), expectedRevision: 0, ...extra } });
  assert.ok(response.ok(), path + " " + response.status());
  return response.json();
}

async function waitForUpdate(p: Page, check: () => Promise<boolean>) {
  for (let i = 0; i < 50; i++) {
    if (await check()) return;
    await p.waitForTimeout(200);
  }
  throw new Error("Index update was not visible");
}

test("公开目录、成员查找、打开出处、失效引用和索引重建", async () => {
  const browser = await launch();
  try {
    const guest = await browser.newPage({ viewport: { width: 390, height: 844 } });
    const reader = await browser.newPage({ viewport: { width: 1366, height: 900 } });
    const admin = await browser.newPage({ viewport: { width: 1280, height: 860 } });
    const errors: string[] = [];
    for (const page of [guest, reader, admin]) {
      page.on("pageerror", err => errors.push(err.message));
      page.setDefaultTimeout(9500);
    }
    await admin.goto(site.root + "/admin/knowledge");
    await login(admin, site.admin);
    const collection = await write(admin, "collections", { name: "图书馆指南", audience: "public", members: [], enabled: true });
    const m = await write(admin, "materials", { title: guide, body: text, origin: "读者服务中心", action: "publish", collection });
    const limited = await write(admin, "collections", { name: "院系办事指南", audience: "campus", members: [], enabled: true });
    await write(admin, "materials", { title: "办理图书馆借阅卡", body: "学生可前往学院服务大厅。", origin: "教务办", action: "publish", collection: limited });
    await guest.goto(site.root);
    await guest.getByRole("link", { name: "公开资料" }).click();
    await button(guest, guide).click();
    await guest.getByText(text, { exact: true }).waitFor();
    await button(guest, "关闭").click();
    assert.equal(await guest.getByText("院系办事指南", { exact: false }).count(), 0);
    await checkWidth(guest);
    await screenshot(guest, "knowledge-public-390");
    await reader.goto(site.root);
    await login(reader, site.reader);
    await button(reader, "我的菜单").click();
    assert.equal(await reader.getByRole("link", { name: /扩展授权|个人模型/ }).count(), 0);
    await reader.getByRole("link", { name: "校园知识" }).click();
    await reader.getByText("我的成员编号").click();
    const profile = await (await reader.request.get(site.root + "/api/session")).json();
    await reader.getByText(profile.account.id).waitFor();
    await reader.getByText("我的成员编号").click();
    await waitForUpdate(reader, async () => {
      const response = await reader.request.post(site.root + "/api/knowledge/search", { data: { query: "图书馆", area: "all" } });
      return (await response.json()).items.length === 3;
    });
    for (const p of [guest, reader]) {
      const input = p.getByLabel("检索词");
      await input.fill("图书馆");
      await input.press("Enter");
      await p.getByRole("region", { name: "搜索结果" }).getByRole("button", { name: guide }).waitFor();
      assert.equal(new URL(p.url()).search, "");
      await checkWidth(p);
    }
    assert.equal(await guest.getByRole("article").count(), 1);
    assert.equal(await reader.getByRole("article").count(), 3);
    assert.equal(await reader.getByText(/选作依据|近期发送授权|依据所选提问/).count(), 0);
    await screenshot(reader, "knowledge-1366");
    await reader.setViewportSize({ width: 320, height: 840 });
    await checkWidth(reader);
    await screenshot(reader, "knowledge-320");
    await button(reader, "周末校园旧书交换会").click();
    await reader.getByRole("dialog").waitFor();
    assert.equal(await reader.getByText("依据原文提问").count(), 0);
    await reader.getByRole("link", { name: "前往原帖" }).click();
    await reader.waitForURL(site.root + "/threads/" + site.shared);
    await reader.getByRole("heading", { name: "周末校园旧书交换会" }).waitFor();

    await write(admin, "materials/" + m.id + "/withdraw", { expectedRevision: m.revision, collection });
    await button(guest, guide).click();
    await guest.getByRole("dialog").getByText(/内容已不可用/).waitFor();
    assert.equal(await guest.getByText(text).count(), 0);
    await button(guest, "关闭").click();
    await guest.getByText(/请重新检索/).waitFor();
    assert.equal(await button(guest, guide).count(), 0);
    await button(admin, "管理索引").click();
    await button(admin, "重建官方资料索引").click();
    await button(admin, "确认重建").click();
    await admin.getByText(/已提交重建请求/).waitFor();
    await waitForUpdate(admin, async () => {
      const status = await (await admin.request.get(site.root + "/api/admin/knowledge/index")).json();
      return status.runs.some((r: { finished: boolean }) => r.finished);
    });
    await button(admin, "刷新进度").click();
    await admin.getByText(/本次已完成 · 已扫描 2 条/).waitFor();
    await screenshot(admin, "admin-index-1280");
    assert.deepEqual(errors, []);
  } finally { await browser.close(); }
});
