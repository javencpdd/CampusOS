import { strict as assert } from "node:assert";
import { test } from "node:test";
import { checkWidth, launch, login, screenshot, site } from "../helpers.ts";

test("管理员发布主题、设置站点默认、停用与恢复", async () => {
  const browser = await launch();
  try {
    const errors: string[] = [];
    const page = await browser.newPage({ viewport: { width: 1366, height: 880 }, locale: "zh-CN" });
    const web = await browser.newPage({ viewport: { width: 320, height: 850 }, locale: "zh-CN" });
    for (const view of [page, web]) {
      view.setDefaultTimeout(8_000);
      view.on("pageerror", err => errors.push(err.message));
      view.on("console", msg => {
        if (msg.type() === "error" && !msg.text().includes("Failed to load resource")) errors.push(msg.text());
      });
    }
    const btn = (name: string) => page.getByRole("button", { name, exact: true });
    await page.goto(site.root + "/admin/");
    await login(page, site.admin);
    await page.getByRole("link", { name: "站点外观" }).click();
    await btn("新建主题").click();
    await page.getByLabel("主题名称").fill("青山");
    await page.getByLabel("主色", { exact: true }).fill("#ffffff");
    await page.getByRole("alert").filter({ hasText: "颜色过浅" }).waitFor();
    assert.ok(await btn("发布主题").isDisabled());
    await btn("选用 #6e3f80").click();
    await page.getByLabel("圆角").selectOption("compact");
    await btn("发布主题").click();
    await page.getByText("已发布主题").waitFor();
    const brand = "理工大学校园交流与学习社区";
    await page.getByLabel("站点名称").fill(brand);
    await page.getByLabel("默认主题").selectOption({ label: "青山" });
    await btn("保存外观").click();
    await page.getByText("已保存", { exact: false }).waitFor();
    await screenshot(page, "admin-appearance-1366");
    await web.goto(site.root);
    await web.getByRole("link", { name: brand + " 首页" }).waitFor();
    await login(web, site.reader);
    await web.getByRole("region", { name: "帖子列表" }).waitFor();
    const color = () => web.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue("--brand").trim());
    assert.equal(await color(), "#6e3f80");
    await checkWidth(web);
    await screenshot(web, "theme-320");
    await page.setViewportSize({ width: 320, height: 850 });
    await btn("停用").click();
    await checkWidth(page);
    await screenshot(page, "admin-appearance-320");
    await btn("确认停用").click();
    await btn("重新启用").waitFor();
    await web.reload();
    await web.getByRole("link", { name: brand + " 首页" }).waitFor();
    assert.equal(await color(), "#124d43");
    await btn("重新启用").click();
    await btn("停用").waitFor();
    await web.reload();
    await web.getByRole("link", { name: brand + " 首页" }).waitFor();
    assert.equal(await color(), "#6e3f80");
    assert.deepEqual(errors, []);
  } finally { await browser.close(); }
});
