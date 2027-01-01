<script setup lang="ts">
import { ref, shallowRef } from "vue";
import { formatTime } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { useResource } from "../../../shared/resources";
import ReconcileDialog from "../../../shared/ReconcileDialog.vue";
import LoadNotice from "../../../shared/LoadNotice.vue";
import { attemptReason, deliveryStatus } from "../model/history";
import type { Delivery, Target } from "../model/directory";

const props = defineProps<{ targets: Target[] }>();
const emit = defineEmits<{ saved: [message: string] }>();
const api = useClient();
const cursor = ref<string>();
const openOnly = ref(false);
const review = shallowRef<Delivery>();
const { data, loading, error, reload } = useResource(signal =>
  api.connectorsDeliveries({ cursor: cursor.value, view: openOnly.value ? "open" : undefined }, { signal }));
function load(open: boolean, next?: string) {
  cursor.value = next;
  openOnly.value = open;
  void reload();
}
function saved() {
  review.value = undefined;
  emit("saved", "已登记核对结果。没有重新投递。");
  load(openOnly.value);
}
function label(row: Delivery) {
  return props.targets.find(t => t.id === row.endpointId && t.digest === row.endpointDigest)?.label ?? "历史接收端";
}
</script>

<template>
  <section class="card" aria-label="投递记录">
    <header class="toolbar">
      <h2>投递记录</h2>
      <div class="filters">
        <button :aria-pressed="!openOnly" @click="load(false)">全部记录</button>
        <button :aria-pressed="openOnly" @click="load(true)">待核对</button>
      </div>
    </header>
    <LoadNotice :loading="loading" :error="error" @retry="reload" />
    <ul v-if="data?.items.length" class="records">
      <li v-for="row in data.items" :key="row.id">
        <div class="record-name">
          <strong>{{ label(row) }} · {{ deliveryStatus(row) }}</strong>
          <small>{{ formatTime(row.createdAt) }} · 已尝试 {{ row.history.length }} 次
            <span v-if="row.reason"> · {{ attemptReason(row.reason) }}</span>
          </small>
          <small v-if="row.state==='retry'">最早重试时间 {{ formatTime(row.availableAt) }}</small>
          <small>投递 <code>{{ row.id }}</code></small>
          <details>
            <summary>查看投递详情</summary>
            <small>端点 {{ row.endpointId }}</small>
            <small>订阅 {{ row.subscription.id }} · 修订 {{ row.subscription.revision }}</small>
            <small>事件 {{ row.eventId }}</small>
            <small>资料 {{ row.material.id }} · 修订 {{ row.material.revision }}</small>
            <small>集合 {{ row.collection.id }} · 修订 {{ row.collection.revision }}</small>
            <ol v-if="row.history.length">
              <li v-for="attempt in row.history" :key="attempt.generation">
                第 {{ attempt.generation }} 次 · {{ formatTime(attempt.startedAt) }} ·
                {{ attempt.httpStatus ? 'HTTP ' + attempt.httpStatus : attemptReason(attempt.result) || '发送中' }}
              </li>
            </ol>
          </details>
        </div>
        <button v-if="row.state==='unknown' && !row.resolution" @click="review=row">登记核对</button>
      </li>
    </ul>
    <p v-else-if="data" class="empty">{{ openOnly ? "没有待核对的投递。" : "暂无投递记录。" }}</p>
    <footer v-if="cursor || data?.nextCursor" class="toolbar">
      <button v-if="cursor" @click="load(openOnly)">回到首页</button>
      <button v-if="data?.nextCursor" @click="load(openOnly, data.nextCursor)">下一页</button>
    </footer>
  </section>
  <ReconcileDialog v-if="review" title="核对投递结果" :record="review" :submit="api.connectorsReviewDelivery"
    guidance="请向接收方核实下方投递编号。" warning="此操作不会再次投递。" @close="review=undefined" @saved="saved">
    <p>{{ label(review) }} · {{ formatTime(review.createdAt) }}</p>
  </ReconcileDialog>
</template>
<style scoped>
header { justify-content: space-between }
summary { cursor: pointer; width: fit-content; color: var(--accent); margin-top: .4rem; font-size: .85rem }
code { user-select: all }
ol { margin: .6rem 0 0; padding: 0; font-size: .87rem; color: var(--muted) }
.records ol li { display: block; padding: .45rem 0; border: 0 }
@media (max-width: 570px) {
  .records > li { align-items: stretch; flex-direction: column }
  .record-name { flex-basis: auto }
}
</style>
