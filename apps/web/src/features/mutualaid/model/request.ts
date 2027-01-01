import type { MutualaidReadResult } from "@campusos/api-client/web";
import type { StatusView, Verb } from "../../activities";

export const token = Symbol("aid-request");
export const categories: Record<string, string> = {
  request: "求助", offer: "提供帮助", volunteer: "志愿协作", resource_share: "资源分享",
};
const states: Record<string, string> = { open: "待参与", in_progress: "进行中", resolved: "已完成", closed: "已关闭" };
export const verbs: Record<string, Verb> = {
  accept: { title: "受理互助", explanation: "每项互助限一位参与人，发布人可以看到你的昵称。请在讨论区确认细节。" },
  release: { title: "解除受理", explanation: "解除后其他成员可以受理这项互助。" },
  resolve: { title: "完成互助", explanation: "请核对双方已完成约定事项。", terminal: true },
  close: { title: "关闭互助", explanation: "关闭后其他成员无法再受理。", terminal: true },
};
export function status(value: MutualaidReadResult): StatusView {
  const { id, revision, threadRevision, state, actions, changedAt } = value;
  const note = value.joined ? "你已参与此事项。" : value.participant ? "参与人 · " + value.participant :
    state === "open" ? "一位成员可以受理，发布人负责确认完成。" : "";
  return { id, revision, threadRevision, changedAt, actions, archived: state === "resolved" || state === "closed", state: states[state] || "状态未知", note };
}
