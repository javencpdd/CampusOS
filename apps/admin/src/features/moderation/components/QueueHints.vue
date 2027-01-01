<script setup lang="ts">
import { inject, onBeforeUnmount, ref } from "vue";
import { ApiError } from "@campusos/http-client";
import type { ModerationAdminReviewQueueResult } from "@campusos/api-client/admin";
import { useClient } from "../../../shared/api";
import { unauthorized } from "../../../shared/resources";
import { hintLabels, type Annotations } from "../model/hints";

const props = defineProps<{ page: ModerationAdminReviewQueueResult }>();
const emit = defineEmits<{ results: [value: Annotations | undefined]; refresh: [] }>();
const api = useClient();
const expired = inject(unauthorized, () => {});
const busy = ref(false);
const info = ref("");
const stale = ref(false);
const controller = new AbortController();
let timer = 0;
function clear() {
  window.clearTimeout(timer);
  emit("results", undefined);
}
onBeforeUnmount(() => {
  controller.abort();
  clear();
});
async function check() {
  const reference = props.page.hintRef;
  if (!reference || busy.value) return;
  clear();
  busy.value = true;
  info.value = "";
  const start = performance.now();
  try {
    const data = await api.moderationQueueHints({ reference }, { signal: controller.signal, timeoutMs: 4500 });
    if (controller.signal.aborted || reference !== props.page.hintRef) return;
    const ttl = data.validForMs - (performance.now() - start);
    if (ttl <= 0 || data.items.some(h => !hintLabels[h.hint] ||
        !props.page.items.some(i => h.id === i.id && h.revision === i.revision))) {
      stale.value = true;
      info.value = "提示已失效，请刷新队列。";
      return;
    }
    emit("results", { reference, items: data.items });
    info.value = data.items.length ? "本页有 " + data.items.length + " 条提示，仅供参考。" : "本页暂未匹配到提示。";
    timer = window.setTimeout(() => {
      clear();
      info.value = "提示已过期，可重新检查。";
    }, ttl);
  } catch (err) {
    if (controller.signal.aborted) return;
    if (err instanceof ApiError && err.status === 401) { expired(); return; }
    stale.value = err instanceof ApiError && [403, 404, 409].includes(err.status);
    info.value = stale.value ? "队列或授权有变化，请刷新后核对。" : "提示暂不可用，仍可人工审核。";
  } finally {
    busy.value = false;
  }
}
</script>
<template>
  <div class="hint-controls">
    <button v-if="stale" @click="emit('refresh')">刷新队列</button>
    <button v-else :disabled="busy" @click="check">{{ busy ? "检查中…" : "检查积压" }}</button>
    <small role="status">{{ info || "仅检查本页，不会改变案件顺序或状态。" }}</small>
  </div>
</template>
<style scoped>
.hint-controls { display: flex; gap: .75rem; align-items: center; flex-wrap: wrap; margin-block: 1rem .5rem }
</style>
