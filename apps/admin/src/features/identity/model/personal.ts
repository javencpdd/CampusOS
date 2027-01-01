import type { IdentityConfigurePersonalInput, IdentityPersonalAccessResult } from "@campusos/api-client/admin";

export const limits = [
  ["readsPerMinute", "每分钟读取次数", 600],
  ["searchesPerMinute", "每分钟检索次数", 120],
  ["writesPerMinute", "每分钟写入次数", 120],
  ["concurrentDownloads", "并发下载数", 8],
  ["dailyBytes", "每日下载字节数", 10 * 1024 ** 3],
] as const;

export function settings(data: IdentityPersonalAccessResult): Omit<IdentityConfigurePersonalInput, "commandId"> {
  const { enabled, readsPerMinute, searchesPerMinute, writesPerMinute, concurrentDownloads, dailyBytes, revision } = data;
  return { enabled, readsPerMinute, searchesPerMinute, writesPerMinute, concurrentDownloads, dailyBytes, expectedRevision: revision };
}

export const reasons = {
  "lost-device": "设备遗失",
  "suspected-leak": "怀疑凭证泄露",
  "member-request": "成员主动申请",
} as const;
