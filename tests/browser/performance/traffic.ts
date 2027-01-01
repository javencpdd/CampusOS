import { strict as assert } from "node:assert";
import type { Page } from "playwright-core";
import { site } from "../helpers.ts";

// Same measurement and cold-load limit on each independent web entry point.
// Never record query strings, request payloads, cookies or authentication headers.
export function measureTraffic(page: Page, surface: "web" | "admin") {
  let requests = 0;
  let api = 0;
  let wrongAudience = false;
  const operations: string[] = [];
  page.on("request", request => {
    requests++;
    const url = new URL(request.url());
    if (url.origin !== site.root && !["blob:", "data:"].includes(url.protocol)) wrongAudience = true;
    if (!url.pathname.startsWith("/api/")) return;
    api++;
    const admin = url.pathname.startsWith("/api/admin/");
    if (admin !== (surface === "admin") || url.pathname.startsWith("/api/personal/")) wrongAudience = true;
    if (admin) operations.push(request.method() + " " + url.pathname);
  });
  return async (phase: string) => {
    assert.equal(wrongAudience, false, "unexpected API audience or external request");
    const sizes = await page.evaluate(() => {
      const resources = performance.getEntriesByType("resource") as PerformanceResourceTiming[];
      const size = (ext: string, field: "encodedBodySize" | "decodedBodySize") =>
        resources.filter(r => new URL(r.name).pathname.endsWith(ext)).reduce((sum, r) => sum + r[field], 0);
      const result = {
        js: size(".js", "encodedBodySize"), css: size(".css", "encodedBodySize"),
        jsDecoded: size(".js", "decodedBodySize"), cssDecoded: size(".css", "decodedBodySize"),
      };
      performance.clearResourceTimings();
      return result;
    });
    console.log(JSON.stringify({ phase: surface === "web" ? phase : "admin-" + phase, requests, api, ...sizes }));
    if (phase === "cold") {
      assert.ok(sizes.js > 0 && sizes.css > 0, "missing resource measurements");
      assert.ok(sizes.js + sizes.css <= 100 * 1024, "cold JS and CSS exceed 100 KiB");
      assert.ok(sizes.js + sizes.css < sizes.jsDecoded + sizes.cssDecoded, "expected an encoded response");
    }
    if (phase.endsWith("idle")) assert.equal(requests, 0);
    requests = api = 0;
    return operations.splice(0);
  };
}
