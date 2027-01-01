import { strict as assert } from "node:assert";
import { randomUUID } from "node:crypto";
import { after, before, test } from "node:test";
import type { Browser, Page } from "playwright-core";
import { checkWidth, launch, login, logout, screenshot, site } from "../helpers.ts";

let browser: Browser;
before(async () => { browser = await launch(); });
after(async () => { await browser?.close(); });

async function open(width: number, path = "") {
  const context = await browser.newContext({ viewport: { width, height: width < 600 ? 820 : 930 }, locale: "zh-CN" });
  const page = await context.newPage();
  const errors: string[] = [];
  page.setDefaultTimeout(7_000);
  page.on("pageerror", error => errors.push(error.message));
  page.on("console", e => {
    if (e.type() === "error" && !e.text().includes("Failed to load resource")) errors.push(e.text());
  });
  page.on("request", req => {
    const url = new URL(req.url());
    if (url.pathname.startsWith("/api/") && !url.pathname.startsWith("/api/admin/")) errors.push(url.pathname);
  });
  await page.goto(site.root + "/admin/" + path);
  await page.getByRole("heading", { name: "管理台登录" }).waitFor();
  await checkWidth(page);
  return { page, errors };
}

function row(page: Page, name: string) {
  return page.getByRole("listitem").filter({ hasText: name });
}
function button(page: Page, name: string) {
  return page.getByRole("button", { name, exact: true });
}

test("双端同名账号同时登录，后台退出只影响后台标签", async () => {
  const { page, errors } = await open(1366);
  try {
    await screenshot(page, "admin-sign-in-1366");
    const web = await page.context().newPage();
    await web.goto(site.root);
    await login(web, site.author);
    await page.bringToFront();
    await login(page, site.admin);
    await row(page, "校园生活").waitFor();
    assert.equal(await page.locator("header img").evaluate(img => (img as HTMLImageElement).naturalWidth > 0), true);
    const second = await page.context().newPage();
    await second.goto(site.root + "/admin/roles");
    await second.getByRole("heading", { name: "角色授权" }).waitFor();
    await logout(second);
    await page.bringToFront();
    await page.getByRole("heading", { name: "管理台登录" }).waitFor();
    assert.equal((await page.request.get(site.root + "/api/admin/session")).status(), 401);
    await web.bringToFront();
    await web.reload();
    await web.getByRole("region", { name: "帖子列表" }).waitFor();
    await logout(web);
    assert.deepEqual(errors, []);
  } finally { await page.context().close(); }
});

test("后台创建版块时丢失响应，使用相同命令重试，停用后用户端不可见", async () => {
  const { page, errors } = await open(1366, "boards");
  try {
    await login(page, site.admin);
    await row(page, "校园生活").waitFor();
    const keys: string[] = [];
    await page.route("**/api/admin/boards", async route => {
      if (route.request().method() !== "POST") return route.continue();
      keys.push(route.request().postDataJSON().commandId);
      if (keys.length !== 1) return route.continue();
      const result = await route.fetch();
      assert.equal(result.status(), 201);
      await result.dispose();
      await route.abort("failed");
    });
    const name = "学术交流";
    await button(page, "新建版块").click();
    await page.getByLabel("版块名称").fill(name);
    await button(page, "创建版块").click();
    await page.getByRole("alert").waitFor();
    await button(page, "创建版块").click();
    await row(page, name).waitFor();
    assert.ok(keys.length === 2 && keys[0] === keys[1]);
    assert.equal(await row(page, name).count(), 1);
    const user = await page.context().newPage();
    await user.goto(site.root);
    await login(user, site.reader);
    await user.getByRole("link", { name, exact: true }).waitFor();
    await page.bringToFront();
    await row(page, name).getByRole("button", { name: "编辑" }).click();
    await page.getByLabel("启用版块").uncheck();
    await page.getByText(/原有内容与授权/).waitFor();
    await button(page, "保存修改").click();
    await row(page, name).getByText("已停用").waitFor();
    await screenshot(page, "admin-boards-1366");
    await checkWidth(page);
    await page.setViewportSize({ width: 320, height: 770 });
    await checkWidth(page);
    await screenshot(page, "admin-boards-320");
    await user.reload();
    await user.getByRole("link", { name: "校园生活", exact: true }).waitFor();
    assert.equal(await user.getByRole("link", { name, exact: true }).count(), 0);
    assert.deepEqual(errors, []);
  } finally { await page.context().close(); }
});

test("手机版主管理与后台审核员分开授权，撤权后旧会话权限失效", async () => {
  const { page, errors } = await open(390, "roles");
  try {
    await login(page, site.admin);
    await button(page, "添加授权").click();
    await page.getByLabel("普通用户账号").fill(site.reader.login);
    await page.getByLabel("授权版块").selectOption(site.board);
    await checkWidth(page);
    await button(page, "确认授权").click();
    const granted = row(page, site.reader.name);
    await granted.getByText("已授权").waitFor();
    await granted.getByRole("button", { name: "撤销" }).click();
    await button(page, "确认撤销").click();
    await granted.getByText("已撤销").waitFor();
    await granted.getByRole("button", { name: "重新授权" }).click();
    await button(page, "确认授权").click();
    await granted.getByText("已授权").waitFor();
    await button(page, "新建后台账号").click();
    const reviewer = { name: "学院审核员", login: "reviewer", password: randomUUID() };
    await page.getByLabel("后台账号", { exact: true }).fill(reviewer.login);
    await page.getByLabel("昵称").fill(reviewer.name);
    await page.getByLabel("初始密码").fill(reviewer.password);
    await page.getByLabel("确认密码").fill(reviewer.password);
    await button(page, "创建账号").click();
    await page.getByRole("heading", { name: "授予版块权限" }).waitFor();
    assert.equal(await page.getByRole("combobox", { name: "角色", exact: true }).inputValue(), "reviewer");
    await page.getByLabel("授权版块").selectOption(site.board);
    await button(page, "确认授权").click();
    await row(page, reviewer.name).getByText("已授权").waitFor();
    await page.getByText(site.admin.name, { exact: true }).waitFor();
    await checkWidth(page);
    await screenshot(page, "admin-roles-390");
    const account = await browser.newPage();
    try {
      await account.goto(site.root + "/admin/roles");
      await login(account, reviewer);
      await account.getByText(/已获 1 个版块/).waitFor();
      assert.equal(await account.getByRole("link", { name: "角色授权" }).count(), 0);
      assert.equal(await account.getByRole("link", { name: "原件与容量" }).count(), 0);
      assert.equal(await account.getByRole("searchbox", { name: "搜索管理功能" }).count(), 0);
      for (const name of ["管理插件", "AI 模型", "个人 API"]) {
        assert.equal(await account.getByRole("link", { name }).count(), 0);
      }
      assert.equal((await account.request.get(site.root + "/api/admin/assets")).status(), 403);
      await row(page, reviewer.name).getByRole("button", { name: "撤销" }).click();
      await button(page, "确认撤销").click();
      await row(page, reviewer.name).getByText("已撤销").waitFor();
      await button(account, "刷新权限").click();
      await account.getByText(/尚未分配版块/).waitFor();
    } finally { await account.close(); }
    await page.getByRole("link", { name: "原件与容量" }).click();
    await page.getByText("暂无已保存的对账记录。").waitFor();
    await button(page, "刷新汇总").click();
    await page.getByRole("region", { name: "当前用量" }).waitFor();
    await checkWidth(page);
    await screenshot(page, "admin-assets-390");
    await page.getByRole("link", { name: "数据架构" }).click();
    const history = page.locator("details").filter({ hasText: "迁移历史" });
    await history.locator("summary").click();
    await history.getByText("000036_admin_models.sql", { exact: true }).waitFor();
    await checkWidth(page);
    await history.locator("summary").click();
    await page.getByLabel("所属模式").selectOption("identity");
    await page.getByLabel("搜索数据表").fill("role_bindings");
    await page.locator("summary").filter({ hasText: "identity.role_bindings" }).click();
    await page.getByText("identity.accounts.id", { exact: false }).first().waitFor();
    await checkWidth(page);
    const [download] = await Promise.all([page.waitForEvent("download"), button(page, "导出全部 JSON").click()]);
    assert.equal(download.suggestedFilename(), "campusos-modular-catalog.json");
    assert.equal(await download.failure(), null);
    await page.reload();
    await page.getByRole("heading", { name: "数据架构" }).waitFor();
    assert.deepEqual(errors, []);
  } finally { await page.context().close(); }
});
