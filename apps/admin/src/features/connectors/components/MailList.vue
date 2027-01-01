<script setup lang="ts">
import { ref, shallowRef } from "vue";
import type { ConnectorsMailResult } from "@campusos/api-client/admin";
import { formatTime } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { useResource } from "../../../shared/resources";
import ReconcileDialog from "../../../shared/ReconcileDialog.vue";
import LoadNotice from "../../../shared/LoadNotice.vue";
import { deliveryStatus } from "../model/history";

const emit = defineEmits<{ saved: [message: string] }>();
const api = useClient();
const cursor = ref<string>();
const active = ref(false);
const review = shallowRef<ConnectorsMailResult["items"][number]>();
const { data, loading, error, reload } = useResource(signal =>
  api.connectorsMail({ cursor: cursor.value, view: active.value ? "open" : undefined }, { signal }));
function load(open: boolean, next?: string) {
  active.value = open;
  cursor.value = next;
  void reload();
}
function saved() {
  review.value = undefined;
  emit("saved", "已核对邮件状态。没有重发邮件。");
  load(active.value);
}
</script>

<template>
  <section class="card" aria-label="验证邮件投递">
    <header class="toolbar">
      <h2>邮件投递</h2>
      <div class="filters">
        <button :aria-pressed="!active" @click="load(false)">全部记录</button>
        <button :aria-pressed="active" @click="load(true)">待核对</button>
      </div>
    </header>
    <LoadNotice :loading="loading" :error="error" @retry="reload" />
    <template v-if="data">
      <p v-if="data.available" class="explain">网关已配置。网关接收后，邮件仍可能延迟到达或退回。</p>
      <p v-else class="warning">邮件网关未启用。请先配置支持按编号去重的事务邮件服务。</p>
      <ul v-if="data.items.length" class="records">
        <li v-for="row in data.items" :key="row.id">
          <div class="record-name">
            <strong>{{ deliveryStatus(row) }}</strong>
            <small>{{ formatTime(row.createdAt) }} · 已尝试 {{ row.attempts }} 次</small>
            <small>投递 <code>{{ row.id }}</code></small>
          </div>
          <button v-if="row.state==='unknown' && !row.resolution" @click="review=row">登记核对</button>
        </li>
      </ul>
      <p v-else class="empty">{{ active ? "没有待核对的邮件。" : "暂无邮件投递记录。" }}</p>
      <footer v-if="cursor || data.nextCursor" class="toolbar">
        <button v-if="cursor" @click="load(active)">回到首页</button>
        <button v-if="data.nextCursor" @click="load(active, data.nextCursor)">下一页</button>
      </footer>
    </template>
  </section>
  <ReconcileDialog v-if="review" title="核对邮件投递" :record="review" :submit="api.connectorsReviewMail"
    guidance="请在邮件网关核对下方投递编号。" warning="此操作不会重发邮件。" @close="review=undefined" @saved="saved" />
</template>
<style scoped>
header { justify-content: space-between }
.explain { background: var(--wash); color: var(--accent); padding: .9rem 1.25rem; margin: 0 }
code { user-select: all }
@media (max-width: 570px) {
  .records li { align-items: stretch; flex-direction: column }
  .record-name { flex-basis: auto }
}
</style>
