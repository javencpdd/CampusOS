import { inject, onScopeDispose, ref, shallowRef, type InjectionKey } from "vue";
import { ApiError, commandId } from "@campusos/http-client";
import { errorMessage } from "./api";

export const unauthorized: InjectionKey<() => void> = Symbol("expired-session");

// Every page owns its visible data and cancels in-flight reads on exit.
export function useResource<T>(fetch: (signal: AbortSignal) => Promise<T>) {
  const expire = inject(unauthorized, () => {});
  let controller: AbortController | undefined;
  const data = shallowRef<T>();
  const loading = ref(false);
  const error = ref("");
  async function reload() {
    controller?.abort();
    const current = controller = new AbortController();
    loading.value = true;
    error.value = "";
    data.value = undefined;
    try {
      const next = await fetch(current.signal);
      if (!current.signal.aborted) data.value = next;
    } catch (err) {
      if (current.signal.aborted) return;
      if (err instanceof ApiError && err.status === 401) expire();
      else error.value = errorMessage(err);
    } finally {
      if (!current.signal.aborted) loading.value = false;
    }
  }
  onScopeDispose(() => controller?.abort());
  void reload();
  return { data, loading, error, reload };
}

// Generate a new key only on intent change. An ambiguous response can be
// retried with the exact same parameters until the form is dismissed.
export function commandForForm() {
  let key = "";
  let lastInput = "";
  return (input: object) => {
    const fingerprint = JSON.stringify(input);
    if (!key || fingerprint !== lastInput) {
      lastInput = fingerprint;
      key = commandId();
    }
    return key;
  };
}

export function useMutation(describe: (error: unknown) => string = errorMessage) {
  const expire = inject(unauthorized, () => {});
  const pending = ref(false);
  const problem = ref("");
  const controller = new AbortController();
  onScopeDispose(() => controller.abort());
  async function run(save: (signal: AbortSignal) => Promise<unknown>, done: () => void) {
    if (pending.value || controller.signal.aborted) return;
    problem.value = "";
    pending.value = true;
    try {
      await save(controller.signal);
      if (!controller.signal.aborted) done();
    } catch (err) {
      if (controller.signal.aborted) return;
      if (err instanceof ApiError && err.status === 401) expire();
      else problem.value = describe(err);
    } finally {
      pending.value = false;
    }
  }
  return { pending, problem, run };
}
