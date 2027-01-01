<script setup lang="ts">
import { onScopeDispose, ref, watch } from "vue";
import { formatBytes } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { uploader } from "../model/upload";

const emit = defineEmits<{ expired: []; saved: [id: string]; busy: [value: boolean] }>();
const field = ref<HTMLInputElement>();
const { attempt, busy, message, error, choose, submit, close, cancel } =
  uploader(useClient(), () => emit("expired"), id => emit("saved", id));
function changed() {
  choose(field.value?.files?.[0]);
  if (field.value) field.value.value = "";
}
watch(busy, value => emit("busy", value), { flush: "sync" });
onScopeDispose(close);
</script>

<template>
  <section class="upload" aria-label="上传原件">
    <div class="row">
      <input ref="field" class="sr-only" type="file" accept=".pdf,.png,.jpg,.jpeg,.txt"
        tabindex="-1" aria-label="选择本地文件" :disabled="!!attempt" @change="changed" />
      <button class="secondary" type="button" :disabled="!!attempt" @click="field?.click()">
        <svg width="18" height="18" viewBox="0 0 24 24" aria-hidden="true" stroke="currentColor" stroke-linecap="round" stroke-linejoin="round" stroke-width="1.8" fill="none">
          <path d="M12 16V3m0 0-5 5m5-5 5 5M4 15v5h16v-5" />
        </svg>
        选择文件
      </button>
      <span>{{ attempt ? attempt.file.name + " · " + formatBytes(attempt.file.size) : "PDF、PNG、JPEG 或 UTF-8 文本，单件最多 8 MiB" }}</span>
    </div>
    <p v-if="message" role="status">{{ message }}</p>
    <p v-if="error" role="alert" class="notice">{{ error }}</p>
    <div v-if="attempt" class="row buttons">
      <button type="button" class="primary" :disabled="busy" @click="submit">{{ error ? "重试上传" : "上传到文件库" }}</button>
      <button type="button" class="secondary" @click="cancel">{{ busy ? "停止上传" : "取消选择" }}</button>
    </div>
  </section>
</template>

<style scoped>
.upload { border: 1px dashed var(--edge); border-radius: var(--control-radius); padding: 18px; background: var(--canvas) }
.row { display: flex; flex-wrap: wrap; align-items: center; gap: 12px }
.buttons, p { margin-top: 12px }
span { color: var(--muted); font-size: .91rem; flex: 1 1 170px; min-width: 0 }
</style>
