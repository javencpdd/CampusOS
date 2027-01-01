import { strict as assert } from "node:assert";
import { test } from "node:test";
import { checkWidth, launch, login, screenshot, site } from "../helpers.ts";

test("两端显示模式独立，支持键盘、系统切换及窄屏", async () => {
  const browser = await launch();
  try {
    const context = await browser.newContext({ colorScheme: "dark", reducedMotion: "reduce", viewport: { width: 320, height: 760 } });
    const page = await context.newPage();
    const admin = await context.newPage();
    const errors: string[] = [];
    for (const view of [page, admin]) {
      view.on("pageerror", e => errors.push(e.message));
      view.setDefaultTimeout(8000);
    }
    await page.goto(site.root);
    await page.getByRole("heading", { name: "登录 CampusOS" }).waitFor();
    await page.keyboard.press("Tab");
    await page.getByRole("link", { name: "跳到主要内容" }).waitFor();
    await page.keyboard.press("Enter");
    assert.equal(await page.evaluate(() => document.activeElement?.id), "main");
    const mode = page.getByLabel("显示模式", { exact: true });
    const isDark = () => page.evaluate(() => getComputedStyle(document.documentElement).colorScheme === "dark");
    assert.ok(await isDark());
    await page.emulateMedia({ colorScheme: "light" });
    await page.waitForFunction(() => document.documentElement.dataset.mode === "light");
    await mode.selectOption("dark");
    assert.ok(await isDark());
    await login(page, site.author);
    await page.getByRole("region", { name: "帖子列表" }).waitFor();
    await checkWidth(page);
    await screenshot(page, "display-web-dark-320");
    await admin.goto(site.root + "/admin/");
    await login(admin, site.admin);
    await admin.getByLabel("显示模式", { exact: true }).selectOption("light");
    await admin.getByRole("link", { name: "站点外观" }).click();
    await admin.getByRole("heading", { name: "站点外观" }).waitFor();
    await checkWidth(admin);
    assert.equal(await admin.locator("html").getAttribute("data-mode"), "light");
    await page.reload();
    await page.getByRole("region", { name: "帖子列表" }).waitFor();
    assert.ok(await isDark());
    await mode.selectOption("system");
    assert.ok(!await isDark());
    assert.deepEqual(errors, []);
  } finally { await browser.close(); }
});
