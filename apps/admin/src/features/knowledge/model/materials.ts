import type { KnowledgeManageCollectionsResult, KnowledgeManageMaterialsResult } from "@campusos/api-client/admin";
import { ApiError } from "@campusos/http-client";
import { errorMessage } from "../../../shared/api";

export type Collection = KnowledgeManageCollectionsResult["collections"][number];
export type Material = KnowledgeManageMaterialsResult["items"][number];

export const audiences = [
  { value: "selected", text: "指定成员", hint: "仅名单内的校园成员可阅读。名单为空时不向任何读者展示。" },
  { value: "campus", text: "校园成员", hint: "所有已登录的普通用户都能阅读。" },
  { value: "public", text: "公开访问", hint: "包含未登录访客，任何人均能阅读已发布内容。" },
];

export function audience(value: string) {
  return audiences.find(item => item.value === value) ?? audiences[0];
}
export function status(item: Material) {
  const current = item.publishedRevision;
  if (!current) return item.action === "withdraw" ? "已撤回" : "草稿";
  return current === item.revision ? "已发布" : "有新草稿 · 第 " + current + " 版仍在展示";
}

export function groupInput(name: string, scope: string, enabled: boolean, text: string, revision: number) {
  const members = scope === "selected" ? text.toLowerCase().split(/[\s,，]+/).filter(Boolean) : [];
  if (!name.trim()) throw new Error("请填写集合名称。");
  if (members.length > 200) throw new Error("每个集合最多可指定 200 位成员。");
  if (new Set(members).size !== members.length) throw new Error("成员编号重复，请删除多余的编号。");
  if (members.some(x => !/^[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12}$/.test(x))) {
    throw new Error("请检查成员编号，每行可填写一位。");
  }
  return { name: name.trim(), audience: scope, enabled, members: members.sort(), expectedRevision: revision };
}
export function describe(e: unknown) {
  if (e instanceof ApiError && e.message === "unavailable_member") return "有成员编号不存在或已停用，请核对名单。";
  if (e instanceof ApiError && e.message === "collections_full") return "资料集合已达 100 个，请使用现有集合。";
  return errorMessage(e);
}
export function reference(group: Collection) {
  return { id: group.id, revision: group.revision };
}
