import type {
  ConnectorsDirectoryResult, ConnectorsWebhooksResult,
  ConnectorsDeliveriesResult, ConnectorsReceiptsResult,
} from "@campusos/api-client/admin";

type Directory = ConnectorsDirectoryResult;
type Hooks = ConnectorsWebhooksResult;
type Permission = Directory["bindings"][number] | Hooks["subscriptions"][number];
export type Collection = Directory["collections"][number];
export type Delivery = ConnectorsDeliveriesResult["items"][number];
export type Receipt = ConnectorsReceiptsResult["items"][number];
export type Kind = "mcp" | "message" | "webhook";
export const names = { mcp: "MCP", message: "消息查询", webhook: "Webhook" };
export interface Target {
  kind: Kind;
  id: string;
  label: string;
  digest?: string;
  destination?: string;
  idempotent?: boolean;
  permission?: Permission;
}

export function machines(data: Directory): Target[] {
  const rows: Target[] = [];
  for (const machine of data.machines) {
    for (const kind of ["mcp", "message"] as const) {
      const permission = data.bindings.find(row => row.machineId === machine.id && row.protocol === kind);
      rows.push({ kind, ...machine, permission });
    }
  }
  for (const row of data.bindings) {
    if (data.machines.some(m => m.id === row.machineId)) continue;
    if (row.protocol !== "message" && row.protocol !== "mcp") continue;
    rows.push({ kind: row.protocol, id: row.machineId, label: "已移出的机器", permission: row });
  }
  return rows;
}

export function hooks(data: Hooks): Target[] {
  const rows: Target[] = data.endpoints.map(endpoint => ({
    kind: "webhook", ...endpoint,
    permission: data.subscriptions.find(row => row.endpointId === endpoint.id),
  }));
  for (const row of data.subscriptions) {
    if (data.endpoints.some(endpoint => endpoint.id === row.endpointId)) continue;
    rows.push({ kind: "webhook", id: row.endpointId, label: "已移出的端点", permission: row });
  }
  return rows;
}

export function approved(item: Target, choices: Collection[]) {
  const p = item.permission;
  if (!item.digest || !p?.current || !p.enabled) return;
  const digest = "endpointDigest" in p ? p.endpointDigest : p.machineDigest;
  if (digest !== item.digest) return;
  return choices.find(c => c.id === p.collection.id && c.revision === p.collection.revision);
}

export function description(item: Target) {
  const p = item.permission;
  if (item.kind === "webhook") return item.idempotent ? "发送版本引用，可按投递编号重试" : "发送版本引用，仅尝试一次";
  if (item.kind === "message") return "按通道查找题名与出处" + (p?.current && "channel" in p ? " · " + p.channel : "");
  return p?.current && "allowRead" in p && p.allowRead ? "允许检索并读取原文" : "检索题名与出处";
}

export function selection(target: Target, choices: Collection[]) {
  const current = approved(target, choices);
  const grant = target.permission;
  return {
    collectionId: current?.id ?? "",
    channel: current && grant && "channel" in grant ? grant.channel : "",
    allowRead: !!(current && grant && "allowRead" in grant && grant.allowRead),
  };
}

export function channelValid(text: string) {
  return /^[A-Za-z0-9_.-]{1,64}$/.test(text);
}
