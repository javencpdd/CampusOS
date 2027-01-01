// Validate the offline management and device guide, including every embedded PNG.
import { strict as assert } from "node:assert";
import { createHash } from "node:crypto";
import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { chromium } from "playwright-core";
import axe from "axe-core";

const path = resolve(process.argv[2] ?? "build/access-review.html");
const url = pathToFileURL(path).href;
const { guides, operations } = JSON.parse(await readFile(path.replace(/\.html$/, ".json"), "utf8"));
assert.deepEqual(guides.map(group => group.id), ["plugins", "models", "devices"]);
assert.equal(operations.length, 23);
const browser = await chromium.launch({ executablePath: process.env.CAMPUSOS_BROWSER || undefined });
try {
  const page = await browser.newPage({ offline: true, viewport: { width: 1440, height: 1000 }, locale: "zh-CN" });
  const errors = [];
  page.setDefaultTimeout(8000);
  page.on("request", r => { if (r.url() !== url && !r.url().startsWith("data:")) errors.push(r.url()); });
  page.on("pageerror", err => errors.push(err.message));
  page.on("console", msg => { if (msg.type() === "error") errors.push(msg.text()); });
  await page.goto(url);
  const fit = () => page.evaluate(() => document.documentElement.scrollWidth === innerWidth);
  await page.evaluate(axe.source);
  for (const [index, group] of guides.entries()) {
    const items = operations.filter(item => item.target === group.id);
    await page.getByRole("button", { name: group.name, exact: true }).click();
    assert.equal(await page.locator("#list button").count(), items.length);
    assert.equal(await page.locator("#toolbar").isVisible(), false);
    for (const item of items) {
      assert.equal(await page.locator("#title").innerText(), item.name);
      assert.equal(await page.locator("#description").innerText(), item.description);
      const img = page.locator("#stage img");
      const [width, height] = await img.evaluate(async el => {
        await el.decode();
        return [el.naturalWidth, el.naturalHeight];
      });
      assert.deepEqual([width, height], [item.width, item.height]);
      const data = Buffer.from((await img.getAttribute("src")).split(",")[1], "base64");
      assert.equal(createHash("sha256").update(data).digest("hex"), item.sha256);
      assert.ok(await fit());
      await page.keyboard.press("ArrowRight");
    }
    assert.equal(await page.locator("#title").innerText(), items[0].name);
    const violations = await page.evaluate(async () => (await window.axe.run(document, {
      runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"] },
      resultTypes: ["violations"],
    })).violations.map(rule => ({ name: rule.id, targets: rule.nodes.map(node => node.target) })));
    assert.deepEqual(violations, []);
    if (index === 0) await page.screenshot({ path: path.replace(/\.html$/, "-overview.png") });
  }
  for (const width of [820, 390, 320]) {
    await page.setViewportSize({ width, height: 850 });
    for (const group of guides) {
      await page.getByRole("button", { name: group.name, exact: true }).click();
      await page.keyboard.press("ArrowLeft");
      assert.ok(await fit());
      await page.locator("#stage button").click();
      await page.locator("dialog[open]").waitFor();
      await page.keyboard.press("Escape");
      assert.ok(await page.locator("dialog").isHidden());
      assert.ok(await fit());
    }
  }
  await page.locator("summary").click();
  assert.ok(await page.locator("#guide-method").isVisible());
  assert.ok(await page.locator("#theme-method").isHidden());
  await page.locator("#stage button").click();
  const pending = page.waitForEvent("download");
  await page.locator("#download").click();
  const png = await pending;
  assert.equal(png.suggestedFilename(), operations.at(-1).key + ".png");
  assert.equal(createHash("sha256").update(await readFile(await png.path())).digest("hex"), operations.at(-1).sha256);
  assert.deepEqual(errors, []);
  console.log("Verified offline guide, 3 groups, 23 screenshots, keyboard, accessibility and PNG download.");
} finally { await browser.close(); }
