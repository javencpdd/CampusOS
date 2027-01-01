<script setup lang="ts">
import { onMounted, ref, shallowRef } from "vue";
import { formatTime, useRequest } from "@campusos/ui";
import type { KnowledgeMaterialsResult } from "@campusos/api-client/web";
import { useClient } from "../../../shared/api";
import { scope, type Source, type Collection } from "../model/sources";

const props = defineProps<{ member?: string; group: Collection }>();
const emit = defineEmits<{ expired: []; open: [source: Source]; stale: [] }>();
const api = useClient();
const { loading, error, run } = useRequest(() => emit("expired"), () => emit("stale"));
const page = shallowRef<KnowledgeMaterialsResult>();
const cursor = ref<string>();
function load(next?: string) {
  cursor.value = next;
  page.value = undefined;
  const list = props.member ? api.knowledgeMaterials : api.knowledgePublicMaterials;
  void run(signal => list({ id: props.group.id }, { cursor: next }, { signal }), out => { page.value = out; });
}
onMounted(() => load());
</script>
<template>
  <section class="panel list">
    <header><h2>{{ group.name }}</h2><span>{{ scope(group.audience) }} · 官方资料</span></header>
    <p v-if="loading" class="status" role="status">正在读取资料…</p>
    <p v-else-if="error" class="notice" role="alert">{{ error }} <button @click="load(cursor)">重试</button></p>
    <p v-else-if="page && !page.items.length" class="status">这里还没有发布资料。</p>
    <article v-for="m in page?.items" :key="m.id">
      <h3>
        <button @click="emit('open', { kind:'material', id:m.id, revision:m.revision, scopeRevision:group.revision })">
          {{ m.title }}
        </button>
      </h3>
      <p>{{ m.origin }} · {{ formatTime(m.time) }} · 第 {{ m.revision }} 版</p>
    </article>
    <footer v-if="cursor || page?.nextCursor">
      <button v-if="cursor" class="secondary" @click="load()">回到首页</button>
      <button v-if="page?.nextCursor" class="secondary" @click="load(page.nextCursor)">下一页</button>
    </footer>
  </section>
</template>
<style scoped src="./reading.css"></style>
