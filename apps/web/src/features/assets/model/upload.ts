import { ref, shallowRef } from "vue";
import { ApiError, commandId } from "@campusos/http-client";
import type { AssetsLibraryResult, AssetsReserveInput, AssetsUploadResult } from "@campusos/api-client/web";
import type { Client } from "../../../shared/api";

export type LibraryFile = AssetsLibraryResult["items"][number];
type UploadAPI = Pick<Client, "assetsReserve" | "assetsUpload" | "assetsCancel">;
type Attempt = { file: File; command: string; input?: AssetsReserveInput; id?: string };

export function checkFile(file: File): string {
  if (!file.size || file.size > 8 * 1024 * 1024) return "请选择非空且不超过 8 MiB 的文件。";
  if (!/\.(pdf|txt|jpe?g|png)$/i.test(file.name)) return "请选择 PDF、纯文本、PNG 或 JPEG。";
  const name = file.name.trim();
  if (Array.from(name).length > 120 || new TextEncoder().encode(name).length > 240 ||
    name.startsWith(".") || /[<>:"/\\|?*\p{Cc}\p{Cf}]/u.test(name)) return "请使用更短的文件名，并移除特殊字符。";
  return "";
}

async function digest(file: File) {
  if (!globalThis.crypto?.subtle) return;
  const hash = await crypto.subtle.digest("SHA-256", await file.arrayBuffer());
  return Array.from(new Uint8Array(hash), b => b.toString(16).padStart(2, "0")).join("");
}

// One intent survives a lost reservation or upload acknowledgement.
// A retry uses both the original command key and the same object ID.
export function uploader(api: UploadAPI, expire: () => void, saved: (id: string) => void) {
  const attempt = shallowRef<Attempt>();
  const busy = ref(false);
  const message = ref("");
  const error = ref("");
  let active: AbortController | undefined;

  function choose(file?: File) {
    if (busy.value) return;
    error.value = file ? checkFile(file) : "";
    message.value = "";
    attempt.value = file && !error.value ? { file, command: commandId() } : undefined;
  }

  function close() {
    active?.abort();
    active = undefined;
    busy.value = false;
  }

  function cancel() {
    const id = attempt.value?.id;
    close();
    choose();
    if (id) {
      void api.assetsCancel({ id }).catch(() => {});
      message.value = "已停止上传。如果文件已确认，可在刷新后查看。";
    }
  }

  async function submit() {
    const input = attempt.value;
    if (!input || busy.value) return;
    const controller = active = new AbortController();
    const { signal } = controller;
    busy.value = true;
    error.value = "";
    try {
      message.value = "正在校验文件…";
      const { file } = input;
      input.input ??= { commandId: input.command, name: file.name, size: file.size, sha256: await digest(file) };
      if (signal.aborted) return;
      message.value = "正在预留空间…";
      input.id ??= (await api.assetsReserve(input.input, { signal })).id;
      if (signal.aborted) return;
      message.value = "正在上传并确认原件…";
      const result: AssetsUploadResult = await api.assetsUpload({ id: input.id }, file, { signal });
      if (signal.aborted) return;
      if (result.id !== input.id || !result.revision) throw new Error("Invalid upload receipt");
      attempt.value = undefined;
      message.value = "文件已上传";
      saved(result.id);
    } catch (e) {
      if (signal.aborted) return;
      message.value = "";
      const status = e instanceof ApiError ? e.status : 0;
      if (status === 401) return expire();
      if (e instanceof ApiError && e.message === "quota_exhausted") {
        error.value = "可用空间不足。回收站中的原件仍占用空间。";
      } else if ([400, 413, 415].includes(status)) {
        attempt.value = undefined;
        error.value = "文件名、类型、长度或文件校验未通过，请重新选择。";
      } else if ([403, 404, 409].includes(status)) {
        attempt.value = undefined;
        error.value = "预留已失效或文件状态改变，请刷新文件库核对。";
      } else {
        error.value = "上传结果未确认，可以直接重试。";
      }
    } finally {
      if (!signal.aborted) { busy.value = false; active = undefined; }
    }
  }
  return { attempt, busy, message, error, choose, submit, close, cancel };
}
