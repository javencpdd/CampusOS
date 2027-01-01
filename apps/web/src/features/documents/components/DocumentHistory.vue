<script setup lang="ts">
import { onMounted, ref, shallowRef } from "vue";
import type { DocumentsHistoryResult } from "@campusos/api-client/web";
import { DownloadButton, formatTime, formatBytes, useRequest } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import type { DocumentItem, Intent } from "../model/documents";

const props = defineProps<{ item: DocumentItem; busy: boolean }>();
const emit = defineEmits<{ expired: []; stale: []; submit: [value: Intent] }>();
const api = useClient();
const { run, loading, error } = useRequest(() => emit("expired"), () => emit("stale"));
const history = shallowRef<DocumentsHistoryResult>();
const removing = ref<number>();
const path = { id: props.item.id };
const revision = String(props.item.revision);
function load() {
  const previous = history.value;
  void run(signal => api.documentsHistory(path, { revision, before: previous?.nextBefore }, { signal }), result => {
    if (previous) result.items = previous.items.concat(result.items);
    history.value = result;
  });
}
onMounted(load);
</script>
<template>
  <div>
    <p class="muted">切换当前版本后，原有版本仍可下载。文档始终仅自己可见。</p>
    <ol v-if="history">
      <li v-for="v in history.items" :key="v.number">
        <div>
          <strong>版本 {{ v.number }} · {{ v.name }}</strong>
          <span v-if="v.number === item.current.number" class="tag">当前</span>
          <p class="muted">{{ formatTime(v.createdAt) }} · {{ formatBytes(v.size) }}</p>
        </div>
        <div class="actions">
          <DownloadButton :name="v.name" :disabled="busy"
            :read="signal => api.documentsDownload(path, { revision, version: String(v.number) }, { signal })"
            @expired="emit('expired')" @stale="emit('stale')" />
          <template v-if="v.number !== item.current.number">
            <button class="secondary" :disabled="busy" @click="emit('submit', { type: 'select', item, version: v.number })">设为当前</button>
            <button class="secondary" :disabled="busy" :aria-expanded="removing === v.number" @click="removing = v.number">移除版本</button>
          </template>
        </div>
        <div v-if="removing === v.number" class="actions confirm">
          <p>移除后无法从文档中恢复该版本。文件库和其他引用不受影响。</p>
          <button class="primary" :disabled="busy" @click="emit('submit', { type: 'remove', item, version: v.number })">确认移除版本 {{ v.number }}</button>
          <button class="secondary" :disabled="busy" @click="removing = undefined">取消</button>
        </div>
      </li>
    </ol>
    <p v-if="loading" role="status">正在读取版本…</p>
    <p v-if="error" class="notice" role="alert">{{ error }}</p>
    <button v-if="error || history?.nextBefore" class="secondary" :disabled="loading || busy" @click="load">{{ error ? "重试" : "更早的版本" }}</button>
  </div>
</template>
<style scoped>
ol { list-style: none; margin: 14px 0; padding: 0 }
li { display: grid; gap: 10px; padding: 16px 0; border-top: 1px solid var(--line) }
.actions { display: flex; flex-wrap: wrap; gap: 8px }
.confirm { padding: 14px; background: var(--canvas); border-radius: var(--control-radius) }
.confirm p { width: 100% }
.tag { margin-left: 8px; background: var(--pale); border-radius: var(--chip-radius); padding: 2px 8px; font-size: .84rem; font-weight: 600 }
</style>
