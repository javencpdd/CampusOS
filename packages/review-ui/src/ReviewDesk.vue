<script setup lang="ts">
import { ref, shallowRef } from "vue";
import type { ModerationUserReviewQueueResult as Page, ModerationUserReviewBoardsResult as Boards } from "@campusos/api-client/web";
import { commandFor, formatTime, stateLabel, actionLabel, kindLabel, useRequest, type Detail, type ReviewAPI } from "./model";
import CaseDetail from "./CaseDetail.vue";
import "./review.css";

const props = defineProps<{ api: ReviewAPI }>();
const emit = defineEmits<{ expired: [] }>();
const boards = shallowRef<Boards["items"]>();
const board = ref("");
const view = ref("pending");
const page = shallowRef<Page>();
const detail = shallowRef<Detail>();
const cursor = ref("");
const saved = ref("");
const command = commandFor();
const { run, error, loading } = useRequest(() => emit("expired"), () => {
  page.value = detail.value = undefined;
  boards.value = undefined;
});

function reopen() {
  saved.value = "";
  page.value = detail.value = undefined;
  boards.value = undefined;
  void run(signal => props.api.boards({ signal }), result => {
    boards.value = result.items;
    if (!result.items.some(b => b.id === board.value)) board.value = result.items[0]?.id ?? "";
    if (board.value) load();
  });
}

function load(position = "", mode = view.value, notice = "") {
  page.value = detail.value = undefined;
  view.value = mode;
  cursor.value = position;
  saved.value = notice;
  void run(signal => props.api.queue({ boardId: board.value, view: mode, cursor: position || undefined }, { signal }),
    data => { page.value = data; });
}

function read(id: string) {
  saved.value = "";
  page.value = undefined;
  void run(signal => props.api.detail({ id }, { signal }), result => { detail.value = result; });
}

function decide(action: string, reason: string) {
  const current = detail.value;
  if (!current || loading.value || !current.actions.includes(action)) return;
  const { id: caseId, revision: expectedRevision } = current.case;
  const { id, ...input } = command({ id: caseId, expectedRevision, targetRevision: current.currentRevision, action, reason });
  void run(signal => props.api.decide({ id }, input, { signal }), () => load("", view.value, "已处理 · " + actionLabel(action)));
}

reopen();
</script>

<template>
  <section class="review-ui" aria-label="案件工作台">
    <div v-if="!detail" class="review-controls">
      <label v-if="boards?.length">审核版块
        <select v-model="board" @change="load()">
          <option v-for="b in boards" :key="b.id" :value="b.id">{{ b.name }}</option>
        </select>
      </label>
      <button class="quiet" @click="reopen">刷新审核范围</button>
    </div>
    <p v-if="saved" class="success" role="status">{{ saved }}</p>
    <p v-if="error" role="alert">{{ error }}</p>
    <CaseDetail v-if="detail" :key="detail.case.id" :detail="detail" :busy="loading"
      :api="api" @back="load(cursor)" @decide="decide" @expired="emit('expired')" @stale="reopen" />
    <template v-else>
      <div v-if="boards?.length" class="review-tabs">
        <button :aria-pressed="view==='pending'" @click="load('', 'pending')">待处理</button>
        <button :aria-pressed="view==='history'" @click="load('', 'history')">已结案</button>
      </div>
      <p v-if="loading" class="review-empty" role="status">正在读取案件…</p>
      <p v-else-if="!error && !boards?.length" class="review-empty">当前没有获授权且已启用的版块。</p>
      <template v-else-if="page">
        <slot name="tools" :page="page" :refresh="() => load(cursor)" />
        <p v-if="page.items.length===0" class="review-empty">{{ view === "history" ? "这里还没有结案记录。" : "暂无待处理案件。" }}</p>
        <ul v-else>
          <li v-for="item in page.items" :key="item.id" class="review-row">
            <div>
              <strong>{{ kindLabel(item.target.targetKind) }}举报 · {{ item.count }} 条</strong>
              <small>案件 {{ item.id.slice(0,8) }} · {{ formatTime(item.createdAt) }}</small>
              <slot name="annotation" :page="page" :item="item" />
            </div>
            <span class="flag">{{ stateLabel(item.state) }}</span>
            <button class="quiet" @click="read(item.id)">查看案件</button>
          </li>
        </ul>
        <div v-if="cursor || page.nextCursor" class="review-tabs">
          <button v-if="cursor" class="quiet" @click="load()">回到首页</button>
          <button v-if="page.nextCursor" class="quiet" @click="load(page.nextCursor)">下一页</button>
        </div>
      </template>
    </template>
  </section>
</template>
