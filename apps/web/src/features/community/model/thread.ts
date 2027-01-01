import { shallowRef } from "vue";
import { ApiError } from "@campusos/http-client";
import type { Thread } from "../api";

type State =
  | { phase: "loading" }
  | { phase: "unavailable" }
  | { phase: "error"; requestId: string }
  | { phase: "ready"; thread: Thread };

export function threadReader(read: (id: string, signal: AbortSignal) => Promise<Thread>, expire: () => void) {
  const state = shallowRef<State>({ phase: "loading" });
  let current: AbortController | undefined;

  function clear() {
    current?.abort();
    current = undefined;
    state.value = { phase: "loading" };
  }

  async function load(id: string) {
    clear();
    const task = new AbortController();
    current = task;
    try {
      const thread = await read(id, task.signal);
      if (task !== current) return;
      if (thread.id !== id) throw new Error("Unexpected post ID");
      state.value = { phase: "ready", thread };
    } catch (err) {
      if (task !== current) return;
      if (err instanceof ApiError && err.status === 401) {
        expire();
        return;
      }
      if (err instanceof ApiError && err.status === 404) {
        state.value = { phase: "unavailable" };
      } else {
        state.value = { phase: "error", requestId: err instanceof ApiError ? err.requestId : "" };
      }
    }
  }
  return { state, load, clear };
}
