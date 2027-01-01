import { useRequest as request } from "@campusos/ui";
export { formatTime } from "@campusos/ui";
export { commandFor } from "@campusos/http-client";
import { ApiError } from "@campusos/http-client";
import type { createAPI, ModerationUserReviewDetailResult } from "@campusos/api-client/web";

type Client = ReturnType<typeof createAPI>;
export type Detail = ModerationUserReviewDetailResult;
export type ReviewAPI = import("@campusos/article-ui").ArticleAPI & {
  boards: Client["moderationUserReviewBoards"];
  queue: Client["moderationUserReviewQueue"];
  detail: Client["moderationUserReviewDetail"];
  decide: Client["moderationUserDecide"];
};

const states: Record<string, string> = {
  pending: "待处理", escalated: "已上报", dismissed: "已驳回", withdrawn: "已撤回",
  appealed: "申诉中", restored: "已恢复", upheld: "维持撤回",
};
const actions: Record<string, string> = {
  dismiss: "驳回举报", escalate: "上报管理员", withdraw: "撤回内容",
  restore: "恢复内容", uphold: "维持撤回", appeal: "提出申诉",
};
export const actionLabel = (name: string) => actions[name] ?? "未知处置";
export const stateLabel = (name: string) => states[name] ?? "状态已更新";
export const kindLabel = (kind: string) => kind === "reply" ? "回复" : "帖子";
export function describe(err: unknown): string {
  const status = err instanceof ApiError ? err.status : 0;
  if (status === 401) return "登录已过期，请重新登录。";
  if (status === 400 || status === 413) return "请检查输入内容和长度。";
  if (status === 403) return "当前账号没有处置权限，或需要回避此案件。请刷新权限。";
  if (status === 404) return "内容或版块已不可用，请返回列表。";
  if (status === 409) return "记录已变更或已提交，请刷新核对。";
  return "请求结果未确认，请重试或刷新后核对。";
}

export function useRequest(expired: () => void, stale: () => void = () => {}) {
  return request(expired, stale, describe);
}
