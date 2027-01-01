import type { CommunityManagedBoardsResult } from "@campusos/api-client/admin";
import { ApiError, commandId } from "@campusos/http-client";
import { errorMessage, type Client } from "../../../shared/api";

export type Board = CommunityManagedBoardsResult["boards"][number];
export type Row = {
  board: Board; key: string;
  state: "ready" | "saving" | "saved" | "failed" | "conflict";
  message?: string;
};

export function prepare(boards: Board[], enable: boolean): Row[] {
  return boards.filter(board => board.enabled !== enable)
    .map(board => ({ board, key: commandId(), state: "ready" }));
}

// Per-board commands keep the revision and idempotency key captured at
// confirmation. A lost response only retries that row. Conflicts need a
// new selection after reload, never a silent edit of the latest revision.
export async function applyChanges(api: Pick<Client,"communityEditBoard">, rows: Row[], enabled: boolean, signal: AbortSignal) {
  for (const row of rows) {
    if (signal.aborted) return;
    if (row.state !== "ready" && row.state !== "failed") continue;
    row.state = "saving";
    row.message = undefined;
    const { id, name, revision } = row.board;
    try {
      await api.communityEditBoard({ id }, { name, enabled, expectedRevision: revision, commandId: row.key }, { signal });
      row.state = "saved";
    } catch (error) {
      if (signal.aborted) return;
      if (error instanceof ApiError && [401, 403].includes(error.status)) throw error;
      if (error instanceof ApiError && [404, 409].includes(error.status)) {
        row.state = "conflict";
        row.message = "版块已变化，请刷新后重新选择。";
      } else {
        row.state = "failed";
        row.message = errorMessage(error);
      }
    }
  }
}
