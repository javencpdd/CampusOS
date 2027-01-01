import { test } from "node:test";
import { strict as assert } from "node:assert";
import { analyze } from "./typescript.mjs";

const app = "apps/web/src/app/unused.ts";
const feature = "apps/web/src/features/community/unused.ts";

for (const [name, file, source, error] of [
  ["admin through dynamic import", app, 'const f = () => import("../../../admin/src/a.vue")', "cross-application"],
  ["admin client from web", app, 'import { createAdminAPI } from "@campusos/api-client/admin"', "cross-audience"],
  ["machine client from web", app, 'import("@campusos/api-client/machine")', "cross-audience"],
  ["web client from admin", "apps/admin/src/app/unused.ts", 'import "@campusos/api-client/web"', "cross-audience"],
  ["admin package", app, 'export * from "@campusos/admin/src/session"', "cross-application"],
  ["Vue setup", "apps/web/src/app/unused.vue", '<script setup lang="ts">import Panel from "../../../admin/src/panel.vue"</script>', "cross-application"],
  ["Vue external", "apps/web/src/app/unused.vue", '<script src="../../../admin/src/a.ts"></script>', "cross-application"],
  ["plugin host", "plugins/sample/ui/init.ts", 'import type { A } from "../../../apps/web/src/app/session"', "public SDK"],
  ["plugin package", "plugins/sample/init.ts", 'const { A } = require("@campusos/api-client")', "public SDK"],
  ["application into shared", "packages/ui/src/x.ts", 'type App = import("../../../apps/web/src/app/session").App', "shared package"],
  ["shared into application", "apps/web/src/shared/x.ts", 'import "../app/session"', "shared code"],
  ["feature internals", feature, 'export * from "../identity/SignIn.vue"', "index.ts"],
  ["computed path", feature, "import(name)", "non-literal"],
  ["public index", feature, 'import { SignIn } from "../identity"'],
  ["public SDK", "plugins/sample/index.ts", 'import { Client } from "../../sdk/typescript/src/index"'],
  ["local page", feature, 'const item = () => import("./pages/ThreadDetailPage.vue")'],
  ["comment", app, '/* import "@campusos/admin" */'],
]) {
  test(name, () => {
    const { failures } = analyze(file, source);
    if (error) {
      assert.equal(failures.length, 1, failures.join("\n"));
      assert.ok(failures[0].includes(error), failures[0]);
    } else assert.deepEqual(failures, []);
  });
}
test("tsconfig alias cannot bypass application checks", () => {
  const options = { baseUrl: process.cwd(), paths: { "@/*": ["apps/web/src/*"] } };
  const result = analyze(app, 'import type { A } from "@/../../admin/src/a.vue"', options);
  assert.match(result.failures.join("\n"), /cross-application/);
});
