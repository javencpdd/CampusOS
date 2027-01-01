import { ref } from "vue";
import { ApiError } from "@campusos/http-client";
import type { publish } from "../api";
import type { createDraft } from "./draft";

export function publisher(
  draft: ReturnType<typeof createDraft>,
  send: ReturnType<typeof publish>,
  open: (id: string) => void,
  expire: () => void,
) {
  const busy = ref(false);
  const message = ref("");
  let pending: AbortController | undefined;
  let closed = false;
  function close() {
    closed = true;
    pending?.abort();
    pending = undefined;
  }

  async function submit() {
    if (busy.value || closed) return;
    busy.value = true;
    message.value = "";
    const task = new AbortController();
    pending = task;
    try {
      const post = draft.prepare();
      const result = await send(post, task.signal);
      if (closed || pending !== task) return;
      if (!result.id || result.revision < 1) throw new Error("Missing publication receipt");
      draft.clear();
      open(result.id);
    } catch (err) {
      if (closed || pending !== task) return;
      const status = err instanceof ApiError ? err.status : 0;
      if (status === 401) return expire();
      const reason = status === 400 || status === 413 ? "请检查版块、标题、正文和标签长度。"
        : status === 403 ? "当前账号没有发布权限。"
        : status === 404 ? "版块已停用，请重新选择版块。"
        : status === 409 ? "这次提交已用于其他内容，请在我的帖子中核对。"
        : "尚未确认发布结果。保持内容不变并重试，可避免重复发布。";
      message.value = reason + (err instanceof ApiError && err.requestId ? " 请求编号 " + err.requestId : "");
    } finally {
      if (pending === task) {
        busy.value = false;
        pending = undefined;
      }
    }
  }
  return { busy, message, submit, close };
}
