import { strict as assert } from "node:assert";
import { randomUUID } from "node:crypto";
import { test } from "node:test";
import type { Page } from "playwright-core";
import { checkWidth, launch, login, screenshot, site } from "../helpers.ts";

const title = "周末校园旧书交换会";
const post = site.root + "/threads/" + site.shared;
const btn = (page: Page, name: string) => page.getByRole("button", { name, exact: true });
const link = (page: Page, name: string) => page.getByRole("link", { name, exact: true });

async function choose(page: Page, action: string, reason: string) {
  await page.getByRole("combobox", { name: "处置方式" }).selectOption(action);
  await page.getByLabel("处置理由").fill(reason);
  await checkWidth(page);
  await btn(page, "确认处置").click();
}

test("举报、版主撤权与重授、后台撤回、作者申诉、独立审核员恢复", async () => {
  const browser = await launch();
  const errors: string[] = [];
  async function open(width = 1366) {
    const p = await browser.newPage({ viewport: { width, height: width < 600 ? 820 : 950 }, locale: "zh-CN" });
    p.setDefaultTimeout(8_000);
    p.on("pageerror", e => errors.push(e.message));
    p.on("console", e => {
      if (e.type() === "error" && !e.text().includes("Failed to load resource")) errors.push(e.text());
    });
    return p;
  }
  try {
    const owner = await open();
    await owner.goto(site.root + "/admin/review");
    await login(owner, site.admin);
    const moderator = await open(390);
    const reviewer = await open(1366);
    const reader = await open(320);
    const author = await open(390);
    const reviewerIdentity = { login: "review", name: "复核员", password: randomUUID() };
    const provision = await owner.request.post(site.root + "/api/admin/accounts", { data: {
      login: reviewerIdentity.login, displayName: reviewerIdentity.name, password: reviewerIdentity.password,
    } });
    assert.equal(provision.status(), 201);
    const registration = await moderator.request.post(site.root + "/api/accounts", { data: {
      login: "moderator", displayName: "版主", password: randomUUID(),
    } });
    assert.equal(registration.status(), 201);
    async function role(login: string, role: string, active: boolean, expectedRevision: number) {
      const res = await owner.request.put(site.root + "/api/admin/roles", { data: {
        commandId: randomUUID(), boardId: site.board, login, role, active, expectedRevision,
      } });
      assert.equal(res.status(), 200);
    }
    await role("moderator", "moderator", true, 0);
    await role("review", "reviewer", true, 0);
    await reader.goto(post);
    await login(reader, site.reader);
    await btn(reader, "举报帖子").click();
    const reason = "帖子中的活动安排需要确认，请核实。";
    await reader.getByLabel("举报理由").fill(reason);
    await checkWidth(reader);
    await screenshot(reader, "report-320");
    await btn(reader, "提交举报").click();
    await link(reader, "查看处理进度").click();
    await reader.getByText("待处理", { exact: true }).waitFor();
    await moderator.goto(site.root + "/review");
    await btn(moderator, "查看案件").click();
    await moderator.getByText(title, { exact: true }).waitFor();
    assert.equal(await moderator.locator("option[value='withdraw']").count(), 0);
    await role("moderator", "moderator", false, 1);
    await choose(moderator, "escalate", "由后台核实。");
    await moderator.getByRole("alert").filter({ hasText: "没有处置权限" }).waitFor();
    assert.equal(await moderator.getByText(title, { exact: true }).count(), 0);
    await role("moderator", "moderator", true, 2);
    await btn(moderator, "刷新审核范围").click();
    await btn(moderator, "查看案件").click();
    await moderator.getByText(reason).waitFor();
    await checkWidth(moderator);
    await screenshot(moderator, "review-moderator-390");
    await choose(moderator, "escalate", "请管理员核实活动。");
    await moderator.getByText("已处理 · 上报管理员").waitFor();

    await reviewer.goto(site.root + "/admin/review");
    await login(reviewer, reviewerIdentity);
    await reviewer.getByText("已上报").waitFor();
    await btn(reviewer, "查看案件").click();
    await reviewer.getByText(reason).waitFor();
    await reviewer.getByRole("combobox", { name: "处置方式" }).selectOption("withdraw");
    await checkWidth(reviewer);
    await screenshot(reviewer, "review-admin-1366");
    const note = "活动时间有误，请确认后申诉。";
    await choose(reviewer, "withdraw", note);
    await reviewer.getByText("已处理 · 撤回内容").waitFor();
    await reader.goto(post);
    await reader.getByRole("heading", { name: "无法查看这篇帖子" }).waitFor();
    assert.equal(await reader.getByText(title).count(), 0);
    await author.goto(site.root);
    await login(author, site.author);
    await btn(author, "我的菜单").click();
    await link(author, "举报与申诉").click();
    await link(author, "内容处置").click();
    await author.getByText(note, { exact: false }).waitFor();
    assert.equal(await author.getByText(reason, { exact: false }).count(), 0);
    await btn(author, "提出申诉").click();
    await author.getByLabel("申诉理由").fill("活动时间已经过学校确认，请复核。");
    await checkWidth(author);
    await screenshot(author, "appeal-390");
    await btn(author, "提交申诉").click();
    await author.getByText("申诉中", { exact: true }).waitFor();
    await btn(reviewer, "刷新审核范围").click();
    await btn(reviewer, "查看案件").click();
    await reviewer.getByText(/需由其他审核员复核/).waitFor();
    assert.equal(await btn(reviewer, "确认处置").count(), 0);
    await btn(owner, "刷新审核范围").click();
    await btn(owner, "查看案件").click();
    await owner.getByText("活动时间已经过学校确认，请复核。").waitFor();
    await choose(owner, "restore", "时间已确认，恢复展示。");
    await owner.getByText("已处理 · 恢复内容").waitFor();
    await btn(owner, "已结案").click();
    await btn(owner, "查看案件").click();
    await owner.getByText("时间已确认，恢复展示。").waitFor();
    assert.equal(await owner.getByText(title).count(), 0);
    await reader.reload();
    await reader.getByRole("heading", { name: title }).waitFor();
    await reader.getByText("版本 3", { exact: true }).waitFor();
    assert.deepEqual(errors, []);
  } finally { await browser.close(); }
});
