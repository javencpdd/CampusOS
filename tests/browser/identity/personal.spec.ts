import { strict as assert } from "node:assert";
import { randomUUID } from "node:crypto";
import { test } from "node:test";
import type { Locator, Page } from "playwright-core";
import { launch, login, site, checkWidth, screenshot } from "../helpers.ts";
import { audit } from "../visual/audit.ts";

async function inspect(page: Page, name: string, width: number, reveal?: Locator) {
  await page.setViewportSize({ width, height: width < 500 ? 850 : 1000 });
  await checkWidth(page);
  assert.ok(await page.locator("dialog[open]").evaluateAll(ds => ds.every(d => d.scrollWidth === d.clientWidth)));
  assert.deepEqual((await audit(page)).errors, []);
  await reveal?.scrollIntoViewIfNeeded();
  await screenshot(page, "devices-" + name + "-" + width, !await page.locator("dialog[open]").count());
}
async function exchange(secret: string, expected: number) {
  const empty = { ids: [], all: false };
  const response = await fetch(site.root + "/api/personal/v1/tokens", {
    method: "POST",
    headers: { Authorization: "Bearer " + secret, "Content-Type": "application/json" },
    body: JSON.stringify({
      commandId: randomUUID(), grantId: randomUUID(), scopes: ["posts.campus.read"],
      resources: { boards: { ...empty, ids: [site.board] }, documents: empty, files: empty,
        createFiles: false, createPosts: false, createDocuments: false },
    }),
  });
  assert.equal(response.status, expected);
  await response.body?.cancel();
}

test("个人密钥一次性显示、收窄范围、轮换、紧急撤销与关闭", async () => {
  const browser = await launch();
  try {
    const w = await browser.newPage({ viewport: { width: 390, height: 850 }, locale: "zh-CN" });
    const a = await browser.newPage({ viewport: { width: 1366, height: 920 }, locale: "zh-CN" });
    const errors: string[] = [];
    for (const page of [w, a]) {
      page.setDefaultTimeout(9500);
      page.on("pageerror", e => errors.push(e.name));
    }
    const admin = (name: string) => a.getByRole("button", { name, exact: true });
    const web = (name: string) => w.getByRole("button", { name, exact: true });
    const enabled = a.getByLabel("开放个人 API", { exact: true });
    let suffix = "";
    const show = async () => {
      const field = w.getByLabel("个人密钥", { exact: true });
      const secret = await field.inputValue();
      assert.ok(secret.startsWith("cosd1_"));
      const hint = await w.locator("dialog .secret strong").innerText();
      assert.match(hint, /图书馆笔记本 ···[a-f0-9]{6}$/);
      suffix = hint.slice(-6);
      await w.keyboard.press("Escape");
      await field.waitFor({ state: "detached" });
      await web("刷新").waitFor();
      assert.equal(await w.evaluate(value => [location.href, document.documentElement.outerHTML,
        JSON.stringify(localStorage), JSON.stringify(sessionStorage), document.cookie].some(x => x.includes(value)), secret), false);
      return secret;
    };
    await w.goto(site.root);
    await login(w, site.reader);
    await web("我的菜单").click();
    await w.getByRole("link", { name: "账号安全" }).click();
    await w.getByRole("link", { name: "已授权设备" }).click();
    await w.getByText("本站已关闭个人 API", { exact: false }).waitFor();
    await a.goto(site.root + "/admin/personal-access");
    await login(a, site.admin);
    await enabled.check();
    await admin("保存策略").click();
    await a.getByRole("heading", { name: "已开放" }).waitFor();
    await inspect(a, "policy", 1366);
    for (let index = 1; index <= 6; index++) {
      const created = await a.request.post(site.root + "/api/admin/boards", {
        data: { commandId: randomUUID(), name: "设备测试版块" + index },
      });
      assert.equal(created.status(), 201);
      await created.dispose();
    }
    await web("刷新").click();

    async function create(first: boolean) {
      await web("添加设备").click();
      await w.getByLabel("设备名称").fill("图书馆笔记本");
      assert.equal(await w.locator("dialog input:checked").count(), 0);
      await w.getByLabel("读取校园帖子").check();
      await w.getByLabel("全部版块", { exact: false }).check();
      if (first) {
        await w.getByLabel("修改文档与上传版本").check();
        await w.getByLabel("允许新建文档").check();
        await w.getByLabel("修改文档与上传版本").uncheck();
        const preset = w.getByLabel("按用途选择权限");
        await preset.selectOption({ label: "编辑已有文档" });
        assert.equal(await w.locator("dialog input:checked").count(), 3);
        assert.equal(await w.getByLabel("允许新建文档").isChecked(), false);
        assert.equal(await w.getByLabel("全部文档", { exact: false }).isChecked(), false);
        await w.getByLabel("全部原件", { exact: false }).check();
        await preset.selectOption({ label: "按标签或关键词找帖" });
        assert.equal(await w.locator("dialog input:checked").count(), 1);
        assert.equal(await w.getByLabel("全部版块", { exact: false }).isChecked(), false);
        const search = w.getByLabel("筛选已加载的版块");
        await search.fill("校园");
        await w.getByLabel("校园生活", { exact: true }).check();
        await search.fill("设备测试版块");
        assert.equal(await w.getByLabel("校园生活", { exact: true }).count(), 0);
        assert.equal(await w.locator("dialog .summary p").innerText(), "读取校园帖子、版块 × 1");
        await inspect(w, "board", 390, w.locator("dialog .summary"));
        await search.fill("");
        assert.equal(await w.getByLabel("校园生活", { exact: true }).isChecked(), true);
        await w.getByLabel("全部版块", { exact: false }).check();
        assert.equal(await w.locator("dialog .summary p").innerText(), "读取校园帖子、全部版块（含以后新增）");
        await inspect(w, "grant", 320, web("签发密钥"));
      }
      await w.getByLabel("当前密码").fill(site.reader.password);
      await web("签发密钥").click();
      return await show();
    }
    const first = await create(true);
    await exchange(first, 201);
    await inspect(w, "list", 390);
    const beforeRotate = suffix;
    await web("撤销设备").click();
    await w.getByRole("dialog").getByText("图书馆笔记本 ···" + suffix, { exact: true }).waitFor();
    await w.getByRole("dialog").getByText(/当前授权.*读取校园帖子/).waitFor();
    await web("取消").click();
    await exchange(first, 201);
    await web("轮换密钥").click();
    await w.getByRole("dialog").getByText("图书馆笔记本 ···" + suffix, { exact: false }).waitFor();
    assert.equal(await w.locator("dialog .summary p").innerText(), "读取校园帖子、全部版块（含以后新增）");
    await w.getByLabel("当前密码").fill(site.reader.password);
    await web("确认轮换").click();
    const rotated = await show();
    assert.ok(rotated !== first && suffix === beforeRotate);
    await exchange(first, 401);
    await exchange(rotated, 201);
    await w.locator("summary").filter({ hasText: "无法登录设备" }).click();
    const id = await w.locator("details code").innerText();
    await admin("紧急撤销").click();
    await a.getByLabel("成员编号").fill(id);
    await a.getByLabel("处置原因").selectOption("lost-device");
    await inspect(a, "emergency", 320);
    await a.getByLabel("当前后台密码").fill(site.admin.password);
    await admin("撤销全部设备").click();
    await a.getByText("已撤销该成员的全部设备。").waitFor();
    await exchange(rotated, 401);
    await w.setViewportSize({ width: 1920, height: 1080 });
    const last = await create(false);
    await inspect(w, "list", 1920);
    await admin("刷新").click();
    await enabled.uncheck();
    await admin("保存策略").click();
    await a.getByText("全站现有的 1 台", { exact: false }).waitFor();
    await inspect(a, "close", 390);
    await admin("确认关闭").click();
    await a.getByRole("heading", { name: "已关闭" }).waitFor();
    await enabled.check();
    await admin("保存策略").click();
    await a.getByRole("heading", { name: "已开放" }).waitFor();
    await exchange(last, 401);
    await web("刷新").click();
    await web("撤销所有设备").click();
    await web("确认撤销").click();
    await w.getByText("已撤销所有设备。").waitFor();
    assert.deepEqual(errors, []);
  } finally { await browser.close(); }
});
