<script setup lang="ts">
import { PageCrumb } from "@campusos/ui-web/shell";
import { computed, onMounted, ref, shallowRef } from "vue";
import type { DocumentsListResult } from "@campusos/api-client/web";
import { DownloadButton, formatBytes, formatTime, useRequest } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { DocumentChoiceButton } from "../../knowledge";
import DocumentDialog from "../components/DocumentDialog.vue";
import { commands, describe, type DocumentItem, type Intent } from "../model/documents";

const props = defineProps<{ generation: number }>();
const emit = defineEmits<{ expired: [generation: number] }>();
const expire = () => emit("expired", props.generation);
const api = useClient();
const trash = ref(false);
const page = shallowRef<DocumentsListResult>();
const notice = ref("");
type Mode = "create" | "rename" | "replace" | "history" | "trash" | "purge";
const modal = shallowRef<{ mode: Mode; item?: DocumentItem }>();
const read = useRequest(expire, () => { page.value = undefined; });
const write = useRequest(expire, () => {}, describe);
const busy = computed(() => read.loading.value || write.loading.value);
const messages = {
  create: "已创建文档", rename: "已修改标题", replace: "已添加新版本", select: "当前版本已切换",
  remove: "已移除历史版本", trash: "已移入文档回收站", restore: "已还原至我的文档", purge: "已永久删除文档",
};
let issue = commands(api);
function show(mode: Mode, item?: DocumentItem) {
  if (busy.value) return;
  write.cancel();
  notice.value = "";
  issue = commands(api);
  modal.value = { mode, item };
}
function close() {
  if (busy.value) return;
  modal.value = undefined;
  write.cancel();
}
function load(more = false) {
  if (read.loading.value) return;
  const previous = more ? page.value : undefined;
  if (!previous) page.value = undefined;
  void read.run(signal => api.documentsList({ view: trash.value ? "trash" : undefined, cursor: previous?.nextCursor }, { signal }),
    result => {
      if (previous) result.items = previous.items.concat(result.items);
      page.value = result;
    });
}
function view(recycle: boolean) {
  if (busy.value) return;
  notice.value = "";
  write.cancel();
  trash.value = recycle;
  load();
}
function stale() {
  modal.value = undefined;
  notice.value = "文档已变化，正在更新列表。";
  load();
}
function submit(value: Intent) {
  if (busy.value) return;
  notice.value = "";
  void write.run(signal => issue(value, signal), () => {
    modal.value = undefined;
    notice.value = messages[value.type];
    issue = commands(api);
    load();
  });
}
onMounted(() => load());
</script>
<template>
  <div class="documents">
    <PageCrumb current="个人中心"><RouterLink to="/">校园社区</RouterLink></PageCrumb>
    <header>
      <div>
        <h1>我的文档</h1>
        <p class="muted">从<RouterLink to="/files">我的文件</RouterLink>整理版本。文档仅自己可见，同一份原件只占一次容量。</p>
      </div>
      <button v-if="!trash" class="primary" :disabled="busy" @click="show('create')">新建文档</button>
    </header>
    <section aria-label="文档列表" class="panel">
      <div class="bar">
        <div role="group" aria-label="文档状态">
          <button :aria-pressed="!trash" :disabled="busy" @click="view(false)">全部文档</button>
          <button :aria-pressed="trash" :disabled="busy" @click="view(true)">回收站</button>
        </div>
        <button :disabled="busy" @click="view(trash)">刷新</button>
      </div>
      <p v-if="trash" class="muted">还原后可重新下载。永久删除只移除文档和版本记录。</p>
      <p v-if="notice" role="status" class="message">{{ notice }}</p>
      <p v-if="read.error.value || (!modal && write.error.value)" role="alert" class="notice">{{ read.error.value || write.error.value }}</p>
      <ul v-if="page?.items.length">
        <li v-for="item in page.items" :key="item.id">
          <div class="row">
            <span class="kind" aria-hidden="true">{{ item.current.name.split(".").pop()?.toUpperCase() }}</span>
            <div class="info">
              <h2>{{ item.title }}</h2>
              <p>{{ item.current.name }} · {{ formatBytes(item.current.size) }}</p>
              <p>版本 {{ item.current.number }} · 更新于 {{ formatTime(item.updatedAt) }}</p>
            </div>
          </div>
          <div v-if="trash" class="actions">
            <button class="secondary" :disabled="busy" @click="submit({ type: 'restore', item })">还原</button>
            <button class="secondary warn" :disabled="busy" @click="show('purge', item)">永久删除</button>
          </div>
          <div v-else class="actions">
            <DownloadButton :name="item.current.name" :disabled="busy"
              :read="signal => api.documentsDownload({ id: item.id }, { revision: String(item.revision) }, { signal })"
              @expired="expire" @stale="stale" />
            <DocumentChoiceButton :item="item" :disabled="busy" @expired="expire" @stale="stale" @saved="notice=$event" />
            <button class="secondary" :disabled="busy" @click="show('history', item)">版本记录</button>
            <button class="secondary" :disabled="busy" @click="show('replace', item)">添加新版本</button>
            <button class="plain" :disabled="busy" @click="show('rename', item)">重命名</button>
            <button class="plain" :disabled="busy" @click="show('trash', item)">移入回收站</button>
          </div>
        </li>
      </ul>
      <p v-else-if="page && !read.loading.value" class="status">{{ trash ? "文档回收站为空" : "暂无文档。选择新建文档，添加第一份学习资料。" }}</p>
      <p v-if="read.loading.value" class="status" role="status">正在读取文档…</p>
      <button v-if="page?.nextCursor" class="secondary" :disabled="busy" @click="load(true)">加载更多文档</button>
    </section>
    <DocumentDialog v-if="modal" :item="modal.item" :mode="modal.mode" :busy="busy" :error="write.error.value"
      @submit="submit" @stale="stale" @expired="expire" @close="close" />
  </div>
</template>
<style scoped>
.documents { max-width: 970px; margin-inline: auto }
nav, .muted, .info p { color: var(--muted); font-size: .94rem }
header, .row, .actions, .bar, .bar div { display: flex; align-items: center; gap: 10px; flex-wrap: wrap }
header, .bar { justify-content: space-between }
header { margin: 20px 0 24px; gap: 18px }
h1 { margin-bottom: 8px }
.panel { padding: clamp(13px, 3vw, 26px) }
.bar { gap: 4px; margin-bottom: 10px }
.bar div { gap: 4px }
.bar button, .plain { min-height: 44px; background: transparent; color: var(--brand); padding: 6px 10px; border-radius: var(--control-radius) }
.bar button[aria-pressed=true], .bar button:hover, .plain:hover { background: var(--pale); font-weight: 620 }
.bar div { background: var(--canvas); border-radius: var(--control-radius); padding: 4px }
.message { color: var(--brand); margin: 12px 0 }
ul { margin: 0; padding: 0; list-style: none }
li { display: grid; padding: 20px 0; gap: 16px; border-top: 1px solid var(--line) }
li:last-child { padding-bottom: 0 }
.row { flex-wrap: nowrap; gap: 14px; min-width: 0 }
.kind { display: grid; flex: none; place-items: center; width: 54px; height: 64px; border-radius: var(--control-radius) 18px 8px 8px; color: var(--brand); background: var(--pale); font-weight: 720; font-size: .86rem }
h2 { font-size: 1.14rem; margin-bottom: 5px }
.info { min-width: 0 }
.actions { gap: 7px; padding-left: 68px }
.actions .warn { color: var(--danger) }
@media(max-width: 700px) {
  .actions { padding-left: 0 }
  .actions :deep(button) { padding-inline: 10px; font-size: .92rem }
  .bar button { padding-inline: 7px; font-size: .91rem }
  .kind { width: 46px; height: 56px }
}
</style>
