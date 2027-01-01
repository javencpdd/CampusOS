// Serve the static site offline and compare its displayed dates with the Markdown sources.
import { strict as assert } from "node:assert";
import { mkdir, readFile, readdir, writeFile } from "node:fs/promises";
import { join, resolve } from "node:path";
import { chromium } from "playwright-core";
import axe from "axe-core";

const root = resolve("docs-site/.vitepress/dist");
const report = resolve("build/docs-review");
await mkdir(report, { recursive: true });
const origin = "https://docs.campusos.test";
const files = new Set((await readdir(root, { recursive: true })).map(f => f.replaceAll("\\", "/")));
const pages = [...files].filter(f => f.endsWith(".html") && f !== "404.html").sort();
const dates = new Map();
for (const file of pages) {
  const source = await readFile(join("docs-site", file.replace(/\.html$/, ".md")), "utf8");
  const date = /^updatedAt: '(\d{4}-\d{2}-\d{2})'$/m.exec(source)?.[1];
  assert.ok(date, "Missing source date " + file);
  dates.set(file, date);
}
const pathOf = file => file === "index.html" ? "/" : "/" + file.slice(0, -5);
const routeOf = url => {
  const name = decodeURIComponent(url.pathname).slice(1);
  return name === "" ? "index.html" : files.has(name + ".html") ? name + ".html" : name;
};
const links = new Set();
const anchors = new Map();
const failures = new Set();
const captures = [];
const directory = JSON.parse(await readFile("integrations/napcat-campusos/catalog.json", "utf8"));
for (const doc of directory.documents) assert.ok(pages.includes(doc.path), "Missing public document " + doc.path);
for (const file of ["guide/windows.html", "plugins/manifest.html", "guide/managed-ai.html", "api/personal.html"]) {
  assert.ok(pages.includes(file), "Missing entry " + file);
}
const browser = await chromium.launch({ executablePath: process.env.CAMPUSOS_BROWSER || undefined });
try {
  const context = await browser.newContext({ locale: "zh-CN", timezoneId: "America/Los_Angeles", reducedMotion: "reduce", serviceWorkers: "block" });
  await context.route("**/*", async route => {
    const url = new URL(route.request().url());
    const file = routeOf(url);
    if (url.origin !== origin || !files.has(file) || url.search || route.request().method() !== "GET") {
      failures.add("Unexpected request " + url.pathname);
      return route.abort();
    }
    return route.fulfill({ path: join(root, file) });
  });
  const page = await context.newPage();
  page.setDefaultTimeout(10000);
  page.on("pageerror", e => failures.add("Page error " + e.message));
  page.on("console", m => { if (m.type() === "error") failures.add("Console " + m.text().slice(0, 250)); });

  async function open(file) {
    await page.goto(origin + pathOf(file));
    await page.waitForFunction(() => !!document.getElementById("app")?.__vue_app__);
    await page.evaluate(() => document.fonts.ready);
    if (page.url() !== origin + pathOf(file)) failures.add("Unexpected navigation " + file);
  }
  async function measure(label) {
    const width = await page.evaluate(() => document.documentElement.scrollWidth);
    if (width > page.viewportSize().width + 1) failures.add(label + " page width " + width);
  }
  async function capture(label) {
    const file = label + ".png";
    await page.screenshot({ path: join(report, file), fullPage: true, animations: "disabled" });
    captures.push(file);
  }
  async function audit(label) {
    if (!await page.evaluate(() => !!window.axe)) await page.evaluate(axe.source);
    const issues = await page.evaluate(async () => {
      const { violations } = await window.axe.run(document, {
        runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"] },
      });
      return violations.map(v => [v.id, v.nodes.map(n => [n.target, n.failureSummary])]);
    });
    for (const [rule, nodes] of issues) {
      failures.add([label, rule, nodes.length, JSON.stringify(nodes)].join(" "));
    }
  }

  await page.setViewportSize({ width: 320, height: 760 });
  for (const file of pages) {
    await open(file);
    const home = file === "index.html";
    const date = dates.get(file);
    const time = page.locator(home ? ".home-updated time" : ".VPLastUpdated time");
    const [year, month, day] = date.split("-").map(Number);
    const expected = home ? date : `${year}年${month}月${day}日`;
    if (await time.count() !== 1 || !await time.isVisible() ||
        (await time.getAttribute("datetime"))?.slice(0, 10) !== date ||
        (await time.innerText()).trim() !== expected) failures.add("Incorrect page date " + file);
    const { ids, destinations, title, text } = await page.evaluate(() => ({
      ids: [...document.querySelectorAll("[id]")].map(el => el.id),
      destinations: [...document.querySelectorAll("a[href]")].map(el => el.href),
      title: document.querySelector("main h1, .campus-home h1")?.innerText,
      text: document.body.innerText
    }));
    if (!title || /Plugin v5|plugin\/v5|PDF Viewer|引用式问答|@include:/.test(text)) failures.add("Invalid content " + file);
    if (file === "project/current-roadmap.html" && !text.includes(date)) failures.add("Roadmap date drift");
    if (file === "plugins/manifest.html" && !text.includes('"publisher": "campus"')) failures.add("Missing signing example");
    if (file === "deployment/docker.html" && !text.includes("campusos_compose up")) failures.add("Missing Docker steps");
    if (file === "operations/recovery.html" && !text.includes("instance restore")) failures.add("Missing recovery procedure");
    anchors.set(file, new Set(ids));
    for (const href of destinations) if (href.startsWith(origin + "/")) links.add(href);
    await measure(file);
  }
  for (const href of links) {
    const url = new URL(href);
    const file = routeOf(url);
    const fragment = decodeURIComponent(url.hash.slice(1));
    if (!files.has(file) || (fragment && !anchors.get(file)?.has(fragment))) failures.add("Missing target " + href.slice(origin.length));
  }
  for (const width of [320, 390, 1366, 1920]) {
    const dark = width === 390 || width === 1920;
    await page.setViewportSize({ width, height: width < 600 ? 840 : 1024 });
    await page.emulateMedia({ colorScheme: dark ? "dark" : "light" });
    await open("index.html");
    const tab = id => page.locator("#scene-" + id);
    await tab("community").focus();
    for (const [key, id] of [["Home", "community"], ["ArrowRight", "knowledge"], ["End", "extensions"]]) {
      await page.keyboard.press(key);
      assert.equal(await tab(id).getAttribute("aria-selected"), "true", "Tab " + id);
      assert.equal(await tab(id).evaluate(node => node === document.activeElement), true, "Focus " + id);
      await page.locator("#panel-" + id).waitFor({ state: "visible" });
      assert.equal(await page.getByRole("tabpanel").count(), 1);
      const label = width + "-" + id;
      await measure(label);
      await capture(label);
      await audit(label);
    }
    await page.keyboard.press("ArrowRight");
    assert.equal(await tab("community").getAttribute("aria-selected"), "true");
    await page.locator("#local-search button").click();
    const search = page.locator("#localsearch-input");
    await search.fill("Windows");
    const result = page.locator("#localsearch-list a[href*='/guide/windows']").first();
    await result.click();
    await page.waitForURL(url => url.pathname === "/guide/windows");
    await page.locator("main h1").waitFor();
    await measure(width + "-windows");
    await capture(width + "-windows");
    await audit(width + "-windows");
  }
  const summary = { browser: browser.version(), pages: pages.length, datedPages: dates.size, internalLinks: links.size,
    publicCatalog: directory.documents.length, captures, failures: [...failures] };
  await writeFile(join(report, "summary.json"), JSON.stringify(summary, null, 2) + "\n");
  console.log(JSON.stringify({ ...summary, captures: captures.length, failures: failures.size }));
  for (const f of failures) console.error(f);
  assert.equal(failures.size, 0);
} finally {
  await browser.close();
}
