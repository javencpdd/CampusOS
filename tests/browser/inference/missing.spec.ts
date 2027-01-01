import { strict as assert } from "node:assert";
import { test } from "node:test";
import { checkWidth, launch, login, screenshot, site } from "../helpers.ts";

test("缺少连接令牌时仅阻断试用", async () => {
  const browser = await launch();
  try {
    const p = await browser.newPage({ viewport: { width: 320, height: 820 }, colorScheme: "dark" });
    p.setDefaultTimeout(8500);
    await p.goto(site.root + "/admin/inference");
    await login(p, site.admin);
    await p.getByText(/连接凭据缺失/).waitFor();
    assert.ok(await p.getByRole("button", { name: "手工试用" }).isDisabled());
    assert.doesNotMatch(await p.locator("body").innerText(), /NOT_IN_BROWSER_TESTS/);
    await checkWidth(p);
    await screenshot(p, "admin-model-missing-320-dark");
  } finally { await browser.close(); }
});
