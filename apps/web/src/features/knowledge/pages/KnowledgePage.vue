<script setup lang="ts">
import { PageCrumb } from "@campusos/ui-web/shell";
import { onMounted, ref, shallowRef } from "vue";
import { RouterLink } from "vue-router";
import { useRequest } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { scope, validate, type Collection, type Source } from "../model/sources";
import BrowseGroup from "../components/BrowseGroup.vue";
import SearchResults from "../components/SearchResults.vue";
import MySelections from "../components/MySelections.vue";
import SourceDialog from "../components/SourceDialog.vue";

const props = defineProps<{ generation: number; member?: string }>();
const emit = defineEmits<{ expired: [generation: number] }>();
const expire = () => emit("expired", props.generation);
const api = useClient();
const { loading, error, run } = useRequest(expire);
const groups = shallowRef<Collection[]>([]);
const group = shallowRef<Collection>();
const source = shallowRef<Source>();
const selectionVersion = ref(0);
const query = ref("");
const area = ref(props.member ? "all" : "material");
const search = shallowRef<{ query: string; area: string; key: number }>();
let sequence = 0;
const problem = ref("");
const notice = ref("");
function select(value: Collection) {
  search.value = undefined;
  if (area.value === "document") { area.value = "all"; query.value = ""; }
  group.value = value;
  problem.value = "";
  notice.value = "";
}
function choose(event: Event) {
  const id = (event.target as HTMLSelectElement).value;
  const group = groups.value.find(item => item.id === id);
  if (group) select(group);
}
function refresh() {
  const selected = group.value?.id;
  group.value = undefined;
  groups.value = [];
  const list = props.member ? api.knowledgeCollections : api.knowledgePublicCollections;
  void run(signal => list({ signal }), ({ collections }) => {
    groups.value = collections;
    group.value = collections.find(c => c.id === selected) ?? collections[0];
  });
}
function submit() {
  const term = validate(query.value);
  notice.value = "";
  problem.value = term.problem;
  if (!problem.value) search.value = { query: term.query, area: area.value, key: ++sequence };
}
function changeArea() {
  if (area.value === "document" || lastArea === "document") query.value = "";
  lastArea = area.value;
  discardResults();
}
let lastArea = area.value;
function discardResults() {
  search.value = undefined;
  source.value = undefined;
  notice.value = "";
  problem.value = "";
}
function clear() {
  query.value = "";
  problem.value = "";
  notice.value = "";
  search.value = undefined;
  if (area.value !== "document") refresh();
}
function stale() {
  selectionVersion.value++;
  search.value = undefined;
  notice.value = "资料或阅读权限已变化，请重新检索。";
  refresh();
}
onMounted(refresh);
</script>
<template>
  <PageCrumb :current="member ? '校园知识' : '公开资料'">
    <RouterLink to="/">{{ member ? "校园社区" : "登录" }}</RouterLink>
  </PageCrumb>
  <header class="panel library">
    <div>
      <h1>{{ member ? "校园知识" : "公开资料" }}</h1>
      <p class="muted">{{ member ? "查找校园资料和讨论，回到原文核对出处。" : "浏览学校对访客公开的资料。登录后可查看更多校园内容。" }}</p>
    </div>
    <form role="search" @submit.prevent="submit">
      <select v-if="member" v-model="area" aria-label="检索范围" @change="changeArea">
        <option value="all">全部校园内容</option>
        <option value="material">官方资料</option>
        <option value="thread">校园帖子</option>
        <option value="document">我的文档</option>
      </select>
      <input v-model="query" type="search" aria-label="检索词" placeholder="输入关键词或短语" autocomplete="off"
        maxlength="128" @input="problem=''" />
      <button class="primary" type="submit">搜索</button>
    </form>
    <p v-if="area === 'document'" class="private">只在你选择的文档中检索。检索内容仅自己可见。</p>
    <p v-if="problem" class="notice" role="alert">{{ problem }}</p>
  </header>
  <p v-if="notice" class="notice" role="status">{{ notice }}</p>
  <div v-if="groups.length && area !== 'document'" class="quick">
    <select aria-label="选择集合" :value="search ? '' : group?.id" @change="choose">
      <option v-if="search" value="" disabled>转到资料集合</option>
      <option v-for="c in groups" :key="c.id" :value="c.id">{{ c.name }} · {{ scope(c.audience) }}</option>
    </select>
    <button :disabled="loading" class="text" @click="refresh">刷新目录</button>
  </div>
  <div class="layout" :class="{ personal: area === 'document' }">
    <aside v-if="area !== 'document'">
      <section class="panel shelf" :class="{ filled: groups.length }">
        <div class="heading">
          <h2>资料集合</h2>
          <button class="text" :disabled="loading" @click="refresh">刷新目录</button>
        </div>
        <p v-if="loading" role="status">正在读取…</p>
        <p v-else-if="error" role="alert">{{ error }}</p>
        <p v-else-if="!groups.length" class="muted">暂时没有可读的集合。</p>
        <button v-for="c in groups" :key="c.id" class="group" :aria-pressed="!search && group?.id === c.id" @click="select(c)">
          <span>{{ c.name }}</span><small>{{ scope(c.audience) }}</small>
        </button>
      </section>
      <details v-if="member" class="panel member">
        <summary>我的成员编号</summary>
        <p>仅在申请加入指定集合时提供给管理人员。</p>
        <code>{{ member }}</code>
      </details>
    </aside>
    <div class="reading">
      <SearchResults v-if="search" :key="search.key" :member="member" :query="search.query" :area="search.area"
        @open="source=$event" @expired="expire" @clear="clear" />
      <MySelections :key="selectionVersion" v-if="area === 'document' && member" @expired="expire" @changed="discardResults" />
      <BrowseGroup v-else-if="!search && group" :key="group.id + group.revision" :member="member" :group="group"
        @open="source=$event" @expired="expire" @stale="stale" />
      <section v-else-if="!search && !loading" class="panel status">
        <h2>{{ error ? "目录暂不可用" : "暂无可浏览的资料" }}</h2>
        <p>{{ member ? "可以用上方的搜索框查找校园帖子。" : "请稍后再来，或登录查看校园内的资料。" }}</p>
      </section>
    </div>
  </div>
  <SourceDialog v-if="source" :member="member" :source="source" @close="source=undefined" @expired="expire" @stale="stale" />
</template>
<style scoped>
nav { font-size: .93rem; color: var(--muted); margin-bottom: 1.1rem }
.library { padding: clamp(17px, 3.1vw, 34px); border-top: 4px solid var(--brand) }
h1 { font-size: clamp(1.45rem, 3vw, 1.95rem); line-height: 1.35 }
.library .muted { margin: .4rem 0 1.3rem }
form, .heading, .group { display: flex; gap: .7rem; align-items: center; justify-content: space-between }
form { align-items: stretch }
form select { width: 11rem; flex: none }
.layout { display: grid; grid-template-columns: minmax(200px, 27%) minmax(0, 1fr); margin-top: 1.25rem; align-items: start; gap: 1.25rem }
.layout.personal { display: block }
.personal .reading { display: grid; grid-template-columns: minmax(0, 1fr); gap: 1.25rem }
.private { margin-top: .9rem; font-size: .94rem; color: var(--brand) }
.shelf, .member { padding: 16px; font-size: .95rem; overflow-wrap: anywhere }
.heading { margin-bottom: 8px }
h2 { font-size: 1.12rem }
.text { color: var(--brand); min-height: 40px; font-size: .88rem; background: transparent; padding: 0 }
.group { border-radius: var(--control-radius); background: transparent; text-align: left; min-height: 46px; width: 100%; padding: .6rem .7rem; margin-top: 4px }
.group[aria-pressed=true], .group:hover { background: var(--pale); color: var(--brand) }
.group[aria-pressed=true] { font-weight: 650 }
.group small { white-space: nowrap; font-weight: 450; color: var(--muted) }
.member { margin-top: 12px; color: var(--muted) }
.member p { margin: .8rem 0 .35rem }
summary { color: var(--ink); cursor: pointer }
code { display: block; user-select: all; font-size: .9em }
.quick { display: none }
@media(max-width: 730px) {
  .quick { display: flex; gap: 1rem; align-items: center; margin-top: 1rem }
  .quick button { white-space: nowrap }
  .shelf.filled { display: none }
  .layout { grid-template-columns: minmax(0, 1fr) }
  .reading { grid-row: 1 }
  form { flex-wrap: wrap; gap: .5rem }
  form select { width: 100%; flex: auto }
  form input { flex: 1 1 0; padding: 10px }
  form .primary { padding-inline: 15px }
}
</style>
