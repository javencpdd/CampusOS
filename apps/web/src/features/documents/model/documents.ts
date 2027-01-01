import { ApiError, commandFor } from "@campusos/http-client";
import type { DocumentsListResult } from "@campusos/api-client/web";
import type { Client } from "../../../shared/api";

export type DocumentItem = DocumentsListResult["items"][number];
export type Original = { id: string; revision: number };
export type Intent =
  | { type: "create"; file: Original; title: string }
  | { type: "rename"; item: DocumentItem; title: string }
  | { type: "replace"; item: DocumentItem; file: Original }
  | { type: "select" | "remove"; item: DocumentItem; version: number }
  | { type: "trash" | "restore" | "purge"; item: DocumentItem };

export function initialTitle(name: string): string {
  const stem = name.replace(/\.[^.]+$/, "").trim() || name;
  return Array.from(stem).slice(0, 100).join("");
}

export function describe(error: unknown) {
  if (!(error instanceof ApiError)) return "操作结果未确认，请重试或刷新核对。";
  if (error.message === "document_duplicate_file") return "这份原件已在文档中。可在版本记录中设为当前版本。";
  if (error.status === 400) return "请核对标题和原件选择。标题应为 1 到 100 个字符。";
  if ([403, 404, 409].includes(error.status)) return "文档或原件已变更，请刷新后核对。";
  return "操作结果未确认，请重试或刷新核对。";
}

// Only the selected ID and revision enter a command. Preserve the command
// key when retrying the same intent after a lost acknowledgement.
export function commands(api: Pick<Client, "documentsCreate" | "documentsRename" | "documentsReplace" |
  "documentsSelect" | "documentsRemove" | "documentsTrash" | "documentsPurge">) {
  const key = commandFor();
  return (intent: Intent, signal: AbortSignal) => {
    const { commandId } = key(intent);
    if (intent.type === "create") {
      const { id, revision } = intent.file;
      return api.documentsCreate({ commandId, title: intent.title.trim(), file: { id, revision } }, { signal });
    }
    const path = { id: intent.item.id };
    const change = { commandId, expectedRevision: intent.item.revision };
    switch (intent.type) {
      case "rename": return api.documentsRename(path, { ...change, title: intent.title.trim() }, { signal });
      case "replace": {
        const { id, revision } = intent.file;
        return api.documentsReplace(path, { ...change, file: { id, revision } }, { signal });
      }
      case "select": return api.documentsSelect(path, { ...change, version: intent.version }, { signal });
      case "remove": return api.documentsRemove(path, { ...change, version: intent.version }, { signal });
      case "purge": return api.documentsPurge(path, change, { signal });
      case "trash":
      case "restore": return api.documentsTrash(path, { ...change, trashed: intent.type === "trash" }, { signal });
    }
  };
}
