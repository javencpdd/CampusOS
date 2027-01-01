import { ApiError, commandFor } from "@campusos/http-client";
import type { DocumentsListResult, KnowledgeDocumentChoiceResult } from "@campusos/api-client/web";

export type Document = DocumentsListResult["items"][number];
export type Choice = KnowledgeDocumentChoiceResult;
export type Mode = "off" | "title" | "text";

export function canSearchText(file: Pick<Document["current"], "mediaType" | "size">) {
  return file.mediaType === "text/plain" && file.size <= 256 * 1024;
}

export function currentMode(choice: Choice, revision: number): Mode {
  if (choice.documentRevision !== revision) return "off";
  return choice.mode === "title" || choice.mode === "text" ? choice.mode : "off";
}

export function makeSelection() {
  const key = commandFor();
  return (choice: Choice, revision: number, mode: Mode) => {
    // Preserve the old document revision on withdrawal, even after a rename.
    const documentRevision = mode === "off" ? choice.documentRevision : revision;
    const intent = { expectedRevision: choice.revision, documentRevision, mode };
    const { commandId } = key({ id: choice.id, ...intent });
    return { ...intent, commandId };
  };
}

export function explain(error: unknown) {
  if (error instanceof ApiError) {
    if (error.message === "document_index_full") return "最多可选择 32 份文档。请先在校园知识中撤回部分选择。";
    if (error.message === "text_index_unavailable") return "当前文件只支持检索标题。";
    if ([403, 404, 409].includes(error.status)) return "文档或选择已更改，请刷新后核对。";
  }
  return "尚未确认保存结果，请重试或刷新核对。";
}
