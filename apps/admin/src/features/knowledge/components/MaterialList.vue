<script setup lang="ts">
import { ref } from "vue";
import { formatTime } from "@campusos/ui";
import LoadNotice from "../../../shared/LoadNotice.vue";
import { useClient } from "../../../shared/api";
import { useResource } from "../../../shared/resources";
import { status, type Collection, type Material } from "../model/materials";
import MaterialEditor from "./MaterialEditor.vue";
import MaterialHistory from "./MaterialHistory.vue";
import WithdrawMaterial from "./WithdrawMaterial.vue";

const props = defineProps<{ group: Collection }>();
const emit = defineEmits<{ notice: [text: string] }>();
const api = useClient();
const modal = ref<{ type: "edit"; item?: Material; revision?: number } |
  { type: "history" | "withdraw"; item: Material }>();
const cursor = ref<string>();
const { data, loading, error, reload } = useResource(signal =>
  api.knowledgeManageMaterials({ id: props.group.id }, { cursor: cursor.value }, { signal }));
function page(value?: string) {
  cursor.value = value;
  void reload();
}
function saved(message: string) {
  modal.value = undefined;
  emit("notice", message);
  page();
}
function restore(revision: number) {
  modal.value = { type: "edit", item: modal.value?.item, revision };
}
</script>
<template>
  <div class="toolbar">
    <strong>集合内资料</strong>
    <button class="primary" @click="modal={ type:'edit' }">新建资料</button>
  </div>
  <LoadNotice :loading="loading" :error="error" @retry="reload" />
  <p v-if="data && !data.items.length" class="empty">当前没有资料。</p>
  <article v-for="item in data?.items" :key="item.id">
    <div>
      <small>{{ status(item) }} · 第 {{ item.revision }} 版</small>
      <h2>{{ item.title }}</h2>
      <p>{{ item.origin }} · {{ formatTime(item.time) }}</p>
    </div>
    <div class="actions">
      <button @click="modal={ type:'edit', item }">编辑</button>
      <button @click="modal={ type:'history', item }">修订记录</button>
      <button v-if="item.publishedRevision" @click="modal={ type:'withdraw', item }">撤回</button>
    </div>
  </article>
  <div v-if="cursor || data?.nextCursor" class="toolbar">
    <button v-if="cursor" @click="page()">回到首页</button>
    <button v-if="data?.nextCursor" @click="page(data.nextCursor)">下一页</button>
  </div>
  <MaterialEditor v-if="modal?.type==='edit'" :item="modal.item" :group="group" :revision="modal.revision"
    @saved="saved" @close="modal=undefined" />
  <MaterialHistory v-if="modal?.type==='history'" :item="modal.item" @edit="restore" @close="modal=undefined" />
  <WithdrawMaterial v-if="modal?.type==='withdraw'" :item="modal.item" :group="group" @saved="saved" @close="modal=undefined" />
</template>
<style scoped>
article { border-top: 1px solid var(--border); display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: .85rem; padding: 1.35rem; overflow-wrap: anywhere }
article p { margin-bottom: 0; color: var(--muted); font-size: .93rem }
article h2 { margin-top: .25rem }
.toolbar { justify-content: space-between }
</style>
