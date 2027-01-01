// Build a self-contained, offline author kit without copying the host's
// go.mod, node_modules, configuration or any installed site's data.
import { execFileSync } from "node:child_process";
import { createRequire } from "node:module";
import { fileURLToPath, pathToFileURL } from "node:url";
import { mkdtempSync, mkdirSync, readFileSync, writeFileSync, copyFileSync, readdirSync, rmSync, renameSync } from "node:fs";
import { tmpdir } from "node:os";
import { dirname, join } from "node:path";
import { strict as assert } from "node:assert";

const root = fileURLToPath(new URL("../../", import.meta.url));
const work = mkdtempSync(join(tmpdir(), "campusos-theme-"));
const kit = join(work, "kit");
const output = join(root, "build");
const verify = process.argv.includes("--test");
const requireUI = createRequire(new URL("../../apps/admin/package.json", import.meta.url));
const requireTest = createRequire(new URL("../../tests/browser/package.json", import.meta.url));
const env = { ...process.env, GOWORK:"off", GOTOOLCHAIN:"local", GOPROXY:"off", GOSUMDB:"off", GOFLAGS:"" };
// Pin the toolchain selected by the repository before leaving its module.
// Some hosts have an older launcher and a local Go 1.25 toolchain cache.
const goRoot = execFileSync("go",["env","GOROOT"],{cwd:root, encoding:"utf8",
  env:{...process.env,GOPROXY:"off",GOWORK:"off"} }).trim();
const compiler = join(goRoot,"bin",process.platform === "win32" ? "go.exe" : "go");
function go(cwd, ...args) {
  return execFileSync(compiler, args, { cwd, env, encoding:"utf8", stdio:["ignore","pipe","inherit"] }).trim();
}
function put(rel, body) {
  const destination = join(kit, rel);
  mkdirSync(dirname(destination), { recursive:true });
  writeFileSync(destination, body, { flag:"wx" });
}
function copy(rel, dest = rel) { put(dest, readFileSync(join(root,rel))); }

async function reader() {
  const { build } = await import(pathToFileURL(join(dirname(requireUI.resolve("vite/package.json")),"dist/node/index.js")).href);
  const { default:vue } = await import(pathToFileURL(join(dirname(requireUI.resolve("@vitejs/plugin-vue")), "index.mjs")).href);
  execFileSync("pnpm", ["--filter","@campusos/admin","exec","vue-tsc","--noEmit","-p","../../packages/theme-preview/tsconfig.standalone.json"],
    { cwd:join(root,"apps"), stdio:"inherit" });
  const preview = join(root,"packages/theme-preview");
  const built = await build({
    root:preview, configFile:false, publicDir:false, logLevel:"warn",
    plugins:[vue()], define: { "process.env.NODE_ENV":JSON.stringify("production") },
    build:{ write:false, minify:"esbuild", cssCodeSplit:false,
      lib:{ entry:join(preview,"standalone/index.ts"), formats:["iife"], name:"CampusTheme" } },
  });
  const files = [built].flat().flatMap(output => output.output);
  const js = files.find(f => f.type==="chunk")?.code;
  const css = files.find(f => f.type==="asset" && f.fileName.endsWith(".css"))?.source;
  assert.ok(js && css && files.length===2 && !/<\/script/i.test(js) && !/<\/style/i.test(css));
  put("tools/theme/viewer/reader.js",js);
  put("tools/theme/viewer/reader.css",css);
  put("tools/theme/embedded.go",[
    "package main", "", 'import _ "embed"', "",
    "//go:embed viewer/reader.js","var js string","",
    "//go:embed viewer/reader.css","var css string","",
    "func init() { readerJS, readerCSS = js, css }","",
  ].join("\n"));
}
async function check(cwd, binary) {
  console.log(go(cwd,"test","-count=1","./..."));
  const cli = (...args) => execFileSync(join(cwd,binary),args,{ cwd,env,stdio:"inherit" });
  const { chromium } = requireTest("playwright-core");
  const browser = await chromium.launch({headless:true,executablePath:process.env.CAMPUSOS_BROWSER || undefined});
  try {
    for (const [target, selector] of [["web",".home-grid"],["admin","[data-workspace]"],["personal-space","[data-card]"]]) {
      cli("init","-id","my-theme","-target",target,"-out","source-"+target);
      cli("validate","-in","source-"+target);
      cli("build","-in","source-"+target,"-out",target+".json");
      cli("unpack","-in",target+".json","-out","check-"+target);
      cli("build","-in","check-"+target,"-out","copy-"+target+".json");
      assert.deepEqual(readFileSync(join(cwd,target+".json")),readFileSync(join(cwd,"copy-"+target+".json")));
      cli("preview","-in",target+".json","-out",target+".html");
      const page = await browser.newPage({viewport:{width:1366,height:930},offline:true});
      const errors=[];
      page.setDefaultTimeout(8000);
      page.on("request",r=>{ if (!r.url().startsWith("file:")) errors.push(r.url()); });
      page.on("pageerror",e=>errors.push(e.message));
      page.on("console",m=>{ if (m.type()==="error") errors.push(m.text()); });
      await page.goto(pathToFileURL(join(cwd,target+".html")).href);
      await page.locator(selector).first().waitFor();
      await page.getByRole("button",{name:"预览手机"}).click();
      await page.getByLabel("预览模式").selectOption("both");
      assert.equal(await page.locator("[data-device=mobile]").count(),2);
      if(process.env.CAMPUSOS_SCREENSHOTS) {
        mkdirSync(process.env.CAMPUSOS_SCREENSHOTS,{recursive:true});
        await page.screenshot({path:join(process.env.CAMPUSOS_SCREENSHOTS,"offline-"+target+".png")});
      }
      assert.deepEqual(errors,[]);
      await page.close();
    }
  } finally { await browser.close(); }
}
try {
  put("go.mod","module github.com/campusos/CampusOS\n\ngo 1.25.0\n");
  for (const rel of ["sdk/theme","tools/theme"]) {
    for (const file of readdirSync(join(root,rel))) {
      if (/^[a-z_]+\.go$/.test(file)) copy(join(rel,file));
    }
  }
  copy("tools/theme/preview.html");
  copy("LICENSE");
  copy("packages/theme-preview/node_modules/vue/LICENSE","LICENSE-Vue.txt");
  copy("sdk/theme/README.md","README.md");
  copy("examples/themes/river.json");
  for (const name of ["manifest","tokens","layout","surfaces"]) copy("examples/themes/river/"+name+".json");
  await reader();
  const [platform,arch] = go(kit,"env","GOOS","GOARCH").split(/\r?\n/);
  const binary = "campusos-theme" + (platform==="windows" ? ".exe" : "");
  go(kit,"build","-trimpath","-buildvcs=false","-o",binary,"./tools/theme");
  const name = "campusos-theme-v3-"+platform+"-"+arch+".zip";
  const archive = join(work,name);
  const unpacked = join(work,"unpacked");
  execFileSync("python3",[join(root,"tools/theme/archive.py"),kit,archive,...(verify ? [unpacked] : [])]);
  if (verify) await check(unpacked,binary);
  mkdirSync(output,{recursive:true});
  const tmp = join(output,"."+name+"."+process.pid);
  copyFileSync(archive,tmp);
  renameSync(tmp,join(output,name));
  console.log("build/"+name);
} finally {
  rmSync(work,{recursive:true,force:true});
}
