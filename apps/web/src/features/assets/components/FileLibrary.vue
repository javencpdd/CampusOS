<script setup lang="ts">
import { computed, onMounted, ref, shallowRef } from "vue";
import type { AssetsLibraryResult } from "@campusos/api-client/web";
import { commandFor } from "@campusos/http-client";
import { DownloadButton, formatBytes, formatTime, useRequest } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import type { LibraryFile } from "../model/upload";
import UploadFile from "./UploadFile.vue";

defineProps<{ picker?: boolean; selected?: string[] }>();
const emit = defineEmits<{ expired: []; pick: [item: LibraryFile] }>();
const api = useClient();
const library = shallowRef<AssetsLibraryResult>();
const trash = ref(false);
const uploading = ref(false);
const confirm = ref("");
const notice = ref("");
const command = commandFor();
const { loading, error, run } = useRequest(() => emit("expired"), () => { library.value = undefined; });
const { loading: writing, error: problem, run: change, cancel } =
  useRequest(() => emit("expired"), () => { library.value = undefined; });
const busy = computed(() => loading.value || writing.value || uploading.value);
const usage = computed(() => library.value?.usage);

function load(more = false) {
  confirm.value = "";
  cancel();
  const previous = more ? library.value : undefined;
  return run(signal => api.assetsLibrary({ view: trash.value ? "trash" : "ready", cursor: previous?.nextCursor }, { signal }),
    result => {
      if (previous) result.items = previous.items.concat(result.items);
      library.value = result;
    });
}
function switchView(value: boolean) {
  if (busy.value) return;
  if (trash.value !== value) library.value = undefined;
  notice.value = "";
  trash.value = value;
  void load();
}
function move(item: LibraryFile) {
  if (busy.value) return;
  const trashed = !trash.value;
  const { commandId } = command({ id: item.id, expectedRevision: item.revision, trashed });
  void change(signal => api.assetsTrash({ id: item.id }, { expectedRevision: item.revision, trashed, commandId }, { signal }),
    () => {
      notice.value = item.name + (trashed ? " 已移入回收站" : " 已还原至文件库");
      library.value = undefined;
      void load();
    });
}
function saved() {
  notice.value = "";
  void load();
}
onMounted(() => { void load(); });
</script>

<template>
  <section class="library panel" aria-label="个人文件库">
    <div class="heading">
      <div v-if="!picker" class="row filters" aria-label="文件状态" role="group">
        <button type="button" :aria-pressed="!trash" :disabled="busy" @click="switchView(false)">文件库</button>
        <button type="button" :aria-pressed="trash" :disabled="busy" @click="switchView(true)">回收站</button>
      </div>
      <strong v-else>从我的文件添加</strong>
      <button type="button" class="refresh" :disabled="busy" @click="switchView(trash)">刷新</button>
    </div>

    <p v-if="notice" role="status">{{ notice }}</p>
    <p v-if="error || problem" role="alert" class="notice">{{ error || problem }}</p>
    <template v-if="library?.enabled && usage">
      <div class="capacity">
        <span>已用 {{ formatBytes(usage.used) }} / {{ formatBytes(usage.capacity) }}</span>
        <span v-if="usage.reserved"> · 上传预留 {{ formatBytes(usage.reserved) }}</span>
        <meter :max="usage.capacity" :value="usage.used + usage.reserved" aria-label="占用及预留空间" />
      </div>
      <UploadFile v-if="!trash" @expired="emit('expired')" @saved="saved" @busy="uploading=$event" />
      <p v-else class="retention">原件至少保留 7 天，仍有引用时继续保留。回收站内的文件仍占用空间。</p>
      <ul v-if="library.items.length">
        <li v-for="item in library.items" :key="item.id">
          <div class="row file">
            <div class="badge" aria-hidden="true">{{ item.name.split(".").pop()?.toUpperCase() }}</div>
            <div class="details">
              <strong>{{ item.name }}</strong>
              <p>{{ formatBytes(item.size) }} · {{ formatTime(item.createdAt) }}</p>
              <p v-if="item.references">已引用 {{ item.references }} 次</p>
            </div>
            <div class="row actions">
              <button v-if="picker" type="button" class="secondary" :disabled="busy || selected?.includes(item.id)"
                @click="emit('pick', item)">{{ selected?.includes(item.id) ? "已添加" : "添加" }}</button>
              <button v-else-if="trash" type="button" class="secondary" :disabled="busy" @click="move(item)">还原</button>
              <template v-else>
                <DownloadButton :name="item.name" :disabled="busy" :read="signal => api.assetsDownload({ id: item.id }, { signal })"
                  @expired="emit('expired')" @stale="load()" />
                <button type="button" class="secondary" :disabled="busy" :aria-expanded="confirm===item.id"
                  @click="confirm = confirm === item.id ? '' : item.id">移入回收站</button>
              </template>
            </div>
          </div>
          <div v-if="confirm===item.id" class="confirmation">
            <p>原件将保留至少 7 天。已有引用仍可按原权限下载。如需停止分享，请先从相应内容移除附件。</p>
            <div class="row">
              <button type="button" class="primary" :disabled="busy" @click="move(item)">确认移入</button>
              <button type="button" class="secondary" :disabled="busy" @click="confirm=''">取消</button>
            </div>
          </div>
        </li>
      </ul>
      <p v-else-if="!loading" class="status">{{ trash ? "回收站为空" : "暂无文件，可从本机上传。" }}</p>
      <button v-if="library.nextCursor" type="button" class="secondary" :disabled="busy" @click="load(true)">加载更多</button>
    </template>
    <p v-else-if="library" class="status">当前实例未启用文件存储，仍可发布文字内容。</p>
    <p v-if="loading" role="status" class="muted">正在获取文件…</p>
  </section>
</template>

<style scoped>
.library { padding: clamp(16px, 3.2vw, 28px); min-width: 0 }
.heading, .row { display: flex; flex-wrap: wrap; align-items: center; gap: 10px }
.heading { justify-content: space-between; margin-bottom: 12px }
.filters { padding: 4px; background: var(--canvas); border-radius: var(--control-radius); gap: 4px }
.filters button, .refresh { padding: 7px 16px; border-radius: var(--control-radius); font-weight: 600; color: var(--brand); min-height: 42px; background: transparent }
.filters button[aria-pressed=true] { background: var(--brand); color: var(--on-brand) }
.refresh { padding-inline: 9px; text-decoration: underline; text-underline-offset: 4px }
.capacity, .details p, .retention { font-size: .88rem; color: var(--muted) }
.capacity { margin: 16px auto 20px }
meter { display: block; width: 100%; margin-top: 3px; height: 14px }
ul { list-style: none; padding: 0; margin: 14px 0 0 }
li { padding-block: 18px }
li + li { border-top: 1px solid var(--line) }
.badge { width: 48px; height: 54px; display: grid; place-items: center; background: var(--pale); color: var(--brand); border-radius: var(--chip-radius) 14px 7px 7px; font-size: .75rem; font-weight: 750 }
.details { flex: 1 1 140px; min-width: 0 }
.actions { margin-left: auto }
.confirmation { margin-top: 16px; padding: 16px; border-radius: var(--control-radius); background: var(--warn-wash); color: var(--warn); font-size: .92rem }
.confirmation p { margin-bottom: 14px }
@media (max-width: 560px) { .actions { font-size: .9rem } .file { gap: 14px } }
</style>
