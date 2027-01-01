import { strict as assert } from "node:assert";
import type { Page } from "playwright-core";
import { type Mode, type Size, type Style } from "../../visual/matrix.mts";
import { checkWidth, screenshot } from "../helpers.ts";
import { audit } from "./audit.ts";

function targetSelector(style: Style) {
  return (style.target === "personal-space" ? ".scope" : "html") + "[data-pack=" + style.id + "]";
}

export async function ready(page: Page, style: Style) {
  await page.locator(targetSelector(style)).waitFor();
  if (style.target === "web") {
    await page.getByRole("link", { name: "摄影社春季外拍，沿着湖畔去找光" }).waitFor();
    assert.deepEqual(await page.locator(".home-region").evaluateAll(nodes =>
      nodes.map(n => n.classList[1].slice(5))), style.layout.regions);
    assert.equal(await page.locator("html").getAttribute("data-reading"), style.surfaces.reading);
    assert.equal(await page.locator(".feed-entry." + style.surfaces.list).count(), 5);
    const art = await page.locator(".feed-entry .picture svg").evaluateAll(nodes => nodes.map(n => n.dataset.scene));
    const decorated = ["cards", "masonry", "feature"].includes(style.surfaces.list!);
    assert.equal(new Set(art).size, decorated ? 5 : 0);
  } else if (style.target === "admin") {
    await page.getByRole("button", { name: "查看详情 学术交流" }).waitFor();
    assert.equal(await page.locator("html").getAttribute("data-records"), style.surfaces.records);
    assert.equal(await page.locator(".records.boards > li").count(), 5);
  } else {
    await page.locator("[data-card=" + style.surfaces.profile + "]").waitFor();
    assert.equal(await page.locator("html").getAttribute("data-pack"), null);
    assert.deepEqual(await page.locator("[data-region]").evaluateAll(nodes =>
      nodes.map(n => n.getAttribute("data-region"))), style.layout.regions);
  }
  await page.getByRole("button", { name: "退出登录" }).waitFor();
  await page.evaluate(() => document.fonts.ready.then(() => undefined));
}

export async function traffic(page: Page) {
  return page.evaluate(() => {
    const all = performance.getEntriesByType("resource") as PerformanceResourceTiming[];
    const path = (r: PerformanceResourceTiming) => new URL(r.name).pathname;
    const total = (items: PerformanceResourceTiming[], field: "encodedBodySize" | "decodedBodySize" = "encodedBodySize") =>
      items.reduce((sum, r) => sum + r[field], 0);
    const js = all.filter(r => path(r).endsWith(".js"));
    const css = all.filter(r => path(r).endsWith(".css"));
    const api = all.filter(r => path(r).startsWith("/api/"));
    const styles = api.filter(r => ["/api/appearance/edition", "/api/admin/appearance/console"].includes(path(r)));
    return {
      resources: all.length, api: api.length, editions: styles.length, packBytes: total(styles),
      js: total(js), css: total(css), jsDecoded: total(js, "decodedBodySize"), cssDecoded: total(css, "decodedBodySize"),
    };
  });
}

export async function scene(page: Page, style: Style, size: Size, mode: Mode) {
  const { width, height, device } = size;
  const { id, target } = style;
  const variant = style.layout[device];
  const key = `visual-${id}-${width}-${mode}`;
  await page.setViewportSize({ width, height });
  await checkWidth(page);
  const attribute = target === "web" ? "variant" : target === "admin" ? "workspace" : "layout";
  await page.locator(`[data-${attribute}="${variant}"]`).first().waitFor();
  await page.getByLabel("显示模式", { exact: true }).selectOption(mode);
  const scope = targetSelector(style);
  await page.locator(`${scope}[data-mode=${mode}]`).waitFor();
  const brand = await page.locator(scope).evaluate(n => getComputedStyle(n).getPropertyValue("--brand").trim());
  assert.equal(brand, mode === "dark" ? style.tokens.night : style.tokens.accent);
  await page.evaluate(async () => {
    (document.activeElement as HTMLElement)?.blur();
    window.scrollTo(0, 0);
    await new Promise<void>(resolve => requestAnimationFrame(() => requestAnimationFrame(() => resolve())));
  });
  await checkWidth(page);
  const offscreen = await page.evaluate(() => {
    const items = document.querySelectorAll("a[href],button,input,select,textarea");
    return Array.from(items).filter(item => {
      const box = item.getBoundingClientRect();
      const strip = item.closest("nav.inline");
      if (strip && getComputedStyle(strip).overflowX === "auto") {
        // An intentionally scrollable strip has a separate full menu. Its
        // active item must remain visible even between two mobile widths.
        if (!item.matches("[aria-current=page]")) return false;
        const edge = strip.getBoundingClientRect();
        return box.left < edge.left - 1 || box.right > edge.right + 1;
      }
      return box.width > 1 && box.height > 1 && getComputedStyle(item).visibility === "visible" &&
        (box.left < -1 || box.right > innerWidth + 1);
    }).map(n => n.getAttribute("aria-label") || n.textContent?.trim().slice(0, 24) || n.tagName);
  });
  assert.deepEqual(offscreen, [], key);
  if (target === "admin" && await page.locator("nav.inline").count()) {
    assert.ok(await page.getByRole("button", { name: "功能菜单" }).isVisible());
    assert.equal(await page.locator("nav.inline [aria-current=page]").count(), 1);
  }
  await screenshot(page, key, false);
  const { errors, passes, review, ratio, supplemental } = await audit(page, scope);
  return { key, width, height, mode, variant, ratio, passes, review, supplemental, errors };
}
