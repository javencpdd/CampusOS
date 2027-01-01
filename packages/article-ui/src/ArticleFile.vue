<script setup lang="ts">
import { onMounted, onScopeDispose, ref } from "vue";
import { DownloadButton, formatBytes, useRequest } from "@campusos/ui";
import ImageViewer from "./ImageViewer.vue";
import type { Attachment } from "./model";

const props = defineProps<{ file: Attachment; read: (signal: AbortSignal) => Promise<Blob>; evidence?: boolean }>();
const emit = defineEmits<{ expired: []; stale: [] }>();
const expanded = ref(false);
const image = props.file.inline && ["image/png", "image/jpeg"].includes(props.file.mediaType);
const src = ref("");
const target = ref<HTMLElement>();
const { run, error, loading } = useRequest(() => emit("expired"), () => emit("stale"));
let observer: IntersectionObserver | undefined;
function show() {
  observer?.disconnect();
  if (!image || loading.value || src.value) return;
  void run(props.read, data => { src.value = URL.createObjectURL(data.slice(0, data.size, props.file.mediaType)); });
}
function hide() {
  expanded.value = false;
  if (src.value) URL.revokeObjectURL(src.value);
  src.value = "";
}
function failed() {
  hide();
  error.value = "图片暂时无法解码。";
}

onMounted(() => {
  if (image && !props.evidence && target.value && "IntersectionObserver" in window) {
    observer = new IntersectionObserver(entries => {
      if (entries.some(item => item.isIntersecting)) show();
    });
    observer.observe(target.value);
  }
});
onScopeDispose(() => { observer?.disconnect(); hide(); });
</script>

<template>
  <figure ref="target">
    <button v-if="src" class="open-image" type="button" aria-label="放大图片" @click="expanded=true">
      <img :src="src" :alt="file.caption || file.name" @error="failed" />
    </button>
    <ImageViewer v-if="expanded && src" :src="src" :alt="file.caption || file.name" @close="expanded=false" />
    <figcaption>
      <div class="info">
        <p v-if="file.caption">{{ file.caption }}</p>
        <strong>{{ file.name }}</strong> · {{ formatBytes(file.size) }}
      </div>
      <button v-if="image" type="button" class="secondary" :disabled="loading" @click="src ? hide() : show()">
        {{ src ? "收起图片" : loading ? "加载中…" : "显示图片" }}
      </button>
      <slot v-if="!evidence" />
      <DownloadButton :name="file.name" :read="read" @expired="emit('expired')" @stale="emit('stale')" />
    </figcaption>
    <p v-if="error" role="alert" class="notice">{{ error }}</p>
  </figure>
</template>

<style scoped>
figure { margin: 1.2em 0 0; border: 1px solid var(--line); border-radius: var(--panel-radius); background: var(--paper); padding: clamp(12px, 2vw, 20px) }
.open-image { display: block; padding: 0; border: none; background: transparent; cursor: zoom-in; margin: 0 auto }
img { display: block; max-width: 100%; max-height: 75vh; object-fit: contain; margin: 0 auto 18px; border-radius: var(--chip-radius) }
figcaption { display: flex; align-items: center; flex-wrap: wrap; gap: 10px; font-size: .89rem; color: var(--muted) }
.info { flex: 1 1 175px; min-width: 0 }
.info p { font-size: 1rem; color: var(--ink); margin: 0 0 .45em }
</style>
