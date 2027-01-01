import type { CommunityManagedBoardsResult, ExtensionsDirectoryResult } from "@campusos/api-client/admin";
import { ApiError } from "@campusos/http-client";
import { errorMessage } from "../../../shared/api";

export type Directory = ExtensionsDirectoryResult;
export type Installation = Directory["installations"][number];
export type Package = Directory["packages"][number];
export type Board = CommunityManagedBoardsResult["boards"][number];
export type Action = "approve" | "enable" | "disable" | "upgrade" | "rollback" | "remove";
export const verbs: Record<Action, string> = {
  approve: "批准范围", enable: "启用", disable: "停用并撤销批准",
  upgrade: "升级", rollback: "回退", remove: "卸载",
};
export const labels: Record<string, string> = {
  disabled: "待审批", approved: "待启用", enabled: "已启用", isolated: "已隔离",
  completed: "已完成", discarded: "结果已丢弃", failed: "未完成",
};
export const reasons: Record<string, string> = {
  retired: "旧版成员插件已退役，无法启用。可清理旧实例并保留历史审计。",
  untrusted: "发布者不受信任，或签名与当前内容不一致。运行权限已撤销。",
};
export const terms: Record<string, string> = {
  pending: "待处理", appealed: "申诉中", escalated: "已上报", dismissed: "已驳回",
  withdrawn: "已撤下", restored: "已恢复", upheld: "维持原处理",
  "under-1h": "建案未满 1 小时", "one-24h": "建案 1 至 24 小时", "over-24h": "建案超过 24 小时",
  one: "1 次举报", "two-four": "2 至 4 次举报", "five-plus": "至少 5 次举报",
  "multiple-reports": "多次举报", "independent-review": "建议独立复核", backlog: "积压待办",
};

export function status(i: Installation) { return i.quarantine ? "isolated" : i.status; }
export function describe(rule: Package["rules"][number]) {
  const { state, countBand, ageBand } = rule.when;
  return [state, countBand, ageBand].flatMap(s => s ? [terms[s]] : []).join(" 且 ") + " → " + terms[rule.hint];
}
export function names(ids: string[], boards: Board[]) {
  return ids.map(id => boards.find(b => b.id === id)?.name ?? id).join("、") || "尚未授权";
}
export function versions(installation: Installation, current: Package, all: Package[], action: "upgrade" | "rollback") {
  return all.filter(p => {
    if (!p.trusted || p.publisher !== current.publisher || p.plugin !== current.plugin) return false;
    const order = p.version.localeCompare(current.version, "en", { numeric: true });
    return action === "upgrade" ? order > 0 : order < 0 && installation.previous.includes(p.id);
  });
}
export function issue(error: unknown) {
  if (error instanceof ApiError) {
    const messages: Record<string, string> = {
      untrusted_extension: "签名验证失败。请核对文件来源和运维登记的发布者公钥。",
      incompatible_extension: "包格式、协议或规则不受支持。请选择管理端专用的 .cosadmin 文件。",
      extension_scope_occupied: "所选版块已启用同类提示。请先停用冲突实例，或调整批准范围。",
      extension_limit: "管理目录已满，请清理不用的包或实例。",
    };
    if (messages[error.message]) return messages[error.message];
    if (error.status === 409) return "名称、版本或修订发生冲突。请刷新目录核对，已登记的版本不能替换内容。";
  }
  return errorMessage(error);
}
