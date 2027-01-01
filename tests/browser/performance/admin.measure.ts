import { strict as assert } from "node:assert";
import { test } from "node:test";
import { setTimeout as delay } from "node:timers/promises";
import { login, site } from "../helpers.ts";
import { measureProfile } from "./profile.ts";
import { measureTraffic } from "./traffic.ts";

test("Admin login, local navigation and idle traffic stay within the admin API", { timeout: 60_000 }, async () => {
  const { context, close } = await measureProfile();
  try {
    const page = context.pages()[0] ?? await context.newPage();
    await page.setViewportSize({ width: 1366, height: 880 });
    page.setDefaultTimeout(8_000);
    const report = measureTraffic(page, "admin");
    await page.goto(site.root + "/admin/extensions");
    await page.getByRole("heading", { name: "管理台登录" }).waitFor();
    await report("cold");
    await login(page, site.admin);
    await page.getByText(/尚未配置受信发布者/).waitFor();
    const loginRequests = await report("plugins");
    assert.equal(loginRequests.filter(p => p === "GET /api/admin/extensions").length, 1);
    assert.equal(loginRequests.filter(p => p === "GET /api/admin/boards").length, 1);
    assert.ok(!loginRequests.some(p => p.includes("/inference")));

    const find = page.getByRole("searchbox", { name: "搜索管理功能" });
    await find.fill("服务商");
    await page.getByRole("link", { name: "AI 模型" }).waitFor();
    await report("search-idle");
    await find.press("Enter");
    await page.getByText(/尚未登记连接和模型/).waitFor();
    assert.deepEqual(await report("models"), ["GET /api/admin/inference"]);
    await delay(5_000);
    await report("foreground-idle");
    const other = await context.newPage();
    await other.bringToFront();
    await page.waitForFunction(() => document.hidden, undefined, { polling: 100 });
    await delay(5_000);
    await report("background-idle");
    await page.bringToFront();
    await page.waitForFunction(() => !document.hidden, undefined, { polling: 100 });
    await page.getByRole("link", { name: "个人 API" }).click();
    await page.getByLabel("开放个人 API", { exact: true }).waitFor();
    const resumed = await report("resume-device-policy");
    assert.equal(resumed.filter(p => p === "GET /api/admin/personal-access").length, 1);
    assert.ok(resumed.every(p => p.startsWith("GET ")), "navigation must not trigger a write");
  } finally {
    await close();
  }
});
