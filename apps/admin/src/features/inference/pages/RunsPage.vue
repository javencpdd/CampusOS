<script setup lang="ts">
import { ref } from "vue";
import { useClient } from "../../../shared/api";
import { useResource } from "../../../shared/resources";
import LoadNotice from "../../../shared/LoadNotice.vue";
import ReconcileRun from "../components/ReconcileRun.vue";
import { states, reasons, type Run } from "../model/policy";
const emit = defineEmits<{ updated: [] }>();
const api = useClient();
const open = ref(false);
const cursor = ref("");
const selected = ref<Run>();
const { data, loading, error, reload } = useResource(signal => api.inferenceRecords({
  view: open.value ? "open" : undefined, cursor: cursor.value || undefined,
}, { signal }));
function load(onlyOpen = open.value, position = "") {
  cursor.value = position;
  open.value = onlyOpen;
  void reload();
}
function saved() {
  selected.value = undefined;
  emit("updated");
  load();
}
</script>
<template>
  <section class="card" aria-label="运行记录">
    <div class="toolbar">
      <div class="filters">
        <button :aria-pressed="!open" @click="load(false)">全部记录</button>
        <button :aria-pressed="open" @click="load(true)">待核对</button>
      </div>
      <button @click="load()">刷新记录</button>
    </div>
    <LoadNotice :loading="loading" :error="error" @retry="reload" />
    <template v-if="data">
      <ul v-if="data.items.length" class="records">
        <li v-for="item in data.items" :key="item.id">
          <div class="record-name">
            <strong>{{ item.providerId }} · {{ item.modelId }}</strong>
            <small>{{ new Date(item.createdAt).toLocaleString() }} · {{ item.inputBytes }} B 入 / {{ item.outputBytes }} B 出</small>
            <details>
              <summary>运行详情</summary>
              <p>运行 ID　{{ item.id }}</p>
              <p>管理员　{{ item.adminId }}</p>
              <p>场景　{{ item.sceneId }} · 修订 {{ item.sceneRevision }}</p>
              <p>计费日　{{ item.day }} UTC</p>
              <p v-if="item.reason">原因　{{ reasons[item.reason] }}</p>
              <template v-if="item.reviewedAt">
                <p>{{ item.reviewReason === "gateway-receipt" ? "网关回执" : "服务商账单" }}　{{ item.evidenceId }}</p>
                <p>核对人　{{ item.reviewedBy }}</p>
                <p>{{ new Date(item.reviewedAt).toLocaleString() }}</p>
              </template>
            </details>
          </div>
          <span class="tag" :class="{ active: item.state === 'completed' }">
            {{ item.resolution ? (item.resolution === "billed" ? "已计费" : "未计费") : states[item.state] }}
          </span>
          <button v-if="item.state === 'unknown' && !item.resolution" @click="selected = item">核对计费</button>
        </li>
      </ul>
      <p v-else class="empty">{{ open ? "没有待核对的请求" : "尚无试用记录" }}</p>
      <div v-if="cursor || data.nextCursor" class="toolbar">
        <button v-if="cursor" @click="load()">回到首页</button>
        <button v-if="data.nextCursor" @click="load(open, data.nextCursor)">下一页</button>
      </div>
    </template>
    <ReconcileRun v-if="selected" :item="selected" @close="selected = undefined" @saved="saved" />
  </section>
</template>
<style scoped>
details { margin-top: .5rem; font-size: .9rem }
summary { cursor: pointer; color: var(--brand) }
@container workspace (max-width: 560px) {
  .records li { display: grid; grid-template-columns: minmax(0,1fr) auto; align-items: start }
  .records li button { grid-column: 2 }
  .tag { margin: 0 }
}
</style>
