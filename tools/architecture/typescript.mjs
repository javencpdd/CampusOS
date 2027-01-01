import { execFileSync } from "node:child_process";
import { existsSync, readFileSync, realpathSync } from "node:fs";
import { createRequire } from "node:module";
import path from "node:path";
import { fileURLToPath } from "node:url";

const ts = createRequire(new URL("../../apps/package.json", import.meta.url))("typescript");
const { parse } = createRequire(new URL("../../apps/web/package.json", import.meta.url))("vue/compiler-sfc");
const root = fileURLToPath(new URL("../../", import.meta.url));
const relative = file => path.relative(root, file).split(path.sep).join("/");
const options = new Map();
const app = file => /^(?:apps\/)?(web|admin|docs)\//.exec(file)?.[1];
const plugin = file => /^(?:examples\/)?plugins\/[^/]+/.exec(file)?.[0];
const feature = file => /^apps\/(?:web|admin)\/src\/features\/([^/]+)\//.exec(file)?.[1];

function compilerOptions(file) {
  const cfg = ts.findConfigFile(path.dirname(file), ts.sys.fileExists);
  if (!cfg || relative(cfg).startsWith("..")) return { moduleResolution: ts.ModuleResolutionKind.Bundler };
  if (!options.has(cfg)) {
    const { config, error } = ts.readConfigFile(cfg, ts.sys.readFile);
    if (error) throw new Error(cfg + ": " + error.messageText);
    const parsed = ts.parseJsonConfigFileContent(config, ts.sys, path.dirname(cfg), {}, cfg);
    options.set(cfg, parsed.options);
  }
  return options.get(cfg);
}

function resolve(from, value, settings) {
  const spec = value.split("?")[0];
  const source = path.resolve(root, from);
  const opts = settings ?? compilerOptions(source);
  const result = ts.resolveModuleName(spec, source, opts, ts.sys).resolvedModule;
  if (result) {
    const physical = relative(realpathSync(result.resolvedFileName));
    if (!physical.includes("node_modules/")) return physical;
  }
  // Vue SFCs, static resources and package exports from workspaces that
  // haven't been installed still have a physical boundary.
  let file;
  if (spec.startsWith(".")) file = path.resolve(path.dirname(source), spec);
  else if (spec.startsWith("/")) file = path.resolve(root, spec.slice(1));
  else {
    for (const [pattern, paths] of Object.entries(opts.paths ?? {})) {
      const [prefix, suffix = ""] = pattern.split("*");
      if (pattern.includes("*") ? (!spec.startsWith(prefix) || !spec.endsWith(suffix)) : pattern !== spec) continue;
      const match = spec.slice(prefix.length, spec.length - suffix.length);
      const pathsToTry = paths.map(p => path.resolve(opts.baseUrl ?? opts.pathsBasePath ?? root, p.replace("*", match)));
      file = pathsToTry.find(f => existsSync(f)) ?? pathsToTry[0];
      break;
    }
    if (!file && /^@campusos\/(admin|web|docs)(\/|$)/.test(spec)) file = path.join(root, "apps", spec.slice(10));
    if (!file && spec.startsWith("@campusos/") && !/^@campusos\/(sdk|plugin-sdk)(\/|$)/.test(spec)) {
      file = path.join(root, "packages", spec.slice(10));
    }
  }
  if (file) return relative(existsSync(file) ? realpathSync(file) : file);
  return undefined;
}

function violation(from, to) {
  if (to === undefined) return;
  if (to.startsWith("../")) return "import outside repository";
  if (plugin(from) && !to.startsWith("sdk/") && plugin(from) !== plugin(to)) return "plugin must use public SDK";
  if (from.startsWith("sdk/") && !to.startsWith("sdk/")) return "SDK imports host implementation";
  const api = /^packages\/api-client\/(?:src\/)?(web|admin|machine|personal-v1)(?:\/|$)/.exec(to)?.[1];
  if (app(from) && api && app(from) !== api) return "cross-audience API import";
  if (app(from) && app(to) && app(from) !== app(to)) return "cross-application import";
  if (from.startsWith("packages/") && (app(to) || plugin(to))) return "shared package imports application";
  if (from.startsWith("apps/") && /^(web|admin)\//.test(to)) return "modular application imports legacy code";
  if (!/^apps\/(web|admin)\/src\//.test(from)) return;
  if (from.includes("/src/shared/") && (feature(to) || to.includes("/src/app/"))) return "shared code imports application";
  if (feature(from) && to.includes("/src/app/")) return "feature imports application shell";
  if (feature(to) && feature(to) !== feature(from) && !/\/features\/[^/]+(?:\/index(?:\.ts)?)?$/.test(to)) {
    return "feature must be imported through index.ts";
  }
}

export function analyze(file, text, settings) {
  const failures = [];
  let count = 0;
  function inspect(value) {
    if (!value) {
      failures.push(file + ": non-literal import requires an explicit manifest");
      return;
    }
    count++;
    const to = resolve(file, value, settings);
    const error = violation(file, to);
    if (error) failures.push(file + " imports " + value + " (" + to + "): " + error);
  }
  function script(content, tsx) {
    const source = ts.createSourceFile(file, content, ts.ScriptTarget.Latest, true, tsx ? ts.ScriptKind.TSX : ts.ScriptKind.TS);
    for (const d of source.parseDiagnostics) failures.push(file + ": " + d.messageText);
    function visit(node) {
      let spec;
      if (ts.isImportDeclaration(node) || ts.isExportDeclaration(node)) spec = node.moduleSpecifier;
      if (ts.isImportEqualsDeclaration(node) && ts.isExternalModuleReference(node.moduleReference)) spec = node.moduleReference.expression;
      if (ts.isImportTypeNode(node) && ts.isLiteralTypeNode(node.argument)) spec = node.argument.literal;
      if (ts.isCallExpression(node) && (node.expression.kind === ts.SyntaxKind.ImportKeyword ||
          (ts.isIdentifier(node.expression) && node.expression.text === "require"))) {
        spec = node.arguments[0];
      }
      if (spec) inspect(ts.isStringLiteralLike(spec) ? spec.text : undefined);
      ts.forEachChild(node, visit);
    }
    ts.forEachChild(source, visit);
    for (const ref of source.referencedFiles) inspect(ref.fileName);
  }
  if (file.endsWith(".vue")) {
    const { descriptor, errors } = parse(text, { filename: file });
    for (const e of errors) failures.push(file + ": " + String(e));
    for (const block of [descriptor.script, descriptor.scriptSetup]) {
      if (!block) continue;
      if (block.src) inspect(block.src);
      else script(block.content, block.lang === "tsx" || block.lang === "jsx");
    }
  } else script(text, file.endsWith("tsx"));
  return { count, failures };
}

function run() {
  const list = execFileSync("git", ["ls-files", "-co", "--exclude-standard", "-z", "--",
    "*.ts", "*.mts", "*.cts", "*.tsx", "*.vue"], { cwd: root, encoding: "utf8", maxBuffer: 16 << 20 });
  let files = 0, production = 0, tests = 0;
  const failures = [];
  for (const file of list.split("\0")) {
    if (!file || !existsSync(path.resolve(root, file))) continue;
    const result = analyze(file, readFileSync(path.resolve(root, file), "utf8"));
    files++;
    if (/(^|\/)tests?\/|\.(test|spec)\./.test(file)) tests += result.count;
    else production += result.count;
    failures.push(...result.failures);
  }
  console.log("TypeScript/Vue: %d files, %d production and %d test imports", files, production, tests);
  if (!production || !tests) throw new Error("incomplete TypeScript source scan");
  if (failures.length) {
    console.error(failures.join("\n"));
    process.exitCode = 1;
  }
}

if (process.argv[1] === fileURLToPath(import.meta.url)) run();
