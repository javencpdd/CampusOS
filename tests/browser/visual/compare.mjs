// Compare two successful runs of the same candidate on the same browser.
// Never mask times, antialiased pixels or dynamic content. The report gives
// exact bounding boxes for visual inspection, not an automatic pass on drift.
import { strict as assert } from "node:assert";
import { join } from "node:path";
import { readFile } from "node:fs/promises";
import { chromium } from "playwright-core";
import { expectedFrames } from "../../visual/matrix.mts";

const [a, b] = process.argv.slice(2);
if (!a || !b) throw new Error("usage: node tests/browser/visual/compare.mjs <first captures> <second captures>");
const records = async (dir, name) => JSON.parse(await readFile(join(dir, name + ".json"), "utf8"));
const matrix = await records(a, "matrix");
const operations = await records(a, "operations");
assert.deepEqual(matrix, await records(b, "matrix"), "matrix measurements differ");
assert.deepEqual(operations, await records(b, "operations"), "operation measurements differ");
const keys = [...matrix.results.flatMap(item => item.scenes), ...operations].map(item => item.key);
assert.equal(keys.length, expectedFrames);
assert.equal(new Set(keys).size, keys.length);
const browser = await chromium.launch({ executablePath: process.env.CAMPUSOS_BROWSER || undefined });
try {
  const page = await browser.newPage({ offline: true });
  const changed = [];
  let identical = 0;
  for (const key of keys) {
    assert.match(key, /^visual-[a-z0-9-]+$/);
    const [left, right] = await Promise.all([a, b].map(dir => readFile(join(dir, key + ".png"))));
    if (left.equals(right)) { identical++; continue; }
    const difference = await page.evaluate(async data => {
      const images = await Promise.all(data.map(encoded => {
        const bytes = Uint8Array.from(atob(encoded), value => value.charCodeAt(0));
        return createImageBitmap(new Blob([bytes], { type: "image/png" }));
      }));
      const { width, height } = images[0];
      if (width !== images[1].width || height !== images[1].height) throw new Error("image dimensions differ");
      const canvas = new OffscreenCanvas(width, height);
      const ctx = canvas.getContext("2d", { willReadFrequently: true });
      const [first, second] = images.map(image => {
        ctx.clearRect(0, 0, width, height);
        ctx.drawImage(image, 0, 0);
        image.close();
        return ctx.getImageData(0, 0, width, height).data;
      });
      let pixels = 0, maxDelta = 0, x0 = width, y0 = height, x1 = 0, y1 = 0;
      for (let i = 0; i < first.length; i += 4) {
        let d = 0;
        for (let j = i; j < i + 4; j++) d = Math.max(d, Math.abs(first[j] - second[j]));
        if (!d) continue;
        const x = (i / 4) % width, y = Math.floor(i / (4 * width));
        x0 = Math.min(x0, x); x1 = Math.max(x1, x + 1);
        y0 = Math.min(y0, y); y1 = Math.max(y1, y + 1);
        pixels++;
        maxDelta = Math.max(maxDelta, d);
      }
      return { pixels, maxDelta, box: pixels ? [x0, y0, x1, y1] : null };
    }, [left.toString("base64"), right.toString("base64")]);
    changed.push({ key, ...difference });
  }
  console.log(JSON.stringify({ browser: matrix.browser, total: keys.length, identical, changed }, null, 2));
} finally { await browser.close(); }
