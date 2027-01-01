import { strict as assert } from "node:assert";
import { test } from "node:test";
import { checkWidth, launch, login, screenshot, site } from "../helpers.ts";
import { audit } from "../visual/audit.ts";

test("缺少运维公钥时清晰说明，并保持人工审核可用", async () => {
  const browser = await launch();
  try {
    const p = await browser.newPage({ viewport: { width: 320, height: 820 }, colorScheme: "dark" });
    p.setDefaultTimeout(8000);
    await p.goto(site.root + "/admin/extensions");
    await login(p, site.admin);
    await p.getByText(/尚未配置受信发布者/).waitFor();
    assert.equal(await p.getByRole("button", { name: "导入管理包" }).isDisabled(), true);
    await checkWidth(p);
    await screenshot(p, "admin-package-offline-320-dark");
    assert.deepEqual((await audit(p)).errors, []);
    await p.goto(site.root + "/admin/review");
    await p.getByText("暂无待处理案件。").waitFor();
  } finally { await browser.close(); }
});
