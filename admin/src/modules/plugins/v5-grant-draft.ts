import {
  compareExactNumbers,
  exactNumberText,
  ExactJSONNumber,
} from "../../../../sdk/typescript/src/exact-json";
import type { ConfigEntry } from "./v5-config";
import {
  grantExpirySnapshot,
  initialGrantExpiry,
  resolveGrantExpiry,
} from "./v5-grant-expiry";
import { sameConsumption } from "./v5-lifecycle";

export const resourceKeys = [
  "cpu_millis",
  "memory_mb",
  "storage_bytes",
  "max_concurrency",
  "timeout_ms",
];
export const resourceLabels: Record<string, string> = {
  cpu_millis: "CPU 毫秒",
  memory_mb: "内存 MB",
  storage_bytes: "存储字节",
  max_concurrency: "并发上限",
  timeout_ms: "超时毫秒",
};

export function savedGrantDraft(item: ConfigEntry) {
  const { manifest } = item.release;
  const grant = item.grant;
  return {
    capabilities: (manifest.consumes || []).map(
      (consume) =>
        grant?.consumes?.some((approved: unknown) =>
          sameConsumption(approved, consume),
        ) || false,
    ),
    resources: !!grant?.host_resources,
    limits: Object.fromEntries(
      resourceKeys.map((key) => [
        key,
        manifest.host_resources
          ? exactNumberText(
              grant?.host_resources?.[key] ?? manifest.host_resources[key],
            )
          : "",
      ]),
    ),
    targets: [...(grant?.host_resources?.network_targets || [])],
    expiry: initialGrantExpiry(grant),
    reason: "",
  };
}

export type GrantDraft = ReturnType<typeof savedGrantDraft>;

export function grantDraftSnapshot(draft: GrantDraft) {
  return JSON.stringify({
    ...draft,
    targets: [...draft.targets].sort(),
    expiry: grantExpirySnapshot(draft.expiry),
  });
}

export function buildGrantCommand(item: ConfigEntry, draft: GrantDraft) {
  const { manifest } = item.release;
  const expires = resolveGrantExpiry(draft.expiry, item.grant);
  let resources: Record<string, unknown> | undefined;
  if (draft.resources && manifest.host_resources) {
    resources = { network_targets: [...draft.targets] };
    for (const key of resourceKeys) {
      const value = draft.limits[key];
      if (
        !/^[1-9][0-9]*$/.test(value || "") ||
        compareExactNumbers(value, manifest.host_resources[key]) > 0
      )
        throw Error(`${resourceLabels[key]}必须为正整数且不超过声明上限。`);
      resources[key] = new ExactJSONNumber(value);
    }
    if (
      draft.targets.some(
        (target) => !manifest.host_resources.network_targets.includes(target),
      )
    )
      throw Error("网络目标不在声明范围。");
  }
  return {
    kind: "grant",
    approved: true,
    reason: draft.reason.trim(),
    expires_at_ms: String(expires),
    expected_revision: item.grant?.revision || "0",
    consumes: (manifest.consumes || []).filter(
      (_, index) => draft.capabilities[index],
    ),
    ...(resources ? { host_resources: resources } : {}),
  };
}
