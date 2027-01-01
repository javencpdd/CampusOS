<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { PageTitle } from "@campusos/ui-admin";
import type { Board } from "../model/batch";
import BoardBatch from "../components/BoardBatch.vue";
import BoardDetails from "../components/BoardDetails.vue";
import { useClient } from "../../../shared/api";
import { useResource } from "../../../shared/resources";
import LoadNotice from "../../../shared/LoadNotice.vue";
import BoardEditor from "../components/BoardEditor.vue";


const api = useClient();
const { data, error, loading, reload } = useResource(signal => api.communityManagedBoards({ signal }));
const editing = ref<{ board?: Board }>();
const filter = ref("all");
const keyword = ref("");
const notice = ref("");
const boards = computed(() => data.value?.boards ?? []);
const enabled = computed(() => boards.value.filter(b => b.enabled).length);
const rows = computed(() => boards.value.filter(b =>
  (filter.value === "all" || b.enabled === (filter.value === "enabled")) &&
  b.name.toLowerCase().includes(keyword.value.trim().toLowerCase())));

const details = ref<Board>();
const picked = ref<string[]>([]);
const batch = ref<{ enable: boolean; boards: Board[] }>();
const selected = computed(() => rows.value.filter(board => picked.value.includes(board.id)));
const checked = computed({
  get: () => !!rows.value.length && selected.value.length === rows.value.length,
  set: (all: boolean) => { picked.value = all ? rows.value.map(b => b.id) : []; },
});
watch([data, keyword, filter], () => { picked.value = []; });
function finish(message?: string) {
  batch.value = undefined;
  if (!message) return;
  notice.value = message;
  void reload();
}

function saved(name: string) {
  notice.value = "已保存版块「" + name + "」。";
  filter.value = "all";
  keyword.value = "";
  editing.value = undefined;
  void reload();
}
</script>
<template>
  <PageTitle title="版块管理" description="管理社区版块的名称和开放状态。" icon="grid">
    <button class="primary" @click="editing = {}">新建版块</button>
  </PageTitle>
  <p v-if="notice" class="success" role="status">{{ notice }}</p>
  <LoadNotice :loading="loading" :error="error" @retry="reload" />
  <section v-if="data" class="card">
    <div class="toolbar">
      <div class="filters" role="group" aria-label="版块状态">
        <button v-for="[key, label, count] in [['all','全部',boards.length], ['enabled','启用',enabled], ['disabled','停用',boards.length-enabled]]"
          :key="key" :aria-pressed="filter===key" @click="filter=String(key)">{{ label }} <span>{{ count }}</span></button>
      </div>
      <input v-model="keyword" type="search" placeholder="搜索版块" aria-label="搜索版块" />
      <button @click="notice=''; reload()">刷新</button>
    </div>
    <div v-if="!rows.length" class="empty">{{ boards.length ? "没有符合条件的版块。" : "还没有版块。创建后，成员就可以发帖了。" }}</div>
    <div v-else class="selection">
      <label class="check"><input v-model="checked" type="checkbox" :indeterminate="!!selected.length && !checked" />全选当前结果</label>
      <span v-if="selected.length" role="status">已选 {{ selected.length }} 项</span>
      <template v-if="selected.length">
        <button :disabled="!selected.some(b => !b.enabled)" @click="batch={enable:true, boards:selected}">批量启用</button>
        <button :disabled="!selected.some(b => b.enabled)" @click="batch={enable:false, boards:selected}">批量停用</button>
      </template>
    </div>
    <ul v-if="rows.length" class="records boards">
      <li v-for="board in rows" :key="board.id">
        <label class="check"><input v-model="picked" :value="board.id" type="checkbox" :aria-label="'选择版块 ' + board.name" /></label>
        <span class="initial" aria-hidden="true">{{ Array.from(board.name)[0] }}</span>
        <div class="record-name"><button class="detail" :aria-label="'查看详情 ' + board.name" @click="details=board">{{ board.name }}</button><small>版本 {{ board.revision }}</small></div>
        <span class="tag" :class="{ active: board.enabled }">{{ board.enabled ? "已启用" : "已停用" }}</span>
        <button @click="editing = { board }">编辑</button>
      </li>
    </ul>
  </section>
  <BoardDetails v-if="details" :board="details" @close="details=undefined" @edit="editing={board:details}; details=undefined" />
  <BoardBatch v-if="batch" :boards="batch.boards" :enable="batch.enable" @close="finish" />
  <BoardEditor v-if="editing" :board="editing.board" @close="editing=undefined" @saved="saved" />
</template>

<style scoped>
.selection { display: flex; align-items: center; flex-wrap: wrap; gap: .6rem 1rem; padding: .42rem var(--panel-pad); border-top: 1px solid var(--line); font-size: .88rem }
.check { font-size: .88rem; cursor: pointer }
.check input { margin: 0; cursor: pointer }
.selection span { margin-inline-end: auto; color: var(--brand) }
.records .record-name .detail { border: 0; background: transparent; font-size: 1rem; padding: 0; min-height: 26px; white-space: normal; overflow-wrap: anywhere; text-align: left; font-weight: 670 }
.detail:hover { text-decoration: underline; color: var(--brand) }
@container workspace (max-width: 540px) {
  .initial { display: none }
  .selection { padding-inline: .8rem; gap: .45rem .75rem }
  .selection button { font-size: .85rem }
}
</style>
