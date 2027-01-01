import { strict as assert } from "node:assert";
import { test } from "node:test";
import type { Page } from "playwright-core";
import { checkWidth, launch, login, screenshot, site } from "../helpers.ts";

const post = site.root + "/threads/" + site.shared;
const title = "周末校园旧书交换会";
const btn = (page: Page, name: string) => page.getByRole("button", { name, exact: true });
const link = (page: Page, name: string) => page.getByRole("link", { name, exact: true });

async function openInbox(page: Page) {
  await btn(page, "我的菜单").click();
  await link(page, "站内通知").click();
  await page.getByRole("heading", { name: "站内通知" }).waitFor();
}

async function waitForDelivery(page: Page, kind: string) {
  for (let attempt = 0; attempt < 40; attempt++) {
    const result = await page.request.get(site.root + "/api/notifications");
    assert.equal(result.status(), 200);
    const data = await result.json();
    if (data.items.some((item: { kind: string }) => item.kind === kind)) return;
    await new Promise(resolve => setTimeout(resolve, 150));
  }
  assert.fail("consumer did not deliver " + kind);
}

test("回复确认中断、点赞与撤销、站内提醒、已读、单条定位和回复举报", async () => {
  const browser = await launch();
  const errors: string[] = [];
  async function open(width: number) {
    const p = await browser.newPage({ viewport: { width, height: 850 }, locale: "zh-CN" });
    p.setDefaultTimeout(8_000);
    p.on("pageerror", e => errors.push(e.message));
    return p;
  }
  try {
    const reader = await open(320);
    const author = await open(1366);
    await reader.goto(post);
    await login(reader, site.reader);
    const body = "我可以带两本摄影书，方便交换吗？";
    const reply = reader.getByLabel("回复帖子", { exact: true });
    await reply.fill(body);
    const keys: string[] = [];
    let first = 0;
    await reader.route("**/api/threads/*/replies", async route => {
      keys.push(route.request().postDataJSON().commandId);
      if (keys.length > 1) return route.continue();
      first = (await route.fetch()).status();
      await route.abort("failed");
    });
    await btn(reader, "发布回复").click();
    await reader.getByText(/请求结果未确认/).waitFor();
    assert.equal(first, 201);
    assert.equal(await reply.inputValue(), body);
    await btn(reader, "发布回复").click();
    await reader.getByText(body, { exact: true }).waitFor();
    assert.ok(keys.length === 2 && keys[0] && keys[0] === keys[1]);
    assert.equal(await reader.getByText(body, { exact: true }).count(), 1);
    assert.equal(await btn(reader, "举报回复").count(), 0);
    await btn(reader, "点赞帖子").click();
    await btn(reader, "取消点赞帖子").waitFor();
    await checkWidth(reader);
    await screenshot(reader, "discussion-320");

    await author.goto(post);
    await login(author, site.author);
    await waitForDelivery(author, "reply");
    await waitForDelivery(author, "like");
    await openInbox(author);
    await author.getByRole("heading", { name: "有人回复了你的帖子" }).waitFor();
    await screenshot(author, "inbox-1366");
    await link(author, "未读").click();
    const card = author.getByRole("article").filter({ hasText: "有人回复了你的帖子" });
    await card.getByRole("button", { name: "标为已读" }).click();
    await author.getByText("已标为已读", { exact: true }).waitFor();
    await author.getByRole("heading", { name: "有人赞了你的帖子" }).waitFor();
    assert.equal(await card.count(), 0);
    await link(author, "全部").click();
    await card.getByText("已读", { exact: true }).waitFor();
    await card.getByRole("link", { name: title }).click();
    await author.getByRole("heading", { name: "通知中的回复" }).waitFor();
    assert.match(author.url(), /replyId=/);
    await author.getByText(body, { exact: true }).waitFor();
    await btn(author, "点赞回复").click();
    await btn(author, "取消点赞回复").waitFor();
    await btn(author, "举报回复").click();
    await author.getByLabel("举报理由").fill("测试回复处置流程");
    await btn(author, "提交举报").click();
    await author.getByText("举报已提交。", { exact: false }).waitFor();
    await link(author, "查看全部回复").click();
    await author.getByRole("heading", { name: "回复 · 最新在前" }).waitFor();
    await checkWidth(author);

    await btn(reader, "取消点赞帖子").click();
    await btn(reader, "点赞帖子").waitFor();
    await waitForDelivery(reader, "like");
    await openInbox(reader);
    await reader.getByRole("heading", { name: "有人赞了你的回复" }).waitFor();
    await reader.getByLabel("点赞我的内容").uncheck();
    await btn(reader, "保存设置").click();
    await reader.getByText("接收设置已保存").waitFor();
    await reader.reload();
    await reader.getByLabel("点赞我的内容").waitFor();
    assert.equal(await reader.getByLabel("点赞我的内容").isChecked(), false);
    await checkWidth(reader);
    await screenshot(reader, "inbox-320");
    await openInbox(author);
    await author.getByRole("heading", { name: "有人回复了你的帖子" }).waitFor();
    assert.equal(await author.getByRole("article").count(), 1);
    assert.equal(await author.getByLabel("点赞我的内容").isChecked(), true);
    await author.goto(site.root + "/threads/" + site.private);
    await author.getByRole("heading", { name: "我的读书笔记" }).waitFor();
    assert.equal(await btn(author, "发布回复").count(), 0);
    assert.deepEqual(errors, []);
  } finally {
    await browser.close();
  }
});
