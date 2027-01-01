import { strict as assert } from "node:assert";
import { randomUUID } from "node:crypto";
import { test } from "node:test";
import { checkWidth, launch, login, screenshot, site } from "../helpers.ts";

test("批准公开访问、检索回执、投递失败核对与停用", async () => {
  const browser = await launch();
  try {
    const page = await browser.newPage({ viewport: { width: 1366, height: 980 }, locale: "zh-CN" });
    page.setDefaultTimeout(8500);
    const errors: string[] = [];
    page.on("pageerror", e => errors.push(e.message));
    const button = (name: string) => page.getByRole("button", { name, exact: true });
    const dialog = page.getByRole("dialog");
    const select = dialog.getByLabel("公开集合");
    const records = page.getByRole("region", { name: "批准范围" }).getByRole("listitem");
    async function write(path: string, values: object) {
      const response = await page.request.post(site.root + "/api/admin/knowledge/" + path,
        { data: { commandId: randomUUID(), expectedRevision: 0, ...values } });
      assert.equal(response.status(), 201);
      return response.json();
    }
    async function waitForRecord(path: string) {
      for (let i = 0; i < 60; i++) {
        const res = await page.request.get(site.root + "/api/admin/connectors/" + path);
        assert.equal(res.status(), 200);
        if ((await res.json()).items.length > 0) return;
        await page.waitForTimeout(150);
      }
      throw new Error("Expected a connector record");
    }

    await page.goto(site.root + "/admin/");
    await login(page, site.admin);
    await page.getByRole("link", { name: "外部连接" }).click();
    await page.getByText("暂无可用的公开集合", { exact: false }).waitFor();
    assert.ok(await button("批准访问").first().isDisabled());
    const group = (name: string, audience = "public") => write("collections", { name, audience, enabled: true, members: [] });
    const library = await group("图书馆指南");
    const office = await group("校务公告");
    await group("内部资料", "campus");
    await button("刷新状态").click();
    const mcp = records.filter({ hasText: "MCP" });
    const message = records.filter({ hasText: "消息查询" });
    await mcp.getByText("批准访问").click();
    await select.waitFor();
    assert.equal(await select.locator("option").count(), 3);
    assert.ok(await button("确认批准").isDisabled());
    await select.selectOption(library.id);
    const read = dialog.getByLabel("同时允许读取原文");
    assert.ok(!await read.isChecked());
    await read.check();
    await select.selectOption(office.id);
    assert.ok(!await read.isChecked());
    await select.selectOption(library.id);
    await read.check();
    await button("确认批准").click();
    await mcp.getByText("已生效").waitFor();
    await waitForRecord("receipts");
    await message.getByText("批准访问").click();
    await select.selectOption(library.id);
    await dialog.getByLabel("消息通道").fill("校内/聊天");
    assert.ok(await button("确认批准").isDisabled());
    await dialog.getByLabel("消息通道").fill("campus.library");
    await button("确认批准").click();
    await message.getByText("已生效").waitFor();
    await page.getByText("图书馆助手 · MCP 检索").waitFor();
    await checkWidth(page);
    await screenshot(page, "connectors-machines");
    await button("发布通知").click();
    await button("批准访问").click();
    await select.selectOption(office.id);
    await dialog.getByText("接收方未承诺去重", { exact: false }).waitFor();
    await button("确认批准").click();
    await records.getByText("已生效").waitFor();
    await write("materials", { collection: office, action: "publish", title: "阅览室通知", origin: "校务办公室", body: "临时调整开放时间。" });
    await waitForRecord("deliveries?view=open");
    await button("待核对").click();
    await button("登记核对").waitFor();
    await page.getByText("查看投递详情").click();
    await page.getByText("HTTP 503", { exact: false }).waitFor();
    await checkWidth(page);
    await screenshot(page, "connectors-publication");
    await page.setViewportSize({ width: 320, height: 800 });
    await checkWidth(page);
    await screenshot(page, "connectors-320");
    await button("登记核对").click();
    await checkWidth(page);
    assert.ok(await button("确认登记").isDisabled());
    await dialog.getByLabel("对方的独立记录").selectOption("absent");
    await button("确认登记").click();
    await page.getByText("没有待核对的投递。").waitFor();
    await button("全部记录").click();
    await page.getByText("已核对 · 对方未处理", { exact: false }).waitFor();
    await button("停用").click();
    await button("确认停用").click();
    await records.getByText("已停用").waitFor();
    await button("机器访问").click();
    await mcp.getByText("停用", { exact: true }).click();
    await button("确认停用").click();
    await mcp.getByText("已停用").waitFor();
    await mcp.getByText("重新批准").click();
    assert.equal(await select.inputValue(), "");
    assert.ok(!await read.isChecked());
    await checkWidth(page);
    await page.keyboard.press("Escape");
    await dialog.waitFor({ state: "hidden" });
    assert.deepEqual(errors, []);
  } finally { await browser.close(); }
});
