import { ApiError } from "@campusos/http-client";
import type { InferenceManagementResult, InferenceRecordsResult } from "@campusos/api-client/admin";
import { errorMessage } from "../../../shared/api";

export type Management = InferenceManagementResult;
export type Target = Management["targets"][number];
export type Run = InferenceRecordsResult["items"][number];
export type Scene = Management["scene"];

export const states: Record<string, string> = {
  reserved: "已预留", sending: "发送中", unknown: "结果未知", cancelled: "发送前取消",
  discarded: "回答已丢弃", completed: "已完成", failed: "请求被拒绝",
};
export const reasons: Record<string, string> = {
  provider: "接收方拒绝", access: "授权变化", timeout: "超过时限",
  expired: "预留已过期", stopped: "请求已停止", interrupted: "送达情况不明",
};
export function active(data: Management) {
  const scene = data.scene;
  return data.targets.find(t => t.providerId === scene.providerId && t.modelId === scene.modelId && t.digest === scene.targetDigest);
}
export function explain(data: Management) {
  const target = active(data);
  if (data.invalidCatalog) return "运维目录格式有误，请联系运维人员检查管理模型配置。";
  if (!data.targets.length) return "尚未登记连接和模型，请由运维人员配置 CAMPUSOS_MODEL_CATALOG。";
  if (target && !target.ready || !data.targets.some(t => t.ready)) return "连接凭据缺失或无效，请联系运维人员检查令牌配置。";
  if (data.scene.modelId && !target) return "目标配置已变化，需要重新核对和批准。";
  if (!data.scene.enabled) return "场景尚未批准。选择连接和模型并设置限额后才能发送。";
  if (!data.available) return "当前场景不可用，请核对连接和输出上限。";
  if (!data.remaining) return "今日额度已用尽，次日 00:00 UTC 恢复。";
  if (data.running >= data.scene.concurrentLimit) return "并发已满，请等待现有请求结束。";
  return "";
}
export function message(err: unknown) {
  if (err instanceof ApiError) {
    const messages: Record<string, string> = {
      model_budget_exhausted: "今日额度已用尽，请在下一个 UTC 日再试。",
      model_busy: "并发已满，请等待当前请求完成。",
      model_unavailable: "当前批准的模型不可用，请核对连接和额度。",
      generation_stopped: "授权已变更，已停止交付回答。请核对运行记录。",
      generation_unconfirmed: "对方是否收到请求尚未确认，请核对运行记录，避免重复发送。",
      model_failed: "接收方拒绝了请求，请核对服务状态。",
    };
    if (messages[err.message]) return messages[err.message];
    if (err.status === 409) return "设置或运行状态已变化。请刷新后重新核对。";
  }
  return errorMessage(err);
}
