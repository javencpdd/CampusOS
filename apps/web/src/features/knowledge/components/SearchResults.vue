<script setup lang="ts">
import { computed, onMounted, ref, shallowRef } from "vue";
import { formatTime, useRequest } from "@campusos/ui";
import type { KnowledgeSearchResult } from "@campusos/api-client/web";
import { useClient } from "../../../shared/api";
import { parts, type Source } from "../model/sources";

const props = defineProps<{ member?: string; query: string; area: string }>();
const emit = defineEmits<{ expired: []; open: [source: Source]; clear: [] }>();
const api = useClient();
const { loading, error, run } = useRequest(() => emit("expired"));
const results = shallowRef<KnowledgeSearchResult>();
const hits = computed(() => results.value?.items.map(hit => ({ ...hit, text: parts(hit.summary, props.query) })));
const cursor = ref<string>();
function load(next?: string) {
  cursor.value = next;
  results.value = undefined;
  const search = props.member ? api.knowledgeSearch : api.knowledgePublicSearch;
  void run(signal => search({ query: props.query, area: props.area, cursor: next }, { signal }),
    data => { results.value = data; });
}
onMounted(() => load());
</script>
<template>
  <section class="panel list" aria-label="搜索结果">
    <header>
      <h2>“{{ query }}”的搜索结果</h2>
      <button class="secondary" @click="emit('clear')">{{ area === "document" ? "清除搜索" : "返回目录" }}</button>
    </header>
    <p v-if="loading" class="status" role="status">正在搜索…</p>
    <p v-else-if="error" class="notice" role="alert">{{ error }} <button @click="load(cursor)">重试</button></p>
    <div v-else-if="!results?.items.length" class="status" role="status">
      <h3>没有找到相符内容</h3>
      <p v-if="area === 'document'">请检查下方已选文档和检索范围，或尝试更短的词组。</p>
      <p v-else>试试更短的词组。新发布的内容可能还未进入索引。</p>
    </div>
    <article v-for="hit in hits" :key="hit.source.kind + hit.source.id">
      <p>{{ hit.source.kind === "document" ? "个人检索" : hit.source.kind === "thread" ? "校园帖子" : "官方资料" }} · {{ hit.origin }}</p>
      <h3><button @click="emit('open',hit.source)">{{ hit.title }}</button></h3>
      <div v-if="hit.summary" class="excerpt">
        {{ hit.text.before }}<mark v-if="hit.text.match">{{ hit.text.match }}</mark>{{ hit.text.after }}
      </div>
      <p>{{ hit.source.kind === "document" ? "文档修订 " + hit.source.revision : "第 " + hit.source.revision + " 版" }} · {{ formatTime(hit.time) }}</p>
    </article>
    <footer v-if="cursor || results?.nextCursor">
      <button v-if="cursor" class="secondary" @click="load()">回到首页</button>
      <button v-if="results?.nextCursor" class="secondary" @click="load(results.nextCursor)">下一页</button>
    </footer>
  </section>
</template>
<style scoped src="./reading.css"></style>
<style scoped>
.excerpt { white-space: pre-wrap; margin: .2rem 0 .6rem; line-height: 1.75 }
mark { background: var(--warn-wash); color: var(--warn); border-radius: 3px }
</style>
