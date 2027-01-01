import { strict as assert } from "node:assert";
import { mkdir, writeFile } from "node:fs/promises";
import { join } from "node:path";
import { test } from "node:test";
import { modes, sizes } from "../../visual/matrix.mts";
import { checkWidth, launch } from "../helpers.ts";
import { keyboard } from "./audit.ts";
import { prepare, styles } from "./fixtures.ts";
import { ready, scene, traffic } from "./scene.ts";

test("跨端官方风格、真实页面、对比度、键盘和切换请求", async () => {
  const browser = await launch();
  const errors: string[] = [];
  const results = [];
  try {
    const site = await prepare(browser, errors);
    for (const target of ["web", "admin", "personal-space"] as const) {
      if (target === "personal-space") await site.resetWeb();
      for (const pack of await styles(target)) {
        console.log("Checking", target, pack.id);
        const page = await site.activate(pack);
        await ready(page, pack);
        const resources = await traffic(page);
        assert.equal(resources.editions, 1, JSON.stringify(resources));
        assert.ok(resources.api <= { web: 6, admin: 4, "personal-space": 5 }[target], "unexpected additional data request");
        assert.ok(resources.packBytes > 0 && resources.packBytes <= 2048, "official presets must remain small");
        const encoded = resources.js + resources.css;
        assert.ok(resources.js > 0 && resources.css > 0 && encoded <= 100 * 1024, JSON.stringify(resources));
        assert.ok(encoded < resources.jsDecoded + resources.cssDecoded, "expected compressed asset delivery");
        const scenes = [];
        for (const size of sizes) {
          for (const mode of modes) {
            const sample = await scene(page, pack, size, mode);
            assert.ok(sample.passes > 0);
            assert.ok(sample.review.every(item => item.rule === "color-contrast"), JSON.stringify(sample.review));
            scenes.push(sample);
            for (const problem of sample.errors) errors.push(sample.key + " " + JSON.stringify(problem));
          }
          await keyboard(page, "none");
          await keyboard(page, "active");
          await checkWidth(page);
        }
        const end = await traffic(page);
        assert.equal(end.api, resources.api, "display preferences triggered new API calls");
        assert.equal(end.editions, resources.editions);
        results.push({ id: pack.id, name: pack.name, description: pack.description, target, resources, scenes });
      }
    }
    assert.equal(results.length, 12);
    const out = process.env.CAMPUSOS_SCREENSHOTS;
    if (out) {
      await mkdir(out, { recursive: true });
      await writeFile(join(out, "matrix.json"), JSON.stringify({ browser: browser.version(), results }, null, 2) + "\n");
    }
    for (const error of errors) console.error(error);
    assert.equal(errors.length, 0, "browser or accessibility checks failed");
  } finally { await browser.close(); }
});
