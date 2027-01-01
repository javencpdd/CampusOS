import { strict as assert } from "node:assert";
import { randomBytes, randomUUID } from "node:crypto";
import { after, before, test } from "node:test";
import type { Browser } from "playwright-core";
import { checkWidth, launch, login, logout, screenshot, site } from "../helpers.ts";

let browser: Browser;
before(async () => { browser = await launch(); });
after(async () => { await browser?.close(); });

for (const width of [1366, 320]) {
  test("注册、自动登录、发帖、重复注册与重新登录 " + width, async () => {
    const page = await browser.newPage({ viewport: { width, height: 900 }, locale: "zh-CN" });
    page.setDefaultTimeout(8_000);
    const errors: string[] = [];
    page.on("pageerror", e => errors.push(e.message));
    const person = { login: "fresh." + width, name: "新同学", password: randomBytes(18).toString("base64url") };
    try {
      await page.goto(site.root);
      const signUp = page.getByRole("button", { name: "注册账号", exact: true });
      const submit = page.getByRole("button", { name: "注册并登录", exact: true });
      const password = page.getByLabel("密码", { exact: true });
      const confirmation = page.getByLabel("确认密码");
      await signUp.click();
      await submit.waitFor();
      await checkWidth(page);
      await screenshot(page, "signup-" + width);
      await page.getByLabel("账号", { exact: true }).fill(person.login);
      await page.getByLabel("昵称").fill(person.name);
      await password.fill(person.password);
      await confirmation.fill("mismatch");
      await submit.click();
      await page.getByText("两次输入的密码不一致。").waitFor();
      await confirmation.fill(person.password);
      await submit.click();
      await page.getByRole("region", { name: "帖子列表" }).waitFor();
      await page.getByRole("link", { name: "我的帖子" }).click();
      await page.getByText("这里还没有你发布的帖子").waitFor();
      await page.getByRole("link", { name: "发布帖子" }).click();
      const title = "报道帖 " + randomUUID();
      await page.getByLabel("标题", { exact: true }).fill(title);
      await page.getByLabel("正文", { exact: true }).fill("第一次参加校园讨论，大家好。");
      await page.getByRole("button", { name: "确认发布" }).click();
      await page.getByRole("heading", { name: title }).waitFor();
      await checkWidth(page);
      await logout(page);
      await signUp.click();
      await page.getByLabel("账号", { exact: true }).fill(person.login.toUpperCase());
      await page.getByLabel("昵称").fill("另一位同学");
      await password.fill(person.password);
      await confirmation.fill(person.password);
      await submit.click();
      await page.getByText(/这个账号已经注册/).waitFor();
      assert.equal(await password.inputValue(), "");
      assert.equal(await confirmation.inputValue(), "");
      await page.getByRole("button", { name: "返回登录" }).click();
      await login(page, person);
      await page.getByRole("heading", { name: title }).waitFor();
      await page.getByText("我发布的").waitFor();
      assert.deepEqual(errors, []);
    } finally { await page.close(); }
  });
}

test("关闭注册时保留登录入口", async () => {
  const page = await browser.newPage();
  try {
    await page.route("**/api/registration", route => route.fulfill({ json: { open: false } }));
    await page.goto(site.root);
    await page.waitForLoadState("networkidle");
    assert.equal(await page.getByRole("button", { name: "注册账号" }).count(), 0);
    await login(page, site.reader);
  } finally { await page.close(); }
});
