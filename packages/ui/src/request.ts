import { onScopeDispose, ref } from "vue";
import { ApiError } from "@campusos/http-client";

const date = new Intl.DateTimeFormat("zh-CN", { dateStyle: "medium", timeStyle: "short" });
export const formatTime = (value: string) => date.format(new Date(value));

function describeRequest(err: unknown): string {
  const status = err instanceof ApiError ? err.status : 0;
  if (status === 400 || status === 413) return "请检查输入内容和长度。";
  if (status === 403) return "当前账号没有操作权限。";
  if (status === 404) return "内容已不可用，请刷新后查看。";
  if (status === 409) return "内容已变更，请刷新后再试。";
  return "请求结果未确认，请重试或刷新后核对。";
}

// Replace the previous read, ignore responses after leaving the view
// and let the caller discard stale records on access or version changes.
export function useRequest(expired: () => void, stale: (status: number) => void = () => {}, describe: (err: unknown) => string = describeRequest) {
  const loading = ref(false);
  const error = ref("");
  let pending: AbortController | undefined;
  function cancel() {
    pending?.abort();
    pending = undefined;
    loading.value = false;
    error.value = "";
  }
  onScopeDispose(cancel);
  async function run<T>(fetch: (signal: AbortSignal) => Promise<T>, received: (value: T) => void) {
    cancel();
    const controller = pending = new AbortController();
    loading.value = true;
    try {
      const result = await fetch(controller.signal);
      if (!controller.signal.aborted) received(result);
    } catch (err) {
      if (controller.signal.aborted) return;
      if (err instanceof ApiError && err.status === 401) expired();
      else {
        if (err instanceof ApiError && [403, 404, 409].includes(err.status)) stale(err.status);
        error.value = describe(err);
      }
    } finally {
      if (!controller.signal.aborted) loading.value = false;
    }
  }
  return { run, error, loading, cancel };
}

export function formatBytes(bytes: number): string {
  const units = ["B", "KiB", "MiB", "GiB", "TiB", "PiB"];
  const size = Math.max(0, bytes);
  const index = size ? Math.min(Math.floor(Math.log2(size) / 10), units.length - 1) : 0;
  return Number((size / 1024 ** index).toFixed(index === 0 ? 0 : 2)) + " " + units[index];
}
