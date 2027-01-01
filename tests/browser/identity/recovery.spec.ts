import { strict as assert } from "node:assert";
import { randomBytes } from "node:crypto";
import { test } from "node:test";
import { checkWidth, launch, login, logout, screenshot, site } from "../helpers.ts";

async function nextLetter() {
  assert.match(site.mailbox, /^http:\/\/127\.0\.0\.1:\d+\/fixture\//);
  const response = await fetch(site.mailbox);
  assert.equal(response.status, 200);
  const code = await response.text();
  assert.equal(code.length, 43);
  return code;
}

test("绑定邮箱、找回普通账号、验证投递记录和解绑", async () => {
  const browser = await launch();
  try {
    const page = await browser.newPage({ viewport: { width: 390, height: 900 }, locale: "zh-CN" });
    const admin = await browser.newPage({ viewport: { width: 320, height: 800 }, locale: "zh-CN" });
    page.setDefaultTimeout(8_000);
    admin.setDefaultTimeout(8_000);
    const errors: string[] = [];
    page.on("pageerror", e => errors.push(e.message));
    admin.on("pageerror", e => errors.push(e.message));
    const button = (name: string) => page.getByRole("button", { name, exact: true });
    const address = "reader@example.test";
    const current = page.getByLabel("当前密码", { exact: true });
    await page.goto(site.root);
    await login(page, site.reader);
    await button("我的菜单").click();
    await page.getByRole("link", { name: "账号安全" }).click();
    await page.getByLabel("邮箱地址").fill(address);
    await current.fill(site.reader.password);
    await button("发送验证邮件").click();
    await page.getByText("验证邮件已排队", { exact: false }).waitFor();
    const check = await nextLetter();
    await page.getByLabel("邮件验证码").fill(check);
    await button("确认验证").click();
    await page.getByText("r***@example.test", { exact: true }).waitFor();
    await checkWidth(page);
    await screenshot(page, "recovery-contact-390");
    await logout(page);
    await button("忘记密码").click();
    const dialog = page.getByRole("dialog");
    await dialog.getByLabel("社区账号").fill(site.reader.login);
    await button("发送找回邮件").click();
    await dialog.getByLabel("邮件验证码").waitFor();
    const reset = await nextLetter();
    await page.setViewportSize({ width: 320, height: 800 });
    await checkWidth(page);
    await screenshot(page, "recovery-reset-320", false);
    await dialog.getByLabel("邮件验证码").fill(reset);
    const password = randomBytes(20).toString("base64url");
    await dialog.getByLabel("新密码", { exact: true }).fill(password);
    await dialog.getByLabel("确认新密码").fill("mismatch");
    await button("确认重置").click();
    await dialog.getByText("两次输入的密码不一致。").waitFor();
    await dialog.getByLabel("确认新密码").fill(password);
    await button("确认重置").click();
    await page.getByText("密码已更新", { exact: false }).waitFor();
    assert.equal(await page.getByLabel("密码", { exact: true }).inputValue(), "");
    await login(page, { ...site.reader, password });
    await page.getByText("r***@example.test").waitFor();
    await button("移除邮箱").click();
    await current.fill(password);
    await button("确认移除").click();
    await page.getByText("尚未绑定").waitFor();
    await checkWidth(page);
    await admin.goto(site.root + "/admin/");
    await login(admin, site.admin);
    await admin.getByRole("link", { name: "外部连接" }).click();
    await admin.getByRole("button", { name: "验证邮件" }).click();
    const accepted = admin.getByText("网关已接收", { exact: true });
    await accepted.first().waitFor();
    assert.equal(await accepted.count(), 2);
    await checkWidth(admin);
    const browserData = await page.evaluate(() => JSON.stringify([localStorage, sessionStorage, location.href]));
    const history = await admin.locator("main").innerText();
    for (const text of [address, password, reset, check]) {
      assert.ok(!browserData.includes(text) && !history.includes(text), "sensitive value visible in storage or history");
    }
    assert.deepEqual(errors, []);
  } finally { await browser.close(); }
});
