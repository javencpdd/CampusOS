import type { Delivery } from "./directory";

const progress: Record<string, string> = {
  queued: "等待投递", accepted: "网关已接收", discarded: "已取消",
  pending: "等待投递", sending: "发送中", retry: "等待重试",
  skipped: "已跳过", sent: "已送达", unknown: "待核对",
};
const reason: Record<string, string> = {
  expired: "租约到期", inactive: "批准或资料已失效", status: "接收方未确认",
  interrupted: "发送中断", unconfirmed: "未收到确认", recovery: "恢复后隔离",
};
export function deliveryStatus(item: Pick<Delivery, "state" | "resolution">) {
  if (item.resolution === "processed") return "已核对 · 对方已处理";
  if (item.resolution === "absent") return "已核对 · 对方未处理";
  return progress[item.state] ?? "状态未知";
}
export function attemptReason(code: string) {
  return reason[code] || "";
}
export const operations: Record<string, string> = { search: "MCP 检索", open: "MCP 原文", message: "消息查询" };
