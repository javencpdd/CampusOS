import type { NotificationsListResult } from "@campusos/api-client/web";
import type { RouteLocationRaw } from "vue-router";

export type Notice = NotificationsListResult["items"][number];

export function heading(item: Notice) {
  switch (item.kind) {
    case "aid":
      if (item.state === "in_progress") return "有人受理了你的互助";
      if (item.state === "resolved") return "参与的互助已完成";
      if (item.state === "open") return "互助已解除受理";
      return "互助进度更新";
    case "reply": return "有人回复了你的帖子";
    case "like": return item.replyId ? "有人赞了你的回复" : "有人赞了你的帖子";
    case "decision": return "你的内容有了处理结果";
    case "report": return "你的举报已有结果";
    default: return "新的通知";
  }
}

export function target(item: Notice): RouteLocationRaw | undefined {
  if (item.kind === "decision" || item.kind === "report") {
    return { name: "my-cases", query: { view: item.kind === "decision" ? "actions" : "reports" } };
  }
  if (!item.threadId || !item.title || !["like", "reply", "aid"].includes(item.kind)) return;
  return { name: "thread", params: { id: item.threadId }, query: { replyId: item.replyId } };
}
