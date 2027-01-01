<script setup lang="ts">
import { onMounted, shallowRef } from "vue";
import { RouterLink } from "vue-router";
import { DialogPanel, formatTime, useRequest } from "@campusos/ui";
import type { KnowledgeResolveResult } from "@campusos/api-client/web";
import { useClient } from "../../../shared/api";
import type { Source } from "../model/sources";

const props = defineProps<{ source: Source; member?: string }>();
const emit = defineEmits<{ close: []; expired: []; stale: [] }>();
const api = useClient();
const reading = shallowRef<KnowledgeResolveResult>();
const { run, error, loading } = useRequest(() => emit("expired"), () => emit("stale"));
function refresh() {
  reading.value = undefined;
  const resolve = props.member ? api.knowledgeResolve : api.knowledgePublicResolve;
  void run(signal => resolve(props.source, { signal }), value => { reading.value = value; });
}
onMounted(refresh);
</script>
<template>
  <DialogPanel :title="source.kind === 'document' ? '个人文档' : source.kind === 'thread' ? '帖子原文' : '官方资料'" :busy="false" @close="emit('close')">
    <p v-if="loading" role="status">正在核对当前版本…</p>
    <div v-if="error">
      <p role="alert" class="notice">{{ error }}</p>
      <button class="secondary" @click="refresh">重新核对</button>
    </div>
    <article v-if="reading">
      <h2>{{ reading.title }}</h2>
      <p class="muted">{{ reading.origin }} · {{ source.kind === "document" ? "文档修订 " + source.revision : "第 " + source.revision + " 版" }} · {{ formatTime(reading.time) }}</p>
      <div class="body">{{ reading.body || "当前检索范围仅显示标题。可到我的文档中查看原件。" }}</div>
      <footer>
        <button class="secondary" @click="refresh">重新核对</button>
        <RouterLink v-if="source.kind === 'document'" class="primary" to="/documents">前往我的文档</RouterLink>
        <RouterLink v-if="source.kind === 'thread'" class="primary" :to="'/threads/' + source.id">前往原帖</RouterLink>
      </footer>
    </article>
  </DialogPanel>
</template>
<style scoped>
article h2 { font-size: 1.38rem; line-height: 1.45 }
.muted { margin: .55rem 0 1rem; font-size: .91rem }
.body { border-block: 1px solid var(--line); padding: 1.1rem 0; white-space: pre-wrap; line-height: 1.9; overflow-wrap: anywhere }
footer { display: flex; justify-content: flex-end; gap: .75rem; flex-wrap: wrap; padding-top: 1rem }
</style>
