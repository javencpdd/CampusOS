import { strict as assert } from "node:assert";
import axe from "axe-core";
import type { Page } from "playwright-core";
import { contrast } from "./contrast.ts";

// Run the test-only engine in the page context. No remote script or weaker
// production CSP is needed. Incomplete checks still need manual review.
export async function audit(page: Page, scope?: string) {
  if (!await page.evaluate(() => "axe" in window)) await page.evaluate(axe.source);
  const result = await page.evaluate(async () => {
    const engine = (window as unknown as { axe: typeof axe }).axe;
    const report = await engine.run(document, {
      runOnly: { type: "tag", values: ["wcag2a", "wcag2aa", "wcag21a", "wcag21aa", "wcag22aa"] },
      resultTypes: ["violations", "incomplete"],
    });
    return {
      passes: report.passes.length,
      review: report.incomplete.map(rule => ({ rule: rule.id, targets: rule.nodes.map(n => n.target.join(" ")) })),
      errors: report.violations.map(rule => ({
        rule: rule.id, count: rule.nodes.length,
        example: rule.nodes[0].target.join(" "), detail: rule.nodes[0].failureSummary,
      })),
    };
  });
  const targets = result.review.filter(item => item.rule === "color-contrast").flatMap(item => item.targets);
  const measurements = await contrast(page, targets, scope);
  return { ...result, ...measurements };
}

export async function keyboard(page: Page, forcedColors: "none" | "active") {
  await page.emulateMedia({ forcedColors, reducedMotion: "reduce" });
  const control = page.getByLabel("显示模式", { exact: true });
  await control.focus();
  await page.keyboard.press("Tab");
  const info = await page.evaluate(() => {
    const el = document.activeElement!;
    const style = getComputedStyle(el);
    const rect = el.getBoundingClientRect();
    return {
      focus: el.matches(":focus-visible") && style.outlineStyle !== "none" && parseFloat(style.outlineWidth) >= 2,
      visible: rect.left >= 0 && rect.top >= 0 && rect.right <= innerWidth && rect.bottom <= innerHeight,
      reduced: style.transitionDuration.split(",").every(s => parseFloat(s) === 0),
      forced: matchMedia("(forced-colors: active)").matches,
    };
  });
  assert.deepEqual(info, { focus: true, visible: true, reduced: true, forced: forcedColors === "active" });
  await page.evaluate(() => { (document.activeElement as HTMLElement)?.blur(); window.scrollTo(0, 0); });
  if (forcedColors === "active") await page.emulateMedia({ forcedColors: "none", reducedMotion: "reduce" });
}
