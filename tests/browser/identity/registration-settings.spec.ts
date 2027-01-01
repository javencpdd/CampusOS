import { strict as assert } from "node:assert";
import { test } from "node:test";
import { checkWidth, launch, login, screenshot, site } from "../helpers.ts";
import { audit } from "../visual/audit.ts";

test("默认验证邮箱，网关未配置时禁止注册，站点所有者可变更方式", async () => {
  const browser = await launch();
  try {
    const web = await browser.newPage({ viewport: { width: 1366, height: 900 }, locale: "zh-CN", colorScheme: "dark" });
    const admin = await browser.newPage({ viewport: { width: 1366, height: 900 }, locale: "zh-CN" });
    const errors: string[] = [];
    for (const page of [web, admin]) {
      page.setDefaultTimeout(10_000);
      page.on("pageerror", e => errors.push(e.message));
    }
    const blocked = web.getByText("暂时无法注册", { exact: true });
    const signup = web.getByRole("button", { name: "注册账号", exact: true });
    const check = web.getByRole("button", { name: "重新检查", exact: true });
    const choice = (name: string) => admin.getByRole("radio", { name, exact: true });
    const save = admin.getByRole("button", { name: "保存设置", exact: true });
    await web.goto(site.root);
    await blocked.waitFor();
    await web.getByText(/注册需要验证邮箱，邮件服务暂不可用/).waitFor();
    assert.equal(await signup.count(), 0);
    assert.equal(await web.getByLabel("昵称").count(), 0);
    await admin.goto(site.root + "/admin/");
    await login(admin, site.admin);
    await admin.getByRole("link", { name: "注册设置" }).click();
    await admin.getByText("邮件网关未配置", { exact: true }).waitFor();
    assert.ok(await choice("注册必须验证邮箱").isChecked());
    assert.ok(await save.isDisabled());
    for (const width of [1366, 320]) {
      for (const [page, name] of [[web, "unavailable"], [admin, "settings"]] as const) {
        await page.setViewportSize({ width, height: 900 });
        await checkWidth(page);
        assert.deepEqual((await audit(page)).errors, []);
        await screenshot(page, "registration-" + name + "-" + width);
      }
    }
    await admin.getByText("如何启用邮件服务", { exact: true }).click();
    await admin.getByText(/CAMPUSOS_MAIL_RELAY/).waitFor();
    await checkWidth(admin);
    await choice("允许免邮箱注册").check();
    await save.click();
    const confirm = admin.getByRole("dialog");
    await confirm.getByRole("button", { name: "取消" }).click();
    assert.ok(await choice("注册必须验证邮箱").isChecked());
    await choice("允许免邮箱注册").check();
    await save.click();
    await confirm.getByRole("button", { name: "确认免邮箱注册" }).click();
    await admin.getByText("注册已开放", { exact: true }).waitFor();
    await admin.reload();
    assert.ok(await choice("允许免邮箱注册").isChecked());
    await check.click();
    await signup.click();
    await web.getByLabel("昵称", { exact: true }).waitFor();
    assert.equal(await web.getByLabel("邮箱地址").count(), 0);
    await choice("注册必须验证邮箱").check();
    await save.click();
    await admin.getByText("暂时无法注册", { exact: true }).waitFor();
    // The form was opened before the owner restored email verification.
    await web.getByLabel("账号", { exact: true }).fill("outdated-registration");
    await web.getByLabel("昵称", { exact: true }).fill("过期表单");
    await web.getByLabel("密码", { exact: true }).fill(site.reader.password);
    await web.getByLabel("确认密码").fill(site.reader.password);
    await web.getByRole("button", { name: "注册并登录" }).click();
    await blocked.waitFor();
    assert.equal(await web.getByRole("button", { name: "注册并登录" }).count(), 0);
    await choice("暂停注册").check();
    await save.click();
    await admin.getByText("已暂停注册", { exact: true }).waitFor();
    await check.click();
    await web.getByText("本站已暂停注册", { exact: true }).waitFor();
    await login(web, site.reader);
    assert.deepEqual(errors, []);
  } finally { await browser.close(); }
});
