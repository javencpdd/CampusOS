import type { KnowledgeCollectionsResult, KnowledgeResolveInput, KnowledgeSearchResult } from "@campusos/api-client/web";
export type Collection = KnowledgeCollectionsResult["collections"][number];
export type Source = KnowledgeResolveInput;
export type Hit = KnowledgeSearchResult["items"][number];
export function scope(audience: string) {
  if (audience === "public") return "公开";
  if (audience === "campus") return "校园";
  return "指定成员";
}

export function validate(raw: string) {
  const query = raw.trim().replace(/\s+/gu, " ");
  const length = Array.from(query).length;
  return { query, problem: length < 2 || length > 64 ? "请输入 2 至 64 个字符。" : "" };
}

// Render plain text and a single highlighted span. Search terms never
// become regular expressions or HTML.
export function parts(text: string, phrase: string) {
  const index = phrase ? text.toLowerCase().indexOf(phrase.toLowerCase()) : -1;
  if (index < 0) return { before: text, match: "", after: "" };
  const end = index + phrase.length;
  if (text.slice(index, end).toLowerCase() !== phrase.toLowerCase()) return { before: text, match: "", after: "" };
  return { before: text.slice(0, index), match: text.slice(index, end), after: text.slice(end) };
}
