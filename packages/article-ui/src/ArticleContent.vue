<script setup lang="ts">
import { shallowRef, watch } from "vue";
import { useRequest } from "@campusos/ui";
import { RichText } from "./RichText";
import ArticleFile from "./ArticleFile.vue";
import type { ArticleAPI, Article } from "./model";

const props = defineProps<{ id: string; revision: number; caseId?: string; api: ArticleAPI }>();
const emit = defineEmits<{ expired: []; stale: []; ready: [] }>();
const article = shallowRef<Article>();
const { run, error, loading } = useRequest(() => emit("expired"), invalidate);
function invalidate() {
  article.value = undefined;
  emit("stale");
}
function load() {
  article.value = undefined;
  const { id, caseId, revision } = props;
  void run(signal => props.api.article({ id: caseId || id }, { revision: String(revision) }, { signal }), data => {
    if (data.id !== id || data.revision !== revision) return invalidate();
    article.value = data;
    emit("ready");
  });
}
function download(file: string, signal: AbortSignal) {
  return props.api.attachment({ id: props.caseId || props.id, file }, { revision: String(props.revision) }, { signal });
}
watch(() => [props.id, props.revision, props.caseId], load, { immediate: true, flush: "sync" });
</script>

<template>
  <section class="manuscript" aria-label="文章正文">
    <p v-if="loading" role="status">正在读取文章…</p>
    <div v-else-if="error" role="alert" class="notice">
      <p>{{ error }}</p>
      <button type="button" class="secondary" @click="load">重新读取文章</button>
    </div>
    <template v-else-if="article">
      <RichText :blocks="article.blocks" :evidence="!!caseId" />
      <ArticleFile v-for="file in article.files" :key="file.id" :file="file" :evidence="!!caseId"
        :read="signal => download(file.id, signal)" @expired="emit('expired')" @stale="invalidate">
        <slot v-if="!caseId" name="attachment" :file="file" :download="(signal: AbortSignal) => download(file.id, signal)" />
      </ArticleFile>
    </template>
  </section>
</template>

<style scoped>
.manuscript { margin: 1.5em 0; line-height: 1.92; overflow-wrap: anywhere }
.prose { font-size: 1.05rem; white-space: pre-wrap }
.prose :deep(p) { min-height: 1em; margin-block: .7em }
.prose :deep(h2), .prose :deep(h4) { font-size: 1.25em; margin: 1.35em 0 .65em }
.prose :deep(blockquote) { margin: 1em 0; border-left: 4px solid var(--brand); padding: .45em 1em; background: var(--pale); color: var(--ink) }
.prose :deep(ul) { padding-left: 1.75em; list-style-type: disc }
.prose :deep(li) { border: 0; padding: 0 }
.prose :deep(pre) { padding: 14px 18px; background: var(--code); color: var(--code-text); white-space: pre-wrap; border-radius: var(--control-radius) }
.prose :deep(code) { font: .94em/1.7 ui-monospace, monospace }
.prose :deep(:not(pre) > code) { color: var(--warn); background: var(--warn-wash); padding: .15em .3em; border-radius: var(--chip-radius) }
.prose :deep(a) { color: var(--brand); text-decoration: underline; text-underline-offset: 4px }
.prose :deep(small) { color: var(--muted) }
</style>
