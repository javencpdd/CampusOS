import type { AppearanceExportResult, AppearanceManageResult } from "@campusos/api-client/admin";
import { contrast } from "@campusos/design-tokens";

export type Pack = AppearanceExportResult;
export type Theme = AppearanceManageResult["themes"][number];
export const schema = "campusos.style-pack/v3";
export const engine = "3";
export const maxBytes = 256 * 1024;
export const targets = { web: "用户端", admin: "管理端", "personal-space": "个人空间" };
export type Target = keyof typeof targets;
export function isTarget(s: unknown): s is Target {
  return s === "web" || s === "admin" || s === "personal-space";
}

export const tokens = {
  mode: { light: "浅色", dark: "深色", system: "跟随系统" },
  font: { sans: "无衬线", serif: "宋体", editorial: "宋体标题" },
  size: { normal: "标准", large: "大字" },
  density: { compact: "紧凑", regular: "标准", airy: "宽松" },
  corners: { soft: "柔和", compact: "小圆角", square: "方正" },
  buttons: { rounded: "跟随圆角", pill: "胶囊" },
  shadow: { none: "无阴影", soft: "轻柔", raised: "清晰" },
  icons: { fine: "细线", regular: "标准", bold: "粗线" },
  motion: { none: "关闭", subtle: "轻微", lively: "活泼" },
};
export const widths = { narrow: "窄版", normal: "标准", wide: "宽版" };
export const choices = {
  web: {
    desktop: { campus: "三栏社区", portal: "校园门户", reader: "居中阅读", gallery: "画廊", forum: "经典论坛", stream: "动态信息流" },
    tablet: { split: "双栏", stack: "单栏" }, mobile: { dock: "底部导航", drawer: "抽屉导航" },
    regions: { boards: "版块导航", feed: "帖子列表", shortcuts: "快捷入口" },
  },
  admin: {
    desktop: { sidebar: "侧边导航", top: "顶部导航" }, tablet: { rail: "侧边栏", stack: "顶部导航" }, mobile: { drawer: "抽屉导航" },
    regions: { community: "社区治理", resources: "学习资源", system: "系统管理" },
  },
  "personal-space": {
    desktop: { center: "居中", split: "双栏" }, tablet: { stack: "单栏" }, mobile: { stack: "单栏" },
    regions: { bio: "简介", note: "留言", interests: "兴趣" },
  },
};
export const navigation = { community: "社区", knowledge: "知识", documents: "文档", inbox: "通知" };
export type NavKey = keyof typeof navigation;
export const surfaces = {
  texture: { plain: "纯色", grid: "方格", dots: "点阵", glow: "渐变" },
  hero: { campus: "钟楼", books: "图书馆", orbit: "星轨", minimal: "简约", poster: "海报" },
  list: { rows: "列表", cards: "图文卡片", compact: "紧凑论坛", masonry: "瀑布流", feature: "大图阅读" },
  reading: { normal: "标准", focus: "专注", roomy: "舒展" },
  profile: { portrait: "人物", postcard: "明信片", journal: "手记" },
  records: { lines: "分隔线", zebra: "斑马纹", cards: "卡片" },
};

export function versionCode(version: string) {
  if (!/^(0|[1-9]\d{0,2})\.(0|[1-9]\d{0,2})\.(0|[1-9]\d{0,2})$/.test(version)) return -1;
  return version.split(".").reduce((n, v) => n * 1000 + Number(v), 0);
}
export function nextVersion(version: string) {
  const n = versionCode(version) + 1;
  if (n < 1 || n > 999999999) return "";
  return [Math.floor(n / 1000000), Math.floor(n / 1000) % 1000, n % 1000].join(".");
}
function record(value: unknown, names: string[]): value is Record<string, unknown> {
  return !!value && typeof value === "object" && !Array.isArray(value) && Object.keys(value).every(k => names.includes(k));
}
function text(value: unknown, max: number) {
  return typeof value === "string" && value.trim() === value && !!value && Array.from(value).length <= max && !/[<>\uFFFD\p{C}\p{Z}]/u.test(value.replaceAll(" ", ""));
}
function choice(table: object, value: unknown) {
  return typeof value === "string" && Object.hasOwn(table, value);
}
function permutation(names: unknown, table: object) {
  const keys = Object.keys(table);
  return Array.isArray(names) && keys.length === names.length && keys.every(k => names.includes(k));
}
export function pngSource(value: unknown, limit = 144 * 1024) {
  return typeof value === "string" && value.length <= Math.ceil(limit / 3) * 4 &&
    value.length % 4 === 0 && /^iVBORw0KGgo[A-Za-z0-9+/]+={0,2}$/.test(value)
    ? "data:image/png;base64," + value : "";
}

// The Go SDK also verifies PNG contents, dimensions, duplicate JSON keys
// and byte budgets. Never construct style, component or URL names from input.
export function problems(value: unknown): string[] {
  if (!record(value, ["schema","engine","id","name","target","version","author","license","description","tokens","layout","surfaces","artwork","logo"]) ||
    value.schema !== schema || value.engine !== engine || !isTarget(value.target)) return ["文件结构、目标或引擎版本不兼容。"];
  const issues: string[] = [];
  if (typeof value.id !== "string" || !/^[a-z][a-z0-9-]{1,39}$/.test(value.id)) issues.push("包标识须为 2 至 40 位小写字母、数字或短横线，以字母开头。");
  if (!text(value.name,24) || !text(value.author,48) || !text(value.license,48) || (value.description !== undefined && value.description !== "" && !text(value.description,160))) issues.push("请核对名称、作者、许可和说明，去除两端空格与控制字符。");
  if (typeof value.version !== "string" || versionCode(value.version) < 0) issues.push("请使用三段版本号，每段 0 至 999，例如 1.0.0。");
  const t = value.tokens, l = value.layout, s = value.surfaces;
  if (!record(t, ["accent","night","highlight", ...Object.keys(tokens)]) ||
    !record(l, ["desktop","tablet","mobile","width","regions","navigation"]) ||
    !record(s, Object.keys(surfaces))) return ["缺少设计配置或包含未知字段。"];
  if (![t.accent,t.night,t.highlight].every(v => typeof v === "string" && /^#[0-9a-f]{6}$/.test(v))) {
    issues.push("颜色必须是小写的六位十六进制色值。");
  } else {
    if (contrast(String(t.accent), "#ffffff") < 6) issues.push("浅色主色与白色的对比度需达到 6:1。");
    if (contrast(String(t.night), "#192630") < 7) issues.push("深色主色与深色面板的对比度需达到 7:1。");
  }
  if (Object.entries(tokens).some(([k, v]) => !choice(v, t[k]))) issues.push("存在不支持的设计选项。");
  const options = choices[value.target];
  if (!choice(widths,l.width) || !choice(options.desktop,l.desktop) || !choice(options.tablet,l.tablet) ||
    !choice(options.mobile,l.mobile) || !permutation(l.regions,options.regions)) issues.push("请检查各设备的布局及区域顺序。");
  if (!choice(surfaces.texture, s.texture)) issues.push("背景纹理不受支持。");
  if (value.target === "web") {
    if (!permutation(l.navigation,navigation) || !choice(surfaces.hero,s.hero) || !choice(surfaces.list,s.list) ||
      !choice(surfaces.reading,s.reading) || s.records !== undefined || s.profile !== undefined) issues.push("用户端导航或页面样式无效。");
  } else if (value.target === "admin") {
    if (s.texture !== "plain" || !choice(surfaces.records,s.records) || s.hero !== undefined || s.list !== undefined || s.reading !== undefined || s.profile !== undefined ||
      value.artwork !== undefined || value.logo !== undefined || l.navigation !== undefined || l.width === "narrow" || t.motion === "lively") issues.push("管理端仅允许受控的导航和记录样式。");
  } else if (!choice(surfaces.profile,s.profile) || !choice(surfaces.hero,s.hero) || s.records !== undefined || s.list !== undefined || s.reading !== undefined || l.navigation !== undefined || value.logo !== undefined) {
    issues.push("个人空间包含不可用的设置。");
  }
  if (value.artwork !== undefined && !pngSource(value.artwork) || value.logo !== undefined && !pngSource(value.logo, 32 * 1024)) issues.push("图片无效或超出容量限制。");
  if (new TextEncoder().encode(JSON.stringify(value)).length > maxBytes) issues.push("风格包超过 256 KiB。");
  return issues;
}

export function accepted(value: unknown, target: Target): value is Pack {
  return problems(value).length === 0 && (value as Pack).target === target;
}
