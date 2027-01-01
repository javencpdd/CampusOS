import { shallowRef } from "vue";
import { ApiError } from "@campusos/http-client";
import type { Board, Page, Query, listing } from "../api";

type State =
  | { phase: "loading" }
  | { phase: "error"; invalid: boolean; requestId: string }
  | { phase: "ready"; boards: Board[]; page: Page };

export function listReader(source: ReturnType<typeof listing>, expire: () => void) {
  const state = shallowRef<State>({ phase: "loading" });
  let current: AbortController | undefined;

  function clear() {
    current?.abort();
    current = undefined;
    state.value = { phase: "loading" };
  }

  async function load(query: Query) {
    clear();
    const task = new AbortController();
    current = task;
    try {
      const [boards, page] = await Promise.all([
        source.boards(task.signal), source.page(query, task.signal),
      ]);
      if (task !== current) return;
      if (query.boardId && !boards.some(board => board.id === query.boardId)) {
        state.value = { phase: "error", invalid: true, requestId: "" };
        return;
      }
      state.value = { phase: "ready", page, boards };
    } catch (err) {
      if (task !== current) return;
      task.abort();
      if (err instanceof ApiError && err.status === 401) return expire();
      state.value = {
        phase: "error", invalid: err instanceof ApiError && err.status === 400,
        requestId: err instanceof ApiError ? err.requestId : "",
      };
    }
  }
  return { state, load, clear };
}
