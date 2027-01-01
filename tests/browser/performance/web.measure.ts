import { strict as assert } from "node:assert";
import { test } from "node:test";
import { setTimeout as delay } from "node:timers/promises";
import { login, logout, site } from "../helpers.ts";
import { measureTraffic } from "./traffic.ts";
import { measureProfile } from "./profile.ts";

// Measure a real page in a new profile. Report encoded response bodies,
// without headers. Browser-internal requests such as favicon are excluded.
test("Web load and session traffic", { timeout: 60_000 }, async () => {
  const { context, close } = await measureProfile();
  const page = context.pages()[0] ?? await context.newPage();
  await page.setViewportSize({ width: 1366, height: 880 });
  page.setDefaultTimeout(8_000);
  const report = measureTraffic(page, "web");
  const thread = async () => {
    await page.getByRole("heading", { name: "周末校园旧书交换会" }).waitFor();
    await page.getByLabel("回复帖子", { exact: true }).waitFor();
  };
  try {
    await page.goto(site.root + "/threads/" + site.shared);
    await page.getByRole("heading", { name: "登录 CampusOS" }).waitFor();
    await report("cold");
    await login(page, site.reader);
    await thread();
    await report("login");
    await page.getByRole("navigation").getByRole("link", { name: "校园社区" }).click();
    await page.getByRole("heading", { name: "校园社区" }).waitFor();
    await page.getByRole("region", { name: "帖子列表" }).waitFor();
    await report("navigate");
    await page.goBack();
    await thread();
    await report("back");
    await delay(5_000);
    await report("foreground-idle");
    const other = await context.newPage();
    await other.bringToFront();
    await page.waitForFunction(() => document.hidden, undefined, { polling: 100 });
    await delay(5_000);
    await report("background-idle");
    await page.bringToFront();
    await thread();
    await report("resume");
    await logout(page);
    await login(page, site.reader);
    await thread();
    await report("relogin");
  } finally {
    await close();
  }
});

test("A real hidden-tab transition keeps only the current author's draft", { timeout: 35_000 }, async () => {
  const { context, close } = await measureProfile();
  const page = context.pages()[0] ?? await context.newPage();
  page.setDefaultTimeout(8_000);
  try {
    await page.goto(site.root + "/threads/new");
    await login(page, site.author);
    const title = page.getByLabel("标题", { exact: true });
    await title.fill("未发布的朗读会");
    const other = await context.newPage();
    await other.bringToFront();
    await page.waitForFunction(() => document.hidden, undefined, { polling: 100 });
    await title.waitFor({ state: "detached" });
    await page.bringToFront();
    assert.equal(await title.inputValue(), "未发布的朗读会");
    await other.bringToFront();
    await other.goto(site.root + "/");
    await logout(other);
    await login(other, site.reader);
    await page.bringToFront();
    assert.equal(await title.inputValue(), "");
    assert.equal(await page.evaluate(() => window.localStorage.length + window.sessionStorage.length), 0);
  } finally { await close(); }
});
