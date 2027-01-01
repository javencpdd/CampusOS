<script setup lang="ts">
import { ref } from "vue";
import { formatTime } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { useResource } from "../../../shared/resources";
import LoadNotice from "../../../shared/LoadNotice.vue";
import { operations } from "../model/history";
import type { Receipt, Target } from "../model/directory";

const props = defineProps<{ targets: Target[] }>();
const api = useClient();
const cursor = ref<string>();
const { data, loading, error, reload } = useResource(signal => api.connectorsReceipts({ cursor: cursor.value }, { signal }));
function load(next?: string) {
  cursor.value = next;
  void reload();
}
function subject(row: Receipt) {
  const target = props.targets.find(t => t.permission?.id === row.binding.id);
  return target?.permission?.revision === row.binding.revision && target.permission.current ? target.label : "历史授权";
}
</script>

<template>
  <section class="card" aria-label="访问回执">
    <header class="toolbar"><h2>访问回执</h2><span class="muted">仅显示成功访问的操作与数量</span></header>
    <LoadNotice :loading="loading" :error="error" @retry="reload" />
    <ul v-if="data?.items.length" class="records">
      <li v-for="row in data.items" :key="row.id">
        <div class="record-name">
          <strong>{{ subject(row) }} · {{ operations[row.operation] }}</strong>
          <small>{{ formatTime(row.recordedAt) }} · 返回 {{ row.count }} 条</small>
          <details>
            <summary>核对编号</summary>
            <small>请求 {{ row.requestId }}</small>
            <small>授权 {{ row.binding.id }} · 修订 {{ row.binding.revision }}</small>
            <small>关联 {{ row.correlationId }}</small>
          </details>
        </div>
      </li>
    </ul>
    <p v-else-if="data" class="empty">还没有机器访问记录。</p>
    <footer v-if="cursor || data?.nextCursor" class="toolbar">
      <button v-if="cursor" @click="load()">回到首页</button>
      <button v-if="data?.nextCursor" @click="load(data.nextCursor)">下一页</button>
    </footer>
  </section>
</template>
<style scoped>
summary { cursor: pointer; width: fit-content; color: var(--accent); margin-top: .3rem; font-size: .85rem }
</style>
