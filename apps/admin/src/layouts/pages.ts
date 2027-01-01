import type { SymbolName } from "@campusos/icons";

export type Page = { to: string; title: string; icon: SymbolName; group: string; keywords?: string };
const pages: Page[] = [
  { to: "/boards", title: "版块管理", icon: "grid", group: "community" },
  { to: "/review", title: "举报审核", icon: "review", group: "community" },
  { to: "/assets", title: "原件与容量", icon: "folder", group: "resources" },
  { to: "/terms", title: "学期校历", icon: "calendar", group: "resources" },
  { to: "/knowledge", title: "官方资料", icon: "book", group: "resources" },
  { to: "/registration", title: "注册设置", keywords: "账号 邮箱 验证码 邮件 网关", icon: "user", group: "system" },
  { to: "/personal-access", title: "个人 API", keywords: "设备 密钥 授权", icon: "shield", group: "system" },
  { to: "/roles", title: "角色授权", icon: "shield", group: "system" },
  { to: "/appearance", title: "站点外观", icon: "palette", group: "system" },
  { to: "/extensions", title: "管理插件", keywords: "插件 扩展 管理包 审批 举报提示", icon: "extensions", group: "system" },
  { to: "/inference", title: "AI 模型", keywords: "AI 模型 服务商 连接 试用 手工草拟", icon: "inference", group: "system" },
  { to: "/connectors", title: "外部连接", icon: "connectors", group: "system" },
  { to: "/operations", title: "运维总览", icon: "operations", group: "system" },
  { to: "/architecture", title: "数据架构", icon: "architecture", group: "system" },
];

export function matchesPage(page: Page, group: string, query: string) {
  const terms = query.normalize("NFKC").trim().toLowerCase().split(/\s+/);
  const labels = [page.title, group, page.keywords ?? ""].map(text => text.normalize("NFKC").toLowerCase());
  return terms.every(term => labels.some(text => text.includes(term) || text.replace(/\s/g, "").includes(term)));
}

export function availablePages(owner: boolean, reviewer: boolean) {
  if (owner) return pages;
  return reviewer ? pages.filter(p => p.to === "/review") : [];
}
