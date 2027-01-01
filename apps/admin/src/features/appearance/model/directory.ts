import type { AppearanceDraftResult, AppearanceHistoryResult, AppearanceManageResult } from "@campusos/api-client/admin";
import { isTarget, targets, versionCode, type Pack, type Target, type Theme } from "@campusos/theme-schema";
import { ApiError } from "@campusos/http-client";
import { errorMessage } from "../../../shared/api";
export type Site = AppearanceManageResult;
export type Draft = AppearanceDraftResult;
export type Edition = AppearanceHistoryResult["items"][number];
export type Source = { pack: Pack; themeId?: string; baseRevision: number; draftRevision?: number };
export type Action = "enable" | "disable" | "remove" | "restore" | "rollback";
export type Decision =
  | { action: "select"; target: Target; item?: Theme }
  | { action: Action; item: Theme; revision?: number; version?: string };

export function current(site: Site, target: Target) {
  return (target === "web" ? site.themeId : target === "admin" ? site.adminThemeId : site.spaceThemeId) || "";
}
export function targetOf(item: { target?: string }): Target {
  return isTarget(item.target) ? item.target : "web";
}
export function targetLabel(item: { target?: string }) {
  return targets[targetOf(item)];
}
export function installed(site: Site, pack: Pack) {
  return site.themes.find(t => t.slug === pack.id && t.target === pack.target);
}
export function prepare(site: Site, pack: Pack): Source {
  const item = installed(site, pack);
  return { pack, themeId: item?.id, baseRevision: item?.revision ?? 0 };
}
export function blocker(site: Site, source: Source, publishing = true) {
  const { themeId, baseRevision, pack } = source;
  const item = installed(site, pack);
  if (item?.removed) return "此标识已卸载。请先在已卸载列表恢复，或用其他标识新建。";
  if (item?.id !== themeId || (item?.revision ?? 0) !== baseRevision) return "目录与编辑时的版本不一致。请导出副本，刷新后核对最新内容。";
  if (!publishing) return "";
  if (item && versionCode(pack.version) <= versionCode(item.latest ?? item.version ?? "")) return "版本号必须高于历史最高版本 " + (item.latest ?? item.version) + "。";
  if (!item && site.themes.filter(t => t.slug && !t.removed).length >= 64) return "已达到 64 个风格包的容量上限。请先卸载不用的风格包。";
  return "";
}

export function explain(error: unknown) {
  if (error instanceof ApiError) {
    if (error.status === 409) return "版本已变更、标识已占用或目录已满。请导出需要保留的内容，刷新后核对。";
    if (error.status === 404) return "此版本不可用。请刷新目录后核对。";
    if (error.status === 400) return "校验未通过。请核对格式、重复字段、版本及 PNG 图片，或使用开发工具检查文件。";
    if (error.status === 413) return "文件超出限制。风格包总大小不能超过 256 KiB。";
  }
  return errorMessage(error);
}
