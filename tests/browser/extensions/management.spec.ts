import { strict as assert } from "node:assert";
import { test } from "node:test";
import type { Page } from "playwright-core";
import { checkWidth, launch, login, screenshot, site } from "../helpers.ts";
import { audit } from "../visual/audit.ts";

const button = (p: Page, name: string) => p.getByRole("button", { name, exact: true });
async function file(p: Page, contents: string) {
  await p.getByLabel("管理包文件").setInputFiles({
    name: "review-hints.cosadmin", buffer: Buffer.from(contents), mimeType: "application/octet-stream",
  });
  await button(p, "核验并导入").click();
}
async function width(p: Page, width: number, name: string) {
  await p.setViewportSize({ width, height: width > 1000 ? 980 : 820 });
  await checkWidth(p);
  assert.equal(await p.locator("dialog[open]").evaluateAll(ds => ds.every(d => d.scrollWidth === d.clientWidth)), true);
  await screenshot(p, name + "-" + width, !await p.locator("dialog[open]").count());
}

test("签名包安装、审批、当前页积压、撤权与回退", async () => {
  const browser = await launch();
  const p = await browser.newPage({ viewport: { width: 1366, height: 900 }, locale: "zh-CN" });
  const errors: string[] = [];
  p.on("pageerror", err => errors.push(err.message));
  p.setDefaultTimeout(8000);
  try {
    await p.goto(site.root + "/admin/extensions");
    await login(p, site.admin);
    await button(p, "导入管理包").focus();
    await p.keyboard.press("Enter");
    await file(p, site.packages[0].replace('"campus"', '"unknown"'));
    await p.getByRole("alert").filter({ hasText: "签名验证失败" }).waitFor();
    await file(p, site.packages[0]);
    await p.getByText("签名已核验", { exact: true }).waitFor();
    await width(p, 320, "admin-package-preview");
    const dialog = p.locator("dialog[open]");
    const toggle = dialog.locator("summary").filter({ hasText: "试算规则" });
    assert.match(await toggle.innerText(), /63 组条件中有 29 组会提示/);
    const requests: string[] = [];
    const observe = (r: { url(): string }) => {
      if (new URL(r.url()).pathname.startsWith("/api/")) requests.push(new URL(r.url()).pathname);
    };
    p.on("request", observe);
    await toggle.focus();
    await p.keyboard.press("Enter");
    const result = dialog.locator("output");
    await result.waitFor();
    assert.match(await result.innerText(), /第 2 条 · 积压待办/);
    await width(p, 320, "admin-rule-rehearsal");
    assert.ok(await result.evaluate(el => el.getBoundingClientRect().bottom <= innerHeight + 1));
    assert.deepEqual((await audit(p)).errors, []);
    const hints: Record<string, string> = { "independent-review": "建议独立复核", backlog: "积压待办", "multiple-reports": "多次举报" };
    assert.equal(site.preview.length, 63);
    for (const input of site.preview) {
      await dialog.getByLabel("案件状态").selectOption(input.state);
      await dialog.getByLabel("举报次数").selectOption(input.countBand);
      await dialog.getByLabel("建案时长").selectOption(input.ageBand);
      const text = input.rule ? "第 " + input.rule + " 条 · " + hints[input.hint] : "没有匹配的提示";
      assert.equal((await result.innerText()).trim(), text);
    }
    await width(p, 390, "admin-rule-rehearsal");
    p.off("request", observe);
    assert.deepEqual(requests, []);
    await toggle.click();
    await p.getByLabel("实例名称").fill("积压复核");
    await button(p, "安装为停用实例").click();
    const detail = () => button(p, "查看 积压复核 详情").click();
    await detail();
    await button(p, "选择批准范围").click();
    await p.getByRole("checkbox").check();
    await width(p, 390, "admin-package-approve");
    await button(p, "确认批准范围").click();
    await detail();
    await button(p, "启用插件").click();
    await button(p, "确认启用").click();
    await p.getByText("已启用", { exact: true }).filter({ visible: true }).first().waitFor();
    await width(p, 1366, "admin-package-live");
    assert.deepEqual((await audit(p)).errors, []);
    await detail();
    await p.getByRole("link", { name: "前往举报审核试运行" }).click();
    await button(p, "检查积压").click();
    await p.getByText("积压待办", { exact: true }).waitFor();
    await width(p, 390, "admin-review-hints");
    const path = "**/api/admin/review/queue/hints";
    let arrived!: () => void;
    const request = new Promise<void>(r => { arrived = r; });
    let release!: () => void;
    const delay = new Promise<void>(r => { release = r; });
    await p.route(path, async route => {
      const response = await route.fetch();
      arrived();
      await delay;
      await route.fulfill({ response }).catch(() => {});
    }, { times: 1 });
    await button(p, "检查积压").click();
    await Promise.race([request, p.waitForTimeout(5000).then(() => { throw Error("missing hints request"); })]);
    await button(p, "已结案").click();
    release();
    await p.getByText("这里还没有结案记录。").waitFor();
    assert.equal(await p.getByText("积压待办", { exact: true }).count(), 0);
    await button(p, "待处理").click();
    await button(p, "查看案件").click();
    await p.getByText("浏览器隔离样例", { exact: true }).waitFor();
    await p.goto(site.root + "/admin/extensions");
    await button(p, "导入管理包").click();
    await file(p, site.packages[1]);
    await p.getByLabel("实例名称").waitFor();
    await p.keyboard.press("Escape");
    await button(p, "安装实例").click();
    await detail();
    await button(p, "升级版本").click();
    const compare = dialog.locator("summary").filter({ hasText: "对比两版提示" });
    assert.match(await compare.innerText(), /63 组条件中有 9 组提示变化/);
    await dialog.getByText(/第 4 条始终被前面的规则覆盖/).waitFor();
    await compare.click();
    await button(p, "查看有变化的条件").click();
    await dialog.getByText("当前 1.0.0 · 第 1 条 · 建议独立复核", { exact: true }).waitFor();
    await dialog.getByText("目标 1.1.0 · 第 1 条 · 积压待办", { exact: true }).waitFor();
    await width(p, 390, "admin-package-change");
    assert.deepEqual((await audit(p)).errors, []);
    await width(p, 1366, "admin-package-change");
    await width(p, 1920, "admin-package-upgrade");
    await button(p, "确认升级").click();
    await detail();
    await button(p, "回退版本").click();
    await button(p, "确认回退").click();
    await detail();
    await button(p, "卸载插件").click();
    await button(p, "确认卸载").click();
    await p.getByText("还没有安装管理插件").waitFor();
    await p.goto(site.root + "/admin/review");
    await button(p, "查看案件").waitFor();
    assert.equal(await button(p, "检查积压").count(), 0);
    assert.deepEqual(errors, []);
  } catch (err) {
    await screenshot(p, "admin-extensions-failure");
    throw err;
  } finally { await browser.close(); }
});
