<script setup lang="ts">
import { onMounted, ref, shallowRef } from "vue";
import { RouterLink } from "vue-router";
import { useRequest } from "@campusos/ui";
import type { KnowledgeSelectedDocumentsResult } from "@campusos/api-client/web";
import { useClient } from "../../../shared/api";
import { explain, makeSelection, type Choice } from "../model/documents";

const emit = defineEmits<{ expired: []; changed: [] }>();
const api = useClient();
const list = shallowRef<KnowledgeSelectedDocumentsResult>();
const confirm = ref("");
const notice = ref("");
const intent = makeSelection();
const handle = useRequest(() => emit("expired"), () => {
  list.value = undefined;
  emit("changed");
}, explain);
function refresh() {
  list.value = undefined;
  confirm.value = "";
  void handle.run(signal => api.knowledgeSelectedDocuments({ signal }), data => { list.value = data; });
}
function withdraw(item: Choice) {
  if (handle.loading.value) return;
  if (confirm.value !== item.id) {
    notice.value = "";
    confirm.value = item.id;
    return;
  }
  const body = intent(item, item.documentRevision, "off");
  void handle.run(signal => api.knowledgeChooseDocument({ id: item.id }, body, { signal }), () => {
    notice.value = "已撤回授权并清除本页的搜索结果。";
    emit("changed");
    refresh();
  });
}
onMounted(refresh);
</script>
<template>
  <section class="panel selections" aria-label="个人检索范围">
    <header>
      <h2>已选文档<span v-if="list"> · {{ list.items.length }} / 32</span></h2>
      <button class="secondary" :disabled="handle.loading.value" @click="emit('changed');refresh()">刷新选择</button>
    </header>
    <p>请到<RouterLink to="/documents">我的文档</RouterLink>中打开“检索设置”。变更标题或版本后需重新选择。</p>
    <p v-if="handle.loading.value" role="status">正在核对…</p>
    <p v-if="notice" role="status" class="notice">{{ notice }}</p>
    <p v-if="handle.error.value" role="alert" class="notice">{{ handle.error.value }}</p>
    <ul v-if="list?.items.length">
      <li v-for="item in list.items" :key="item.id">
        <div>
          <h3>{{ item.current ? item.title : "原版本已失效" }}</h3>
          <p>{{ item.mode === "text" ? "标题和正文" : "仅标题" }} · 文档修订 {{ item.documentRevision }}</p>
        </div>
        <div class="actions">
          <button v-if="confirm === item.id" class="secondary" :disabled="handle.loading.value" @click="confirm=''">取消</button>
          <button class="secondary" :disabled="handle.loading.value" @click="withdraw(item)">
            {{ confirm === item.id ? "确认撤回" : "撤回授权" }}
          </button>
        </div>
      </li>
    </ul>
  </section>
</template>
<style scoped>
.selections { padding: clamp(14px, 3vw, 24px); overflow-wrap: anywhere }
header, li, .actions { display: flex; align-items: center; justify-content: space-between; flex-wrap: wrap; gap: .65rem }
h2 { font-size: 1.18rem }
h3 { font-size: 1rem }
p, span { color: var(--muted); font-size: .93rem; font-weight: 400 }
.selections > p { margin-top: .75rem }
ul { padding: 0; list-style: none; margin: 1rem 0 0 }
li { padding: 1rem 0; border-top: 1px solid var(--line) }
button { font-size: .92rem }
</style>
