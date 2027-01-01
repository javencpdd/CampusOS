// Exercise the generated single-file report using only its local content.
import { strict as assert } from "node:assert";
import { join, resolve } from "node:path";
import { pathToFileURL } from "node:url";
import { readFile } from "node:fs/promises";
import { createHash } from "node:crypto";
import { chromium } from "playwright-core";
import { expectedFrames } from "../../visual/matrix.mts";
import { overview } from "./overview.mjs";

const path = resolve(process.argv[2] ?? "build/theme-review.html");
const url = pathToFileURL(path).href;
const browser = await chromium.launch({ executablePath: process.env.CAMPUSOS_BROWSER || undefined });
try {
  const page = await browser.newPage({ offline: true, viewport: { width: 1440, height: 1000 }, locale: "zh-CN" });
  const errors = [];
  page.setDefaultTimeout(8000);
  page.on("request", r => { if (r.url() !== url && !r.url().startsWith("data:")) errors.push("network request"); });
  page.on("pageerror", err => errors.push(err.message));
  page.on("console", msg => { if (msg.type() === "error") errors.push(msg.text()); });
  await page.goto(url);
  await page.locator("#stage img").waitFor();
  const decoded = await page.evaluate(async () => {
    const { frames, operations, results } = JSON.parse(document.querySelector("#report").textContent);
    const all = [...operations, ...results.flatMap(r => r.scenes)];
    for (const item of all) {
      const image = new Image();
      image.src = "data:image/png;base64," + frames[item.key];
      await image.decode();
      if (image.naturalWidth !== item.width || image.naturalHeight !== item.height) throw new Error(item.key);
    }
    return all.length;
  });
  assert.equal(decoded, expectedFrames);
  const shot = async name => {
    assert.ok(await page.evaluate(() => document.documentElement.scrollWidth === innerWidth));
    if (process.env.CAMPUSOS_SCREENSHOTS) await page.screenshot({ path: join(process.env.CAMPUSOS_SCREENSHOTS, name + ".png") });
  };
  await shot("review-home");
  await page.locator("[data-width='1920']").click();
  await page.waitForFunction(() => document.querySelector("#stage img")?.naturalWidth === 1920);
  await shot("review-widescreen");
  await page.locator("[data-width='1366']").click();
  await page.locator("summary").click();
  assert.equal(await page.locator("#contrast li").count(), 2);
  await page.locator("summary").click();
  await page.locator("#next").click();
  assert.equal(await page.locator("#title").innerText(), "青蓝学府");
  await page.locator("[data-mode=both]").click();
  await page.locator("[data-width='390']").click();
  assert.equal(await page.locator("figure").count(), 2);
  await shot("review-pair");
  await page.locator("figure button").last().click();
  const save = page.waitForEvent("download");
  await page.locator("#download").click();
  const downloaded = await save;
  const artifact = await readFile(await downloaded.path());
  const review = JSON.parse(await readFile(path.replace(/\.html$/, ".json"), "utf8"));
  const item = review.results.find(r => r.id === "blue-academy").scenes.find(i => i.mode === "dark" && i.width === 390);
  assert.equal(createHash("sha256").update(artifact).digest("hex"), item.sha256);
  await page.getByRole("button", { name: "关闭" }).click();
  await page.locator("dialog").waitFor({ state: "hidden" });
  await page.locator("figure button").first().click();
  await page.keyboard.press("Escape");
  await page.locator("dialog").waitFor({ state: "hidden" });
  for (const width of [820, 390, 320]) {
    await page.setViewportSize({ width, height: 820 });
    for (const target of ["admin", "personal-space", "operations", "web"]) {
      await page.locator(`[data-target="${target}"]`).click();
      await page.keyboard.press("ArrowLeft");
      await shot(`review-${width}-${target}`);
    }
  }
  await overview(page, path.replace(/\.html$/, "-overview.png"));
  assert.deepEqual(errors, []);
  console.log("Offline gallery, keyboard navigation,", decoded, "images and lossless PNG download verified.");
} finally { await browser.close(); }
