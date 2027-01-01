import { strict as assert } from "node:assert";
import { randomUUID } from "node:crypto";
import { test } from "node:test";
import { checkWidth, launch, login, logout, screenshot, site } from "../helpers.ts";

test("个人主页默认私密、头像、主动分享、撤回与账号外观隔离", async () => {
  const browser = await launch();
  try {
    const page = await browser.newPage({ viewport: { width: 1366, height: 910 }, locale: "zh-CN" });
    const reader = await browser.newPage({ viewport: { width: 320, height: 800 }, locale: "zh-CN" });
    const errors: string[] = [];
    for (const p of [page, reader]) {
      p.setDefaultTimeout(8_000);
      p.on("pageerror", e => errors.push(e.message));
    }
    await page.goto(site.root + "/admin/");
    await login(page, site.admin);
    const created = await page.request.post(site.root + "/api/admin/appearance/themes", {
      data: { name: "墨蓝", accent: "#1a4190", corners: "compact", enabled: true, expectedRevision: 0, commandId: randomUUID() },
    });
    assert.equal(created.status(), 200);
    await page.goto(site.root);
    const btn = (name: string) => page.getByRole("button", { name, exact: true });
    const color = () => page.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue("--brand").trim());
    await login(page, site.author);
    await btn("我的菜单").click();
    await page.getByRole("link", { name: "我的主页", exact: true }).click();
    await page.getByText("仅自己可见").waitFor();
    await page.getByLabel("个人简介", { exact: true }).fill("物理系 · 天文社\n周六一起在操场看星星。");
    await page.getByLabel("个人主题", { exact: true }).selectOption({ label: "墨蓝" });
    await btn("选择头像").click();
    const data = await page.evaluate(() => {
      const canvas = document.createElement("canvas");
      canvas.width = canvas.height = 512;
      const c = canvas.getContext("2d")!;
      c.fillStyle = "#1d366b";
      c.fillRect(0, 0, 512, 512);
      c.fillStyle = "#f8d78e";
      c.beginPath(); c.arc(245, 235, 140, 0, 2 * Math.PI); c.fill();
      c.fillStyle = "#1d366b";
      c.beginPath(); c.arc(300, 178, 127, 0, 2 * Math.PI); c.fill();
      for (const [x,y] of [[148,80],[82,240],[328,145],[220,200],[400,300],[240,430]]) {
        c.fillStyle = "#e2eaff"; c.beginPath(); c.arc(x, y, 7, 0, 2 * Math.PI); c.fill();
      }
      return canvas.toDataURL().split(",")[1];
    });
    const file = page.getByLabel("选择本地文件");
    await file.setInputFiles({ name: "月亮.png", mimeType: "image/png", buffer: Buffer.from(data, "base64") });
    await btn("上传到文件库").click();
    await btn("添加").click();
    await btn("保存主页").click();
    await page.getByText("已保存个人主页").waitFor();
    await page.locator(".portrait img").waitFor();
    assert.equal(await color(), "#1a4190");
    await page.reload();
    await page.locator(".portrait img").waitFor();
    // Profile image and theme catalog are independent requests.
    await page.waitForFunction(() => getComputedStyle(document.documentElement).getPropertyValue("--brand").trim() === "#1a4190");
    assert.equal(await color(), "#1a4190");
    const me = await (await page.request.get(site.root + "/api/space")).json();
    const url = site.root + "/people/" + me.id;
    await reader.goto(url);
    await login(reader, site.reader);
    await reader.getByRole("heading", { name: "主页暂不可见" }).waitFor();
    const share = page.getByLabel("向校园成员展示主页");
    await share.check();
    await btn("保存主页").click();
    await page.getByRole("link", { name: "打开成员主页" }).waitFor();
    await page.locator(".portrait img").waitFor();
    await screenshot(page, "profile-1366");
    await reader.reload();
    await reader.getByText("物理系", { exact: false }).waitFor();
    await reader.locator(".portrait img").waitFor();
    assert.equal(await reader.locator(".portrait img").evaluate(el => (el as HTMLImageElement).naturalWidth), 256);
    await checkWidth(reader);
    await screenshot(reader, "member-320");
    const image = site.root + "/api/people/" + me.id + "/avatar?revision=" + (me.revision + 1);
    assert.equal((await reader.request.get(image)).status(), 200);
    await page.setViewportSize({ width: 320, height: 840 });
    await checkWidth(page);
    await screenshot(page, "profile-320");
    await share.uncheck();
    await btn("移除头像").click();
    await btn("保存主页").click();
    await page.getByText("仅自己可见").waitFor();
    assert.equal((await reader.request.get(image)).status(), 404);
    await reader.reload();
    await reader.getByRole("heading", { name: "主页暂不可见" }).waitFor();
    assert.equal(await reader.getByText(/物理系/).count(), 0);
    await logout(page);
    assert.equal(await color(), "#124d43");
    await login(page, site.reader);
    await page.getByText("仅自己可见").waitFor();
    assert.equal(await color(), "#124d43");
    assert.equal(await page.getByLabel("个人简介", { exact: true }).inputValue(), "");
    assert.deepEqual(errors, []);
  } finally { await browser.close(); }
});
