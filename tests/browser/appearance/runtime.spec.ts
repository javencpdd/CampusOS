import { strict as assert } from "node:assert";
import { randomUUID } from "node:crypto";
import { readFile } from "node:fs/promises";
import { test } from "node:test";
import { checkWidth, launch, login, logout, site } from "../helpers.ts";

test("风格包只加载选用的版本，失败回退并在退出时清除", async () => {
  const browser = await launch();
  try {
    const view = await browser.newPage({ viewport: { width: 1024, height: 840 }, colorScheme: "light" });
    view.setDefaultTimeout(8000);
    const errors: string[] = [];
    view.on("pageerror", e => errors.push(e.message));
    await view.goto(site.root + "/admin/");
    await login(view, site.admin);
    const base = site.root + "/api/admin/appearance";
    const pack = JSON.parse(await readFile(new URL("../../../examples/themes/river.json", import.meta.url), "utf8"));
    const create = await view.request.post(base + "/packs", { data: { commandId: randomUUID(), pack, baseRevision: 0 } });
    assert.equal(create.status(), 200);
    const { id } = await create.json();
    await view.goto(site.root);
    await login(view, site.author);
    const save = await view.request.put(site.root + "/api/space", { data: {
      commandId: randomUUID(), expectedRevision: 0, themeId: id, members: false, avatar: "keep", bio: "",
    } });
    assert.equal(save.status(), 200);
    const path = "**/api/appearance/edition?*";
    await view.route(path, route => route.fulfill({ json: { ...pack, tokens: { ...pack.tokens, accent: "url(https://outside.test)" } } }));
    const bad = view.waitForResponse(r => r.url().includes("/api/appearance/edition?"));
    await view.reload();
    await bad;
    await view.getByRole("region", { name: "帖子列表" }).waitFor();
    assert.equal(await view.locator("html").getAttribute("data-pack"), null);
    await view.unroute(path);
    await view.reload();
    await view.locator("html[data-pack=river]").waitFor();
    assert.equal(await view.evaluate(() => getComputedStyle(document.documentElement).getPropertyValue("--brand").trim()), "#264975");
    await checkWidth(view);
    await logout(view);
    assert.equal(await view.locator("html").getAttribute("data-pack"), null);
    assert.equal(await view.evaluate(() => document.documentElement.style.getPropertyValue("--tone")), "");
    assert.deepEqual(errors, []);
  } finally { await browser.close(); }
});
