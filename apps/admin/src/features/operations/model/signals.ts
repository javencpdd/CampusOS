import type { OperationsOverviewResult } from "@campusos/api-client/admin";

export type Overview = OperationsOverviewResult;
type Queue = Overview["queues"][number];
type Request = Overview["requests"][number];

export const consumers: Record<string, string> = {
  knowledge: "检索索引", notifications: "站内通知", connectors: "外部连接",
};

export function backlog(queues: Queue[]) {
  return queues.reduce((result, item) => ({
    total: result.total + item.ready + item.leased,
    oldest: Math.max(result.oldest, item.oldestSeconds),
    dead: result.dead + item.dead,
  }), { total: 0, oldest: 0, dead: 0 });
}

export function age(seconds: number) {
  if (seconds < 60) return seconds + " 秒";
  if (seconds < 3600) return Math.floor(seconds / 60) + " 分钟";
  if (seconds < 86400) return Math.floor(seconds / 3600) + " 小时";
  return Math.floor(seconds / 86400) + " 天";
}

export function inspection(assets: Overview["assets"]) {
  if (!assets.enabled) return { text: "未启用原件", issue: false };
  if (!assets.available) return { text: "原件目录不可用", issue: true };
  const report = assets.latest[0];
  if (!report) return { text: "暂无对账记录", issue: false };
  const count = report.missing + report.corrupt + report.untracked + report.quotaDrift + report.brokenBindings;
  if (count) return { text: `发现 ${count} 项差异`, issue: true };
  if (report.pending) return { text: `对账时有 ${report.pending} 项未完成`, issue: true };
  return { text: "上次核对一致", issue: false };
}

export function requests(rows: Request[], search: string) {
  const key = search.trim().toLowerCase();
  return rows.filter(r => r.operation.toLowerCase().includes(key))
    .sort((a, b) => b.serverErrors - a.serverErrors || b.p95Us - a.p95Us || a.operation.localeCompare(b.operation));
}

export function millis(us: number) {
  if (us > 0 && us < 10) return "<0.01";
  return (us / 1000).toFixed(2);
}
