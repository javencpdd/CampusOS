import { strict as assert } from "node:assert";
import { test } from "node:test";
import { checkWidth, launch, login, screenshot, site } from "../helpers.ts";

test("管理台跨设备导航、筛选后批量启停、逐项重试与保留冲突", async () => {
  const browser = await launch();
  try {
    const page = await browser.newPage({ viewport: { width: 1366, height: 910 }, locale: "zh-CN" });
    page.setDefaultTimeout(8_000);
    const errors: string[] = [];
    page.on("pageerror", error => errors.push(error.message));
    const button = (name: string) => page.getByRole("button", { name, exact: true });
    await page.goto(site.root + "/admin/boards");
    await login(page, site.admin);
    const find = page.getByRole("searchbox", { name: "搜索管理功能" });
    const nav = page.getByRole("navigation", { name: "管理菜单" });
    await find.fill("ＡＩ模型 服务商");
    await nav.getByRole("link", { name: "AI 模型" }).waitFor();
    await find.press("Enter");
    await page.getByRole("heading", { name: "AI 模型", exact: true }).waitFor();
    assert.equal(await find.inputValue(), "");
    await page.setViewportSize({ width: 879, height: 870 });
    await find.fill("不存在的页面");
    await nav.getByText("未找到匹配的管理功能。").waitFor();
    await find.press("Escape");
    assert.equal(await find.inputValue(), "");
    await find.fill("扩展");
    await find.press("ArrowDown");
    assert.equal(await nav.getByRole("link", { name: "管理插件" }).evaluate(el => document.activeElement === el), true);
    await page.keyboard.press("Enter");
    await page.getByRole("heading", { name: "管理插件", exact: true }).waitFor();
    await nav.getByRole("link", { name: "版块管理" }).click();
    const search = page.getByLabel("搜索版块");
    const all = page.getByLabel("全选当前结果");
    for (const name of ["学部交流", "学部答疑"]) {
      await button("新建版块").click();
      await page.getByLabel("版块名称").fill(name);
      await button("创建版块").click();
      await button("查看详情 " + name).waitFor();
    }
    for (const width of [1366, 1021, 879, 701, 700, 390, 320]) {
      await page.setViewportSize({ width, height: 870 });
      await page.locator("[data-workspace=" + (width > 1020 ? "sidebar" : width > 700 ? "rail" : "drawer") + "]").waitFor();
      await checkWidth(page);
      if ([1366,879,320].includes(width)) await screenshot(page, "admin-workspace-" + width);
    }
    await button("查看详情 学部交流").click();
    await page.getByRole("dialog", { name: "版块详情" }).waitFor();
    await page.keyboard.press("Escape");
    await all.check();
    await search.fill("学部");
    assert.equal(await all.isChecked(), false);
    await all.check();
    await button("批量停用").click();
    await button("取消").click();
    const requests: { name: string; commandId: string }[] = [];
    await page.route("**/api/admin/boards/*", async route => {
      const req = route.request();
      if (req.method() !== "PUT") return route.continue();
      requests.push(req.postDataJSON());
      if (requests.length === 1) {
        const response = await route.fetch();
        assert.ok(response.ok());
        await response.dispose();
        return route.abort("failed");
      }
      if (requests.length === 4) return route.fulfill({ status: 409, json: { code: "conflict" } });
      await route.continue();
    });
    await button("批量停用").click();
    await button("确认停用").click();
    await button("重试未确认项").waitFor();
    await screenshot(page, "admin-batch-320");
    await checkWidth(page);
    await button("重试未确认项").click();
    await page.getByText("已确认停用 2 / 2 个版块。", { exact: true }).waitFor();
    assert.equal(requests.length, 3);
    assert.deepEqual(requests[0], requests[2]);
    assert.notEqual(requests[0].name, requests[1].name);
    assert.equal(requests.some(r => r.name === "校园生活"), false);
    await all.check();
    await button("批量启用").click();
    await button("确认启用").click();
    await page.getByText("版块已变化，请刷新后重新选择。").waitFor();
    await button("关闭并刷新").click();
    await page.getByRole("listitem").filter({ hasText: "已启用" }).waitFor();
    await page.getByRole("listitem").filter({ hasText: "已停用" }).waitFor();
    await button("功能菜单").click();
    const menu = page.getByRole("dialog", { name: "功能菜单" });
    await menu.getByLabel("搜索管理功能").fill("服务商");
    await menu.getByRole("link", { name: "AI 模型" }).waitFor();
    await page.keyboard.press("Escape");
    assert.equal(await menu.getByLabel("搜索管理功能").inputValue(), "");
    await menu.getByLabel("搜索管理功能").fill("授权");
    assert.equal(await menu.getByRole("link").count(), 2);
    await menu.getByRole("link", { name: "个人 API" }).waitFor();
    await menu.getByLabel("搜索管理功能").fill("角色授权");
    assert.equal(await menu.getByRole("link").count(), 1);
    await menu.getByRole("link", { name: "角色授权" }).click();
    await page.getByLabel("授权状态").selectOption("inactive");
    await page.getByText("没有符合条件的授权。").waitFor();
    await checkWidth(page);
    assert.deepEqual(errors, []);
  } finally { await browser.close(); }
});
