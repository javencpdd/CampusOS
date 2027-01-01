import { strict as assert } from "node:assert";
import { randomUUID } from "node:crypto";
import { readFile } from "node:fs/promises";
import { test } from "node:test";
import type { Page } from "playwright-core";
import { checkWidth, launch, login, logout, screenshot, site } from "../helpers.ts";

const btn = (page: Page, name: string) => page.getByRole("button", { name, exact: true });
const link = (page: Page, name: string) => page.getByRole("link", { name, exact: true });
const title = "春季校园观鸟手记";
const label = "校园鸟类观察指南";
const target = "https://example.org/field-guide";
const notes = Buffer.from("第一周  云雀 3 只\n");
const name = "林地清单.txt";
const photo = "观察路线.png";

async function attach(page: Page, filename: string, buffer: Buffer, mimeType: string, caption: string) {
  await btn(page, "添加附件").click();
  await page.getByLabel("选择本地文件").setInputFiles({ name: filename, mimeType, buffer });
  await btn(page, "上传到文件库").click();
  await page.getByRole("listitem").filter({ hasText: filename }).getByRole("button", { name: "添加" }).click();
  await page.getByLabel("附件说明 " + filename).fill(caption);
}

async function download(page: Page) {
  const receive = page.waitForEvent("download");
  await btn(page, "下载 " + name).click();
  const file = await receive;
  assert.equal(file.suggestedFilename(), name);
  assert.deepEqual(await readFile(await file.path()), notes);
}

async function image(page: Page) {
  const raw = await page.evaluate(() => {
    const canvas = document.createElement("canvas");
    canvas.width = 640;
    canvas.height = 200;
    const c = canvas.getContext("2d")!;
    c.fillStyle = "#e8f4ee";
    c.fillRect(0, 0, 640, 200);
    c.strokeStyle = c.fillStyle = "#176955";
    c.lineWidth = 3;
    c.beginPath();
    c.moveTo(92, 105);
    c.quadraticCurveTo(210, 175, 323, 90);
    c.quadraticCurveTo(430, 14, 546, 99);
    c.stroke();
    c.font = "600 24px sans-serif";
    for (const [x, y, title] of [[92, 105, "北门"], [323, 90, "湖畔"], [546, 99, "松林"]] as const) {
      c.beginPath();
      c.arc(x, y, 9, 0, Math.PI * 2);
      c.fill();
      c.fillText(title, x - 24, y + 42);
    }
    return canvas.toDataURL().split(",")[1];
  });
  return Buffer.from(raw, "base64");
}

test("富文本发布、修订、附件授权、版主证据、后台撤回及原件独立留存", async () => {
  const browser = await launch();
  const errors: string[] = [];
  async function open(width: number) {
    const page = await browser.newPage({ viewport: { width, height: 950 }, locale: "zh-CN" });
    page.setDefaultTimeout(7_000);
    page.on("pageerror", e => errors.push(e.message));
    page.on("console", e => { if (e.type() === "error" && !e.text().includes("Failed to load resource")) errors.push(e.text()); });
    return page;
  }
  try {
    const author = await open(1366);
    const reader = await open(320);
    const moderator = await open(390);
    const owner = await open(1366);
    await author.goto(site.root + "/threads/new");
    await login(author, site.author);
    await link(author, "写文章与添加附件").click();
    await author.getByLabel("文章标题").fill(title);
    const paper = author.getByRole("textbox", { name: "文章正文" });
    await paper.click();
    await author.keyboard.insertText(label);
    await author.keyboard.press("Control+a");
    await btn(author, "加粗").click();
    await btn(author, "链接").click();
    await author.getByLabel("链接地址").fill("https://account@example.org/path");
    await btn(author, "应用链接").click();
    await author.getByRole("alert").filter({ hasText: "HTTPS" }).waitFor();
    await author.getByLabel("链接地址").fill(target);
    await btn(author, "应用链接").click();
    await author.keyboard.press("End");
    await author.keyboard.press("Enter");
    await author.getByLabel("段落样式").selectOption("heading");
    await author.keyboard.insertText("临湖观察点");
    await author.keyboard.press("Enter");
    await author.getByLabel("段落样式").selectOption("paragraph");
    await author.keyboard.insertText("清晨的松林最为安静，建议带上望远镜。");
    await paper.evaluate(node => {
      const data = new DataTransfer();
      data.setData("text/html", "<strong>不应带入网页格式</strong>");
      data.setData("text/plain", " 留意路边的 <小标记>。");
      node.dispatchEvent(new ClipboardEvent("paste", { clipboardData: data, bubbles: true, cancelable: true }));
    });
    await attach(author, name, notes, "text/plain", "第一周记录");
    await attach(author, photo, await image(author), "image/png", "北门经湖畔到松林");
    await checkWidth(author);
    await screenshot(author, "article-compose-1366");
    const commands: string[] = [];
    await author.route("**/api/articles", async route => {
      commands.push(route.request().postDataJSON().commandId);
      if (commands.length !== 1) return route.continue();
      await route.fetch();
      await route.abort("failed");
    });
    await btn(author, "发布文章").click();
    await author.getByText(/提交结果未确认/).waitFor();
    await btn(author, "发布文章").click();
    await author.getByRole("heading", { name: title }).waitFor();
    assert.ok(commands.length === 2 && commands[0] === commands[1]);
    const post = author.url();
    assert.match(post, /\/threads\/[a-f0-9-]+$/);
    await link(author, "修订文章").waitFor();
    await author.getByText(/小标记/).waitFor();
    assert.equal(await author.getByText(/不应带入/).count(), 0);
    assert.equal(await link(author, label).getAttribute("href"), target);
    assert.equal(await link(author, label).locator("strong").count(), 1);
    const picture = author.getByRole("img", { name: "北门经湖畔到松林" });
    await author.locator("figure").last().scrollIntoViewIfNeeded();
    await picture.waitFor();
    await picture.evaluate((img: HTMLImageElement) => img.decode());
    await screenshot(author, "article-1366");
    await btn(author, "放大图片").click();
    const viewer = author.getByRole("dialog", { name: "查看图片" });
    await viewer.getByRole("button", { name: "原始尺寸" }).click();
    await viewer.getByRole("button", { name: "适应窗口" }).waitFor();
    await author.keyboard.press("Escape");
    await viewer.waitFor({ state: "hidden" });
    const attachments: string[] = [];
    reader.on("request", req => { if (req.url().includes("/files/")) attachments.push(req.url()); });
    await reader.goto(post);
    await login(reader, site.reader);
    await download(reader);
    await checkWidth(reader);
    await screenshot(reader, "article-320");
    const first = attachments.at(-1)!;
    assert.match(first, /revision=1/);

    await link(author, "修订文章").click();
    await btn(author, "移除 " + photo).click();
    await author.getByLabel("附件说明 " + name).fill("第一周记录 · 已校正");
    await btn(author, "保存修订").click();
    await author.getByText("版本 2").waitFor();
    await author.getByText("第一周记录 · 已校正").waitFor();
    assert.equal(await btn(author, "下载 " + photo).count(), 0);
    assert.equal((await reader.request.get(first)).status(), 404);
    await btn(reader, "下载 " + name).click();
    await reader.getByRole("heading", { name: "无法查看这篇帖子" }).waitFor();
    await btn(reader, "重新读取").click();
    await download(reader);
    const current = attachments.at(-1)!;
    assert.match(current, /revision=2/);
    await btn(reader, "举报帖子").click();
    await reader.getByLabel("举报理由").fill("请核对该图文来源。");
    await btn(reader, "提交举报").click();
    await link(reader, "查看处理进度").waitFor();

    await owner.goto(site.root + "/admin/review");
    await login(owner, site.admin);
    const person = { login: "article-moderator", displayName: "文章版主", password: randomUUID() };
    assert.equal((await moderator.request.post(site.root + "/api/accounts", { data: person })).status(), 201);
    assert.equal((await owner.request.put(site.root + "/api/admin/roles", { data: {
      commandId: randomUUID(), boardId: site.board, login: person.login, role: "moderator", active: true, expectedRevision: 0,
    } })).status(), 200);
    await moderator.goto(site.root + "/review");
    await btn(moderator, "查看案件").click();
    await moderator.getByText(target, { exact: false }).waitFor();
    assert.equal(await link(moderator, label).count(), 0);
    await download(moderator);
    await moderator.getByLabel("处置方式").selectOption("escalate");
    await moderator.getByLabel("处置理由").fill("请管理员继续核实。");
    await btn(moderator, "确认处置").click();
    await moderator.getByText("已处理 · 上报管理员").waitFor();

    await btn(owner, "刷新审核范围").click();
    await btn(owner, "查看案件").click();
    await owner.getByText(target, { exact: false }).waitFor();
    await download(owner);
    await owner.getByLabel("处置方式").selectOption("withdraw");
    await owner.getByLabel("处置理由").fill("原始记录需经复核后再公布。");
    await checkWidth(owner);
    await screenshot(owner, "article-review-1366");
    await btn(owner, "确认处置").click();
    await owner.getByText("已处理 · 撤回内容").waitFor();
    assert.equal((await reader.request.get(current)).status(), 404);
    await reader.reload();
    await reader.getByRole("heading", { name: "无法查看这篇帖子" }).waitFor();
    await author.goto(site.root + "/files");
    await download(author);
    assert.deepEqual(errors, []);
  } finally { await browser.close(); }
});

test("移动端草稿仅在同账号和同一标签页内恢复", async () => {
  const browser = await launch();
  try {
    const page = await browser.newPage({ viewport: { width: 320, height: 780 }, locale: "zh-CN" });
    page.setDefaultTimeout(7_000);
    await page.goto(site.root + "/articles/new");
    await login(page, site.author);
    const input = page.getByLabel("文章标题");
    const body = page.getByRole("textbox", { name: "文章正文" });
    await input.fill("未发布的标题");
    await body.click();
    await page.keyboard.insertText("个人笔记内容");
    await checkWidth(page);
    await screenshot(page, "article-compose-320");
    await link(page, "写普通帖").click();
    await link(page, "写文章与添加附件").click();
    await body.getByText("个人笔记内容").waitFor();
    await logout(page);
    await login(page, site.reader);
    await body.waitFor();
    assert.equal(await input.inputValue(), "");
    assert.equal(await body.innerText().then(t => t.trim()), "");
  } finally { await browser.close(); }
});
