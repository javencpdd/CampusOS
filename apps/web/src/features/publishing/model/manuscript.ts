import type { PublishingPublishInput, PublishingReadArticleResult } from "@campusos/api-client/web";
import type { LibraryFile } from "../../assets";

export type Blocks = PublishingPublishInput["blocks"];
export type Selection = PublishingPublishInput["files"][number] & {
  name: string; size: number; mediaType: string; caption: string; inline: boolean;
};
export type Manuscript = {
  title: string; blocks: Blocks; boardId: string; visibility: string;
  files: Selection[]; revision: number;
};
export const formats = [
  ["paragraph", "正文"], ["heading", "小标题"], ["quote", "引用"], ["bullet", "列表"], ["code", "代码块"],
] as const;

export function blank(): Manuscript {
  return { title: "", blocks: [{ kind: "paragraph", spans: [] }], boardId: "", visibility: "members", files: [], revision: 0 };
}

export function selected(file: LibraryFile): Selection {
  const { id, revision, name, mediaType, size } = file;
  return { objectId: id, objectRevision: revision, name, size, mediaType, caption: "", inline: mediaType.startsWith("image/") };
}
export function retained(file: PublishingReadArticleResult["files"][number]): Selection {
  const { id, ...metadata } = file;
  return { ...metadata, keepId: id };
}

export function content(input: Manuscript) {
  const files = input.files.map(({ keepId, objectId, objectRevision, caption, inline }) => ({
    ...(keepId ? { keepId } : { objectId, objectRevision }), caption: caption.trim(), inline,
  }));
  return { title: input.title.trim(), blocks: input.blocks, files };
}

export function measure(blocks: Blocks) {
  let spans = 0;
  const lines = blocks.map(block => {
    spans += block.spans.length;
    return block.spans.map(s => s.text + (s.link ? " <" + s.link + ">" : "")).join("");
  });
  const body = lines.join("\n");
  return { spans, length: Array.from(body).length, empty: !body.trim() };
}

export function problem(input: Manuscript, count: ReturnType<typeof measure>): string {
  if (!input.boardId) return "请选择版块。";
  if (!input.title.trim()) return "请输入标题。";
  if (Array.from(input.title.trim()).length > 160) return "标题最多 160 个字符。";
  if (count.empty) return "请输入正文。";
  if (count.length > 20000 || input.blocks.length > 300) return "正文含链接地址最多 20000 个字符、300 个段落。";
  if (count.spans > 2000) return "格式片段超过 2000 个，请减少格式切换。";
  if (input.files.length > 8 || input.files.some(f => Array.from(f.caption.trim()).length > 120)) {
    return "最多 8 个附件，每条说明最长 120 个字符。";
  }
  const bytes = new TextEncoder().encode(JSON.stringify(content(input))).length;
  if (bytes + 256 > 256 * 1024) return "文章结构超过提交上限，请减少格式或链接。";
  return "";
}
