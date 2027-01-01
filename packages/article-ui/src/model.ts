import type { createAPI, PublishingReadArticleResult } from "@campusos/api-client/web";

type Client = ReturnType<typeof createAPI>;
export type ArticleAPI = {
  article: Client["publishingReadArticle"];
  attachment: Client["publishingReadAttachment"];
};
export type Article = PublishingReadArticleResult;
export type Attachment = Article["files"][number];

export function validURL(value: string): boolean {
  if (!value.startsWith("https://") || /[\\\s\p{Cc}\p{Cf}]/u.test(value) ||
      new TextEncoder().encode(value).length > 2048) return false;
  const authority = value.slice(8).split(/[/?#]/, 1)[0];
  if (!authority || authority.includes("@") || authority.endsWith(":")) return false;
  try {
    const url = new URL(value);
    return url.protocol === "https:" && !!url.hostname && !url.username && !url.password && url.port !== "0";
  } catch { return false; }
}
