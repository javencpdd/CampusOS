<script setup lang="ts">
import { useRequest } from "./request";

const props = defineProps<{ name: string; read: (signal: AbortSignal) => Promise<Blob>; disabled?: boolean }>();
const emit = defineEmits<{ expired: []; stale: [] }>();
const { loading, error, run } = useRequest(() => emit("expired"), () => emit("stale"));

function download() {
  if (loading.value || props.disabled) return;
  void run(props.read, blob => {
    const link = document.createElement("a");
    link.download = props.name;
    link.href = URL.createObjectURL(blob);
    try { link.click(); }
    finally { setTimeout(() => URL.revokeObjectURL(link.href), 1000); }
  });
}
</script>

<template>
  <span class="download">
    <button type="button" class="secondary" :disabled="disabled || loading" :aria-label="'下载 ' + name" @click="download">
      {{ loading ? "下载中…" : "下载" }}
    </button>
    <span v-if="error" role="alert" class="notice">{{ error }}</span>
  </span>
</template>

<style scoped>
.download { display: inline-flex; align-items: center; flex-wrap: wrap; gap: 6px }
.notice { max-width: 16em; margin: 0; font-size: .88rem }
</style>
