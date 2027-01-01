import { strict as assert } from "node:assert";
import { randomBytes } from "node:crypto";
import { test } from "node:test";
import { checkWidth, launch, screenshot, site } from "../helpers.ts";

test("使用邮箱验证码创建普通账号并自动绑定", async () => {
  const browser = await launch();
  try {
    const page = await browser.newPage({ viewport: { width: 320, height: 800 }, locale: "zh-CN" });
    page.setDefaultTimeout(12_000);
    await page.goto(site.root);
    const button = (name: string) => page.getByRole("button", { name, exact: true });
    await button("注册账号").click();
    await page.getByLabel("邮箱地址", { exact: true }).waitFor();
    await checkWidth(page);
    await screenshot(page, "registration-email-320");
    await page.setViewportSize({ width: 1366, height: 1000 });
    await checkWidth(page);
    await screenshot(page, "registration-email-1366");
    await page.setViewportSize({ width: 320, height: 800 });
    await page.getByLabel("账号", { exact: true }).fill("join-by-mail");
    await page.getByLabel("昵称", { exact: true }).fill("邮箱注册测试");
    await page.getByLabel("邮箱地址", { exact: true }).fill("reader@example.test");
    await button("发送验证码").click();
    await page.getByText("注册验证邮件已排队", { exact: false }).waitFor();
    const response = await fetch(site.mailbox);
    assert.equal(response.status, 200);
    const code = await response.text();
    assert.match(code, /^[a-zA-Z0-9_-]{43}$/);
    const password = randomBytes(20).toString("base64url");
    await page.getByLabel("密码", { exact: true }).fill(password);
    await page.getByLabel("确认密码", { exact: true }).fill(password);
    await page.getByLabel("邮箱验证码", { exact: true }).fill(code);
    await button("注册并登录").click();
    await button("我的菜单").click();
    await page.getByRole("link", { name: "账号安全" }).click();
    await page.getByText("r***@example.test", { exact: true }).waitFor();
    await checkWidth(page);
  } finally {
    await browser.close();
  }
});
