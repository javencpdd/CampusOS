import { strict as assert } from "node:assert";
import { test } from "node:test";
import { checkWidth, launch, login, screenshot, site } from "../helpers.ts";

test("跨设备导航切换不重读帖子或丢失编辑，键盘关闭菜单和清空确认", async () => {
  const browser = await launch();
  try {
    const page = await browser.newPage({ viewport: { width: 1440, height: 920 }, locale: "zh-CN" });
    page.setDefaultTimeout(8000);
    const errors: string[] = [];
    page.on("pageerror", e => errors.push(e.message));
    let reads = 0;
    page.on("request", req => { if (new URL(req.url()).pathname === "/api/threads") reads++; });
    await page.goto(site.root);
    await login(page, site.author);
    const list = page.getByRole("region", { name: "帖子列表" });
    await list.waitFor();
    const nav = page.getByRole("navigation", { name: "常用功能" });
    for (const width of [1440, 1021, 960, 768, 701, 700, 390, 320]) {
      await page.setViewportSize({ width, height: 880 });
      await page.locator(width <= 700 ? ".primary-nav.dock" : ".primary-nav:not(.dock)").waitFor();
      await list.getByRole("link", { name: "周末校园旧书交换会" }).waitFor();
      await checkWidth(page);
      if (width === 1440 || width === 768 || width === 320) await screenshot(page, "web-navigation-" + width);
    }
    assert.equal(reads, 1);
    await page.getByRole("button", { name: "我的菜单" }).click();
    await page.getByRole("dialog", { name: "个人中心" }).waitFor();
    await screenshot(page, "web-drawer-320");
    await page.keyboard.press("Escape");
    await page.getByRole("dialog").waitFor({ state: "hidden" });
    await nav.getByRole("link", { name: "快速发布" }).click();
    const body = page.getByLabel("正文", { exact: true });
    await body.fill("准备周末活动。");
    await nav.waitFor({ state: "hidden" });
    await page.setViewportSize({ width: 1366, height: 880 });
    await page.getByRole("button", { name: "清空草稿" }).click();
    await page.getByRole("button", { name: "保留草稿" }).click();
    assert.equal(await body.inputValue(), "准备周末活动。");
    await page.getByRole("button", { name: "清空草稿" }).click();
    await page.getByRole("button", { name: "确认清空" }).click();
    assert.equal(await body.inputValue(), "");
    assert.deepEqual(errors, []);
  } finally { await browser.close(); }
});
