import { strict as assert } from "node:assert";
import { randomUUID } from "node:crypto";
import { after, before, test } from "node:test";
import type { Browser, Page } from "playwright-core";
import { checkWidth, launch, login, logout, screenshot, site } from "../helpers.ts";

let browser: Browser;
before(async () => { browser = await launch(); });
after(async () => { await browser?.close(); });

const title = "春日校园摄影散步";
async function open(width: number) {
  const page = await browser.newPage({ viewport: { width, height: width > 800 ? 940 : 820 }, locale: "zh-CN" });
  page.setDefaultTimeout(8_000);
  const errors: string[] = [];
  page.on("pageerror", e => errors.push(e.message));
  page.on("console", e => {
    if (e.type() === "error" && !e.text().includes("Failed to load resource")) errors.push(e.text());
  });
  await page.goto(site.root);
  await login(page, site.author);
  await list(page);
  return { page, errors };
}

async function list(page: Page) {
  await page.getByRole("region", { name: "帖子列表" }).waitFor();
  await checkWidth(page);
}

async function compose(page: Page, heading: string) {
  await page.getByRole("link", { name: "发布帖子" }).click();
  await page.getByLabel("标题", { exact: true }).fill(heading);
  await page.getByLabel("正文", { exact: true }).fill("周末带上相机，在图书馆门前集合。\n欢迎一起记录校园里的春天。");
  assert.equal(await page.getByLabel("可见范围").inputValue(), "members");
  await checkWidth(page);
}

test("已落库的发布请求丢失响应，重试后只出现一条帖子", async () => {
  const { page, errors } = await open(1366);
  try {
    await compose(page, title);
    await screenshot(page, "compose-1366");
    const keys: string[] = [];
    let firstStatus = 0;
    await page.route("**/api/threads", async route => {
      if (route.request().method() !== "POST") return route.continue();
      keys.push(route.request().postDataJSON().commandId);
      if (keys.length !== 1) return route.continue();
      const response = await route.fetch();
      firstStatus = response.status();
      await response.dispose();
      await route.abort("failed");
    });
    const submit = page.getByRole("button", { name: "确认发布" });
    await submit.click();
    await page.getByText(/尚未确认发布结果/).waitFor();
    assert.equal(firstStatus, 201);
    assert.equal(await page.getByLabel("标题", { exact: true }).inputValue(), title);
    await submit.click();
    await page.getByRole("heading", { name: title }).waitFor();
    assert.equal(keys.length, 2);
    assert.ok(keys[0] && keys[0] === keys[1]);
    const detail = page.url();
    await page.getByRole("link", { name: "校园社区", exact: true }).click();
    await list(page);
    assert.equal(await page.getByRole("heading", { name: title }).count(), 1);
    await page.getByRole("link", { name: "校园生活", exact: true }).click();
    await list(page);
    assert.match(page.url(), /boardId=/);
    await screenshot(page, "community-1366");
    await page.getByRole("link", { name: title }).click();
    assert.equal(page.url(), detail);
    await logout(page);
    await login(page, site.reader);
    await page.getByRole("heading", { name: title }).waitFor();
    assert.deepEqual(errors, []);
  } finally { await page.close(); }
});

for (const width of [390, 320]) {
  test("手机版块筛选、仅自己可见和草稿换号 " + width, async () => {
    const { page, errors } = await open(width);
    try {
      await page.getByLabel("选择版块").selectOption({ label: "校园生活" });
      await list(page);
      await screenshot(page, "community-" + width);
      const privateTitle = "仅自己可见的摄影计划 " + width;
      await compose(page, privateTitle);
      await page.getByLabel("可见范围").selectOption("owner");
      await screenshot(page, "compose-" + width);
      await page.getByRole("link", { name: "校园社区", exact: true }).click();
      await page.getByRole("link", { name: "继续写帖" }).click();
      assert.equal(await page.getByLabel("标题", { exact: true }).inputValue(), privateTitle);
      await page.getByRole("button", { name: "确认发布" }).click();
      await page.getByRole("heading", { name: privateTitle }).waitFor();
      const href = page.url();
      await page.getByRole("link", { name: "校园社区", exact: true }).click();
      await list(page);
      assert.equal(await page.getByText(privateTitle).count(), 0);
      await page.getByRole("link", { name: "我的帖子" }).click();
      await page.getByRole("link", { name: privateTitle }).waitFor();
      await checkWidth(page);
      await screenshot(page, "my-threads-" + width);
      await compose(page, "不能给下个账号看的草稿");
      await logout(page);
      await login(page, site.reader);
      assert.equal(await page.getByLabel("标题", { exact: true }).inputValue(), "");
      await page.goto(href);
      await page.getByText("无法查看这篇帖子", { exact: true }).waitFor();
      assert(!(await page.locator("body").innerText()).includes(privateTitle));
      assert.deepEqual(errors, []);
    } finally { await page.close(); }
  });
}

test("真实分页、上一页、切换筛选与失效游标", async () => {
  const { page, errors } = await open(390);
  try {
    const boards = await (await page.request.get(site.root + "/api/boards")).json();
    for (let i = 0; i < 22; i++) {
      const res = await page.request.post(site.root + "/api/threads", {
        data: {
          commandId: randomUUID(), boardId: boards.items[0].id, visibility: "members",
          title: "本周读书分享 " + i, body: "一起读书。" + "很长的行".repeat(90),
        },
      });
      assert.equal(res.status(), 201);
      await res.dispose();
    }
    await page.getByRole("button", { name: "刷新列表" }).click();
    await page.getByRole("link", { name: "本周读书分享 21", exact: true }).waitFor();
    assert.equal(await page.getByRole("article").count(), 20);
    await page.getByRole("link", { name: "下一页" }).click();
    await page.getByRole("link", { name: "本周读书分享 1", exact: true }).waitFor();
    assert.match(page.url(), /cursor=/);
    await page.getByRole("button", { name: "上一页" }).click();
    await page.getByRole("link", { name: "本周读书分享 21", exact: true }).waitFor();
    await page.getByRole("link", { name: "下一页" }).click();
    await page.getByRole("button", { name: "上一页" }).waitFor();
    await page.getByRole("link", { name: "我的帖子" }).click();
    await page.getByRole("link", { name: "本周读书分享 21", exact: true }).waitFor();
    assert(!page.url().includes("cursor="));
    await page.goto(site.root + "/?cursor=bad");
    await page.getByRole("heading", { name: "无法打开这个列表" }).waitFor();
    await page.getByRole("link", { name: "查看全部版块" }).click();
    await list(page);
    await checkWidth(page);
    assert.deepEqual(errors, []);
  } finally { await page.close(); }
});
