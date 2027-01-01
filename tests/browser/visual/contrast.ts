import { strict as assert } from "node:assert";
import type { Page } from "playwright-core";
import { textPairs } from "../../visual/matrix.mts";

// Sample the palette of the actual element, including scoped color-mix values.
// The extra checks cover known CSS backgrounds where axe reports incomplete.
// Keep the original selectors in the report for visual verification of overlays.
export async function contrast(page: Page, targets: string[], scope = "html") {
  const result = await page.locator(scope).evaluate((root, { pairs, targets }) => {
    const canvas = document.createElement("canvas");
    canvas.width = canvas.height = 1;
    const brush = canvas.getContext("2d", { willReadFrequently: true })!;
    const rgba = (value: string) => {
      if (!CSS.supports("color", value)) throw new Error("unresolved color " + value);
      brush.clearRect(0, 0, 1, 1);
      brush.fillStyle = value;
      brush.fillRect(0, 0, 1, 1);
      return brush.getImageData(0, 0, 1, 1).data;
    };
    const luminance = (value: string) => {
      const pixel = rgba(value);
      if (pixel[3] !== 255) throw new Error("translucent " + value);
      const [r, g, b] = Array.from(pixel, n => n / 255)
        .map(n => n <= .04045 ? n / 12.92 : ((n + .055) / 1.055) ** 2.4);
      return .2126 * r + .7152 * g + .0722 * b;
    };
    const ratio = (ink: string, paper: string) => {
      const a = luminance(ink), b = luminance(paper);
      return (Math.max(a, b) + .05) / (Math.min(a, b) + .05);
    };
    const token = (style: CSSStyleDeclaration, name: string) => style.getPropertyValue("--" + name).trim();
    const palette = getComputedStyle(root);
    const samples = pairs.map(([ink, paper]) => ({
      pair: ink + "/" + paper, ratio: ratio(token(palette, ink), token(palette, paper)),
    }));
    function backgrounds(el: Element) {
      const paints: string[] = [];
      for (let n: Element | null = el; n; n = n.parentElement) {
        const style = getComputedStyle(n);
        if (style.opacity !== "1") throw new Error("inspect opacity on " + n.tagName);
        if (style.backgroundImage !== "none") {
          if (n.matches(".home-hero") && style.backgroundImage.startsWith("linear-gradient(")) {
            return [token(style, "hero"), token(style, "pale")];
          }
          if (n.matches("[data-card=journal] p") && style.backgroundImage.startsWith("repeating-linear-gradient(")) {
            paints.push(token(style, "line"));
          } else {
            throw new Error("inspect background on " + n.tagName);
          }
        }
        if (rgba(style.backgroundColor)[3]) return [...paints, style.backgroundColor];
      }
      throw new Error("no opaque background for " + el.tagName);
    }
    const supplemental = targets.map(selector => {
      const nodes = document.querySelectorAll(selector);
      if (!nodes.length) throw new Error("missing contrast target " + selector);
      const ratios = Array.from(nodes).flatMap(node => {
        const inks = [getComputedStyle(node).color];
        if (node.matches("input[placeholder],textarea[placeholder]")) {
          const placeholder = getComputedStyle(node, "::placeholder");
          if (placeholder.opacity !== "1") throw new Error("inspect placeholder opacity " + selector);
          inks.push(placeholder.color);
        }
        return backgrounds(node).flatMap(bg => inks.map(ink => ratio(ink, bg)));
      });
      return { selector, ratio: Math.min(...ratios) };
    });
    return { samples, supplemental };
  }, { pairs: textPairs, targets });
  for (const item of [...result.samples, ...result.supplemental]) assert.ok(item.ratio >= 4.5, JSON.stringify(item));
  return { ratio: Math.min(...result.samples.map(s => s.ratio)), supplemental: result.supplemental };
}
