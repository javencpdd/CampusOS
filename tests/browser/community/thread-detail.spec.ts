import { strict as assert } from "node:assert";
import { after, before, test } from "node:test";
import type { Browser, Page } from "playwright-core";
import { checkWidth, launch, login, logout, screenshot, site } from "../helpers.ts";

let browser: Browser;
const privatePath = "/threads/" + site.private;
const privateApi = "/api" + privatePath;
const sharedPath = "/threads/" + site.shared;
const privateTitle = "我的读书笔记";
const sharedTitle = "周末校园旧书交换会";
before(async () => { browser = await launch(); });
after(async () => { await browser?.close(); });

async function open(width: number) {
  const context = await browser.newContext({ viewport: { width, height: width < 600 ? 820 : 880 }, locale: "zh-CN" });
  const page = await context.newPage();
  page.setDefaultTimeout(8_000);
  const errors: string[] = [];
  page.on("pageerror", e => errors.push(e.message));
  page.on("console", e => {
    if (e.type() === "error" && !e.text().includes("Failed to load resource")) errors.push(e.text());
  });
  return { page, errors };
}

async function hidden(page: Page) {
  const text = await page.locator("body").innerText();
  assert(!text.includes(privateTitle) && !text.includes("仅自己可见的阅读清单"));
}

for (const width of [1366, 390, 320]) {
  test("真实登录、刷新、退出、返回和切换账号 " + width, async () => {
    const { page, errors } = await open(width);
    try {
      await page.goto(site.root + privatePath);
      await page.getByRole("heading", { name: "登录 CampusOS" }).waitFor();
      await checkWidth(page);
      await screenshot(page, "signin-" + width);
      await login(page, site.author);
      await page.getByRole("heading", { name: privateTitle }).waitFor();
      await page.reload();
      await page.getByRole("heading", { name: privateTitle }).waitFor();
      assert.match(await page.locator("article").innerText(), /仅自己可见/);
      assert.equal(await page.evaluate(() => document.cookie), "");
      await checkWidth(page);
      await screenshot(page, "thread-" + width);
      await page.getByRole("navigation").getByRole("link", { name: "校园社区" }).click();
      await logout(page);
      await page.goBack();
      await page.getByRole("heading", { name: "登录 CampusOS" }).waitFor();
      await hidden(page);
      await login(page, site.reader);
      await page.getByText("无法查看这篇帖子", { exact: true }).waitFor();
      await hidden(page);
      await checkWidth(page);
      await screenshot(page, "unavailable-" + width);
      await page.goto(site.root + sharedPath);
      await page.getByRole("heading", { name: sharedTitle }).waitFor();
      assert(!(await page.locator("article").innerText()).includes("我发布的"));
      await checkWidth(page);
      await screenshot(page, "shared-" + width);
      await logout(page);
      await page.reload();
      await page.getByRole("heading", { name: "登录 CampusOS" }).waitFor();
      await hidden(page);
      assert.deepEqual(errors, []);
    } finally { await page.context().close(); }
  });
}

test("请求失败可重试，服务撤销会话后清空正文", async () => {
  const { page, errors } = await open(1280);
  try {
    await page.route("**" + privateApi, route => route.fulfill({
      status: 503, contentType: "application/json", headers: { "x-request-id": "failure-case" },
      json: { code: "unavailable", requestId: "failure-case" },
    }), { times: 1 });
    await page.goto(site.root + privatePath);
    await login(page, site.author);
    await page.getByText("请求编号 failure-case").waitFor();
    await hidden(page);
    await page.getByRole("button", { name: "重新加载" }).click();
    await page.getByRole("heading", { name: privateTitle }).waitFor();
    const exit = await page.request.delete(site.root + "/api/session");
    assert.equal(exit.status(), 204);
    await page.getByRole("button", { name: "刷新帖子" }).click();
    await page.getByText("登录已过期，请重新登录。").waitFor();
    await hidden(page);
    assert.deepEqual(errors, []);
  } finally { await page.context().close(); }
});

test("新用户登录后到达的旧响应不能显示", { timeout: 25_000 }, async () => {
  const { page, errors } = await open(1240);
  let release!: () => void;
  const barrier = new Promise<void>(resolve => { release = resolve; });
  let captured!: () => void;
  const requested = new Promise<void>(resolve => { captured = resolve; });
  try {
    await page.route("**" + privateApi, async route => {
      const response = await route.fetch();
      assert.equal(response.status(), 200);
      captured();
      await barrier;
      await route.fulfill({ response }).catch(() => {});
    }, { times: 1 });
    await page.goto(site.root + privatePath);
    await login(page, site.author);
    await page.getByText("正在读取帖子…").waitFor();
    await requested;
    await logout(page);
    await login(page, site.reader);
    await page.getByText("无法查看这篇帖子", { exact: true }).waitFor();
    release();
    await page.waitForLoadState("networkidle");
    await hidden(page);
    assert.deepEqual(errors, []);
  } finally { release(); await page.context().close(); }
});

test("另一标签页退出和换号后，原页面重新校验身份与帖子权限", async () => {
  const { page, errors } = await open(1280);
  const other = await page.context().newPage();
  other.setDefaultTimeout(8_000);
  other.on("pageerror", e => errors.push(e.message));
  try {
    await page.goto(site.root + privatePath);
    await login(page, site.author);
    await page.getByRole("heading", { name: privateTitle }).waitFor();
    await other.goto(site.root + privatePath);
    await other.getByRole("heading", { name: privateTitle }).waitFor();
    await page.bringToFront();
    await logout(page);
    await other.bringToFront();
    await other.getByRole("heading", { name: "登录 CampusOS" }).waitFor();
    await hidden(other);
    await page.bringToFront();
    await login(page, site.reader);
    await other.bringToFront();
    await other.getByText("无法查看这篇帖子", { exact: true }).waitFor();
    await hidden(other);
    assert.deepEqual(errors, []);
  } finally {
    await other.close();
    await page.context().close();
  }
});
