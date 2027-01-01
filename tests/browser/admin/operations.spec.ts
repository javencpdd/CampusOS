import { strict as assert } from "node:assert";
import { after, before, test } from "node:test";
import type { Browser } from "playwright-core";
import { checkWidth, launch, login, screenshot, site } from "../helpers.ts";

let browser: Browser;
before(async () => { browser = await launch(); });
after(async () => { await browser?.close(); });

test("运维总览使用只读接口，支持窄屏、筛选、撤权及会话过期", async () => {
  const page = await browser.newPage({ viewport: { width: 1366, height: 940 }, locale: "zh-CN" });
  const errors: string[] = [];
  page.setDefaultTimeout(8000);
  page.on("pageerror", e => errors.push(e.message));
  page.on("request", req => {
    if (new URL(req.url()).pathname === "/api/admin/operations" && req.method() !== "GET") errors.push(req.method());
  });
  try {
    await page.goto(site.root + "/admin/");
    await login(page, site.admin);
    await page.getByRole("link", { name: "运维总览" }).click();
    const instance = page.getByRole("region", { name: "当前实例" });
    const refresh = page.getByRole("button", { name: "刷新总览" });
    const search = page.getByRole("searchbox", { name: "筛选接口" });
    await instance.waitFor();
    await page.getByText("暂无对账记录").waitFor();
    await refresh.click();
    await page.getByRole("table", { name: "本地任务" }).getByText("检索索引").waitFor();
    await page.getByText("operations.overview", { exact: true }).waitFor();
    await search.fill("不存在");
    await page.getByRole("status").filter({ hasText: "没有匹配的接口。" }).waitFor();
    await search.fill("OPERATIONS");
    assert.equal(await page.getByRole("table", { name: "接口性能" }).locator("tbody tr").count(), 1);
    await search.clear();
    await page.locator("summary").click();
    for (const width of [1366, 981, 721, 390, 320]) {
      await page.setViewportSize({ width, height: width < 600 ? 820 : 940 });
      await checkWidth(page);
      if ([1366, 390, 320].includes(width)) await screenshot(page, "operations-" + width);
    }
    await page.route("**/api/admin/operations", async route => {
      await route.fulfill({ status: 403, json: { code: "forbidden", requestId: "permission" } });
    }, { times: 1 });
    await refresh.click();
    await page.getByRole("alert").filter({ hasText: "当前账号没有操作权限" }).waitFor();
    assert.equal(await instance.count(), 0);
    assert.equal(await page.getByRole("table").count(), 0);
    await page.getByRole("button", { name: "重试" }).click();
    await instance.waitFor();
    assert.equal((await page.request.delete(site.root + "/api/admin/session")).status(), 204);
    await refresh.click();
    await page.getByRole("heading", { name: "管理台登录" }).waitFor();
    assert.equal(await instance.count(), 0);
    assert.deepEqual(errors, []);
  } finally { await page.context().close(); }
});

test("异常状态不会被正常历史或关闭的后台任务掩盖", async () => {
  const page = await browser.newPage({ viewport: { width: 320, height: 800 }, locale: "zh-CN" });
  page.setDefaultTimeout(8000);
  try {
    await page.route("**/api/admin/operations", async route => {
      const response = await route.fetch();
      const data = await response.json();
      data.assets.available = false;
      data.workers = false;
      data.queues[0].dead = 2;
      data.connectors.unknownMail = 1;
      data.revision = "a".repeat(64);
      await route.fulfill({ response, json: data });
    });
    await page.goto(site.root + "/admin/operations");
    await login(page, site.admin);
    const tasks = page.getByRole("region", { name: "需要处理" });
    for (const text of ["原件目录不可用", "已关闭后台任务", "campusosctl instance deliveries", "外发结果未确定"]) {
      await tasks.getByText(text).waitFor();
    }
    await page.locator("summary").click();
    await page.getByText("a".repeat(64)).waitFor();
    await checkWidth(page);
    await screenshot(page, "operations-attention-320");
    await page.getByRole("link", { name: "原件与容量" }).last().click();
    await page.getByRole("heading", { name: "原件与容量", exact: true }).waitFor();
  } finally { await page.context().close(); }
});
