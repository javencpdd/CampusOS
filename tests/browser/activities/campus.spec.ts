import { strict as assert } from "node:assert";
import { randomUUID } from "node:crypto";
import { test } from "node:test";
import type { Browser, Page } from "playwright-core";
import { checkWidth, launch, login, screenshot, site } from "../helpers.ts";

const button = (page: Page, name: string) => page.getByRole("button", { name, exact: true });
const link = (page: Page, name: string) => page.getByRole("link", { name, exact: true });

async function open(browser: Browser, width: number, errors: string[]) {
  const page = await browser.newPage({ viewport: { width, height: 860 }, locale: "zh-CN" });
  page.setDefaultTimeout(8_000);
  page.on("pageerror", e => errors.push(e.message));
  page.on("console", e => { if (e.type() === "error" && !e.text().includes("Failed to load resource")) errors.push(e.text()); });
  return page;
}

async function progress(page: Page, state: string, heading: string, title: string) {
  for (let round = 0; round < 60; round++) {
    const result = await page.request.get(site.root + "/api/notifications");
    assert.equal(result.status(), 200);
    const data = await result.json();
    if (data.items.some((v: { kind: string; state: string }) => v.kind === "aid" && v.state === state)) {
      await button(page, "我的菜单").click();
      await link(page, "站内通知").click();
      await page.getByRole("heading", { name: heading }).waitFor();
      assert.ok(await page.getByLabel("互助进度变化").isChecked());
      await checkWidth(page);
      await link(page, title).click();
      return;
    }
    await new Promise(resolve => setTimeout(resolve, 100));
  }
  assert.fail("missing progress notification " + state);
}

async function act(page: Page, verb: string, next: string) {
  await button(page, verb).click();
  await checkWidth(page);
  await button(page, "确认" + verb).click();
  await page.getByText(next, { exact: true }).waitFor();
}

test("互助受理、并发失效、完成、归档与后台撤回", async () => {
  const browser = await launch();
  const errors: string[] = [];
  try {
    const author = await open(browser, 1366, errors);
    const helper = await open(browser, 390, errors);
    const other = await open(browser, 320, errors);
    const owner = await open(browser, 1200, errors);
    await author.goto(site.root);
    await login(author, site.author);
    await link(author, "互助").click();
    await link(author, "校园生活").click();
    await link(author, "发布互助").click();
    const title = "周六一起整理旧书角";
    await author.getByLabel("互助类型").selectOption("volunteer");
    assert.equal(await author.getByLabel("版块").inputValue(), site.board);
    await author.getByLabel("校内地点").fill("图书馆一楼");
    await author.getByLabel("标题").fill(title);
    await author.getByLabel("详细说明").fill("需要一位同学帮忙整理书架，预计用时一小时。");
    await screenshot(author, "mutualaid-compose-1366");
    await button(author, "确认发布").click();
    await button(author, "关闭互助").waitFor();
    const post = author.url();
    await helper.goto(site.root + "/?kind=mutualaid");
    await login(helper, site.reader);
    await link(helper, title).click();
    await button(helper, "受理互助").waitFor();
    assert.equal((await other.request.post(site.root + "/api/accounts", { data: {
      login: "observer", displayName: "观察员", password: randomUUID(),
    } })).status(), 201);
    await other.goto(post);
    await button(other, "受理互助").click();
    await act(helper, "受理互助", "进行中");
    await helper.getByText("你已参与此事项。").waitFor();
    await screenshot(helper, "mutualaid-390");
    await button(other, "确认受理互助").click();
    await other.getByRole("alert").filter({ hasText: "已变更" }).waitFor();
    await button(other, "刷新状态").click();
    await other.getByText("进行中", { exact: true }).waitFor();
    assert.equal(await other.getByText(/参与人 ·/).count(), 0);
    await progress(author, "in_progress", "有人受理了你的互助", title);
    await author.getByText("参与人 · " + site.reader.name).waitFor();
    await act(author, "完成互助", "已完成");
    await button(helper, "刷新状态").click();
    await helper.getByText(/已移出公共列表/).waitFor();
    await progress(helper, "resolved", "参与的互助已完成", title);
    await helper.getByText("已完成", { exact: true }).waitFor();
    await link(helper, "校园社区").click();
    await link(helper, "互助").click();
    await helper.getByText("暂无符合条件的内容").waitFor();
    await author.goto(site.root + "/?kind=mutualaid&scope=mine");
    await link(author, title).waitFor();
    await author.getByText("已完成", { exact: true }).waitFor();
    await button(other, "举报帖子").click();
    await other.getByLabel("举报理由").fill("核实活动。");
    await button(other, "提交举报").click();
    await link(other, "查看处理进度").waitFor();
    await owner.goto(site.root + "/admin/review");
    await login(owner, site.admin);
    await button(owner, "查看案件").click();
    await owner.getByText(/志愿协作 · 图书馆一楼/).waitFor();
    await owner.getByLabel("处置方式").selectOption("withdraw");
    await owner.getByLabel("处置理由").fill("活动已取消，请核实。");
    await button(owner, "确认处置").click();
    await owner.getByText("已处理 · 撤回内容").waitFor();
    await button(other, "刷新状态").click();
    await other.getByRole("heading", { name: "无法查看这篇帖子" }).waitFor();
    assert.equal(await other.getByText(title).count(), 0);
    assert.deepEqual(errors, []);
  } finally { await browser.close(); }
});

test("二手标价、回执重试、预留、成交、筛选分页和历史讨论", async () => {
  const browser = await launch();
  const errors: string[] = [];
  try {
    const author = await open(browser, 320, errors);
    const reader = await open(browser, 1366, errors);
    const title = "转让建筑制图教材与三角尺";
    await author.goto(site.root);
    await login(author, site.author);
    await link(author, "二手").click();
    await link(author, "发布二手").click();
    await author.getByLabel("标题").fill(title);
    await author.getByLabel("标价（元）").fill("7.199");
    await author.getByLabel("校内地点").fill("北门");
    await author.getByLabel("详细说明").fill("少量铅笔批注，随书附两把三角尺。");
    assert.equal(await button(author, "确认发布").isDisabled(), true);
    await author.getByLabel("标价（元）").fill("7.19");
    await author.getByLabel("物品成色").selectOption("fair");
    await author.getByLabel("交接方式").selectOption("campus_dropoff");
    await checkWidth(author);
    await screenshot(author, "market-compose-320");
    await button(author, "确认发布").click();
    await author.getByText(/¥7.19 · 有使用痕迹 · 校内送达 · 北门/).waitFor();
    const post = author.url();
    await reader.goto(site.root + "/?kind=secondhand");
    await login(reader, site.reader);
    await reader.getByText("在售", { exact: true }).waitFor();
    await link(reader, title).click();
    await reader.getByText("在售", { exact: true }).waitFor();
    assert.equal(await button(reader, "下架物品").count(), 0);
    const sent: string[] = [];
    await author.route("**/api/secondhand/listings/*/actions", async route => {
      sent.push(route.request().postDataJSON().commandId);
      if (sent.length !== 1) return route.continue();
      await route.fetch();
      await route.abort("failed");
    });
    await button(author, "预留物品").click();
    await button(author, "确认预留物品").click();
    await author.getByRole("alert").filter({ hasText: "未确认" }).waitFor();
    await button(author, "确认预留物品").click();
    await author.getByText("已预留", { exact: true }).waitFor();
    assert.ok(sent.length === 2 && sent[0] === sent[1]);
    await act(author, "取消预留", "在售");
    await button(author, "标记成交").click();
    await checkWidth(author);
    await screenshot(author, "market-confirm-320");
    await button(author, "确认标记成交").click();
    await author.getByText("已成交", { exact: true }).waitFor();
    await reader.reload();
    await reader.getByText("已成交", { exact: true }).waitFor();
    assert.equal(reader.url(), post);

    for (let i = 0; i < 21; i++) {
      const result = await author.request.post(site.root + "/api/secondhand/listings", { data: {
        commandId: randomUUID(), boardId: site.board, priceFen: 1200 + i * 100, title: "校园读物 " + i,
        condition: "like_new", method: "in_person", body: "图书交流，欢迎留言。",
      } });
      assert.equal(result.status(), 201);
    }
    await reader.goto(site.root + "/?kind=secondhand");
    await link(reader, "校园生活").click();
    await link(reader, "校园读物 20").waitFor();
    await checkWidth(reader);
    await screenshot(reader, "market-feed-1366");
    await link(reader, "下一页").click();
    await link(reader, "校园读物 0").waitFor();
    assert.equal(new URL(reader.url()).searchParams.get("kind"), "secondhand");
    assert.equal(new URL(reader.url()).searchParams.get("boardId"), site.board);
    assert.equal(await link(reader, title).count(), 0);
    await button(reader, "上一页").click();
    await link(reader, "校园读物 20").waitFor();
    await link(reader, "我的帖子").click();
    await reader.getByText("暂无符合条件的内容").waitFor();
    assert.equal(new URL(reader.url()).searchParams.get("kind"), "secondhand");
    await link(reader, "全部").click();
    assert.equal(new URL(reader.url()).searchParams.get("kind"), null);
    assert.deepEqual(errors, []);
  } finally { await browser.close(); }
});
