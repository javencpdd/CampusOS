import { inject, type InjectionKey } from "vue";
import type { createAdminAPI } from "@campusos/api-client/admin";
import { ApiError } from "@campusos/http-client";

export type Client = ReturnType<typeof createAdminAPI>;
export const clientKey: InjectionKey<Client> = Symbol("admin-api");

export function useClient() {
  const client = inject(clientKey);
  if (!client) throw new Error("Missing Admin API client");
  return client;
}

export function errorMessage(error: unknown) {
  if (!(error instanceof ApiError)) return "连接出现问题，请稍后重试。";
  const detail: Record<number, string> = {
    400: "请检查必填项、格式和长度。",
    401: "登录已过期，请重新登录。",
    403: "当前账号没有操作权限，请刷新授权范围。",
    404: "找不到可用的账号、版块或内容，请核对后重试。",
    409: "名称已占用或记录已更新，请刷新后核对。",
    413: "提交的内容过长，请缩短后重试。",
    429: "请求较多，请稍后重试。",
  };
  const text = detail[error.status] ?? "服务暂不可用，请重试或刷新确认。";
  return error.requestId && error.status >= 500 ? text + " 请求编号 " + error.requestId : text;
}
