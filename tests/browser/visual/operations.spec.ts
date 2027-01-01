import { strict as assert } from "node:assert";
import { mkdir, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { test } from "node:test";
import type { Page } from "playwright-core";
import { checkWidth, launch, login, screenshot, site } from "../helpers.ts";
import { audit } from "./audit.ts";

test("双端登录、写作、阅读、主页装扮、目录、编辑与发布检查", async () => {
  const browser = await launch();
  const checks: Array<{ key: string; name: string } & Awaited<ReturnType<typeof audit>>> = [];
  const errors: string[] = [];
  try {
    const admin = await browser.newPage({ viewport: { width: 1500, height: 1020 }, locale: "zh-CN", reducedMotion: "reduce" });
    const web = await browser.newPage({ viewport: { width: 390, height: 844 }, locale: "zh-CN", reducedMotion: "reduce" });
    for (const page of [admin, web]) {
      page.setDefaultTimeout(8000);
      page.on("pageerror", e => errors.push(e.message));
    }
    async function inspect(page: Page, label: string, name: string) {
      const key = "visual-ui-" + label;
      await checkWidth(page);
      const report = await audit(page);
      assert.ok(report.passes > 0);
      assert.ok(report.review.every(item => item.rule === "color-contrast"), JSON.stringify(report.review));
      checks.push({ key, name, ...report });
      for (const issue of report.errors) errors.push(key + " " + JSON.stringify(issue));
      for (const item of report.review) console.log(key, item.rule, item.targets.slice(0, 4));
      await screenshot(page, key, false);
    }

    await web.goto(site.root + "/threads/" + site.shared);
    await web.getByRole("heading", { name: "登录 CampusOS" }).waitFor();
    await inspect(web, "sign-in", "成员登录");
    await login(web, site.reader);
    await web.getByLabel("回复帖子", { exact: true }).waitFor();
    await web.getByText("带上一本喜欢的书，和同学交换阅读。", { exact: false }).first().waitFor();
    await inspect(web, "reading", "阅读与讨论");
    await web.goto(site.root + "/threads/new");
    await web.getByLabel("标题", { exact: true }).waitFor();
    await web.getByLabel("显示模式", { exact: true }).selectOption("dark");
    await inspect(web, "compose", "发布帖子");
    const menu = web.getByRole("button", { name: "我的菜单" });
    await menu.focus();
    await web.keyboard.press("Enter");
    await web.getByRole("dialog", { name: "个人中心" }).waitFor();
    await inspect(web, "menu", "个人中心");
    await web.keyboard.press("Escape");
    await web.getByRole("dialog").waitFor({ state: "hidden" });
    assert.ok(await menu.evaluate(e => document.activeElement === e), "menu must return focus");
    await web.goto(site.root + "/space");
    await web.getByRole("button", { name: "主页装扮" }).click();
    await web.getByLabel("主页留言").waitFor();
    await inspect(web, "decorate", "个人主页装扮");

    await admin.goto(site.root + "/admin/appearance");
    await admin.getByRole("heading", { name: "管理台登录" }).waitFor();
    await inspect(admin, "admin-login", "管理台登录");
    await login(admin, site.admin);
    const button = (name: string) => admin.getByRole("button", { name, exact: true });
    await button("导入风格包").waitFor();
    await inspect(admin, "directory", "风格包目录");
    await button("导入风格包").click();
    await admin.getByLabel("风格包内容").waitFor();
    await inspect(admin, "import", "导入校验");
    await admin.keyboard.press("Escape");
    await button("官方风格").click();
    const sample = admin.getByRole("article", { name: "春日校园" });
    await sample.waitFor();
    await inspect(admin, "library", "官方风格库");
    await sample.getByRole("button", { name: "用作模板" }).click();
    await admin.getByLabel("风格名称").fill("校园活动周");
    await admin.getByLabel("包标识").fill("activity-week");
    await inspect(admin, "metadata", "风格编辑器");
    await button("设计").click();
    await inspect(admin, "design", "配色与控件");
    await button("布局").click();
    await admin.getByLabel("桌面布局").selectOption("gallery");
    await admin.getByRole("combobox", { name: "帖子列表", exact: true }).selectOption("masonry");
    await admin.locator(".preview-frame .feed-entry.masonry").first().waitFor();
    await inspect(admin, "layout", "首页布局与排序");
    await button("图片").click();
    await inspect(admin, "images", "品牌与插画");
    await button("检查发布").click();
    const publish = admin.getByRole("dialog", { name: "发布检查" });
    await publish.getByRole("button", { name: "预览手机" }).click();
    await publish.getByLabel("预览模式").selectOption("both");
    await publish.locator("[data-mode=dark][data-pack=activity-week]").waitFor();
    await inspect(admin, "publish", "发布前深浅对照");

    for (const message of errors) console.error(message);
    assert.deepEqual(errors, []);
    const out = process.env.CAMPUSOS_SCREENSHOTS;
    if (out) {
      await mkdir(out, { recursive: true });
      await writeFile(join(out, "operations.json"), JSON.stringify(checks, null, 2) + "\n");
    }
  } finally { await browser.close(); }
});
