import type { SecondhandReadResult } from "@campusos/api-client/web";
import type { StatusView, Verb } from "../../activities";

export const token = Symbol("listing");
export const conditions: Record<string, string> = { new: "全新", like_new: "几乎全新", good: "成色良好", fair: "有使用痕迹" };
export const methods: Record<string, string> = { in_person: "当面交接", campus_dropoff: "校内送达" };
const states: Record<string, string> = { available: "在售", reserved: "已预留", sold: "已成交", closed: "已下架" };
export const verbs: Record<string, Verb> = {
  reserve: { title: "预留物品", explanation: "请先与对方约定交接时间，预留后可取消。" },
  release: { title: "取消预留", explanation: "物品将恢复为在售状态。" },
  sell: { title: "标记成交", explanation: "请确认物品已经交接完成。", terminal: true },
  delist: { title: "下架物品", explanation: "下架后停止出售。", terminal: true },
};

// Convert decimal digits directly to fen. Do not round floating prices.
export function toFen(raw: string) {
  const match = /^(0|[1-9]\d{0,6})(?:\.(\d{1,2}))?$/.exec(raw.trim());
  if (!match) return undefined;
  const fen = Number(match[1] + (match[2] ?? "").padEnd(2, "0"));
  return fen <= 100_000_000 ? fen : undefined;
}
export function amount(fen: number) {
  return "¥" + Math.floor(fen / 100) + "." + (fen % 100).toString().padStart(2, "0");
}
export function status(value: SecondhandReadResult): StatusView {
  const { id, revision, threadRevision, state, actions, changedAt } = value;
  const note = state === "available" ? "请通过下方回复商议交接。" :
    state === "reserved" ? "卖家已为他人预留这件物品。" : "";
  return { id, revision, threadRevision, changedAt, actions, archived: state === "sold" || state === "closed", state: states[state] || "状态未知", note };
}
