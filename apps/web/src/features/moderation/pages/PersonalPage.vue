<script setup lang="ts">
import { ref, shallowRef, watch } from "vue";
import { useRoute } from "vue-router";
import type { ModerationPersonalResult } from "@campusos/api-client/web";
import { commandFor, formatTime, stateLabel, kindLabel, useRequest } from "@campusos/review-ui";
import { useClient } from "../../../shared/api";

const props = defineProps<{ generation: number }>();
const emit = defineEmits<{ expired: [generation: number] }>();
const api = useClient();
const route = useRoute();
const results = shallowRef<ModerationPersonalResult>();
const mine = ref(false);
const cursor = ref("");
const command = commandFor();
const appeal = ref("");
const reason = ref("");
const notice = ref("");
const { run, loading, error } = useRequest(() => emit("expired", props.generation), () => {
  appeal.value = "";
  results.value = undefined;
});

function load(position = "", message = "") {
  results.value = undefined;
  cursor.value = position;
  notice.value = message;
  appeal.value = reason.value = "";
  const query = { view: mine.value ? "actions" : "reports", cursor: position || undefined };
  void run(signal => api.moderationPersonal(query, { signal }), page => { results.value = page; });
}

function submit(id: string, expectedRevision: number) {
  if (loading.value || !reason.value.trim()) return;
  const { caseId, ...input } = command({ caseId: id, expectedRevision, reason: reason.value.trim() });
  void run(signal => api.moderationAppeal({ id: caseId }, input, { signal }), () => load("", "申诉已提交，等待其他审核员复核。"));
}

watch(() => route.query.view, view => { mine.value = view === "actions"; load(); }, { immediate: true });
</script>
<template>
  <section class="personal">
    <nav><RouterLink to="/">校园社区</RouterLink><RouterLink to="/review">版块审核</RouterLink></nav>
    <h1>举报与申诉</h1>
    <div class="panel">
      <div class="tabs">
        <RouterLink to="/cases" :aria-current="!mine ? 'page' : 'false'">我的举报</RouterLink>
        <RouterLink to="/cases?view=actions" :aria-current="mine ? 'page' : 'false'">内容处置</RouterLink>
        <button class="secondary" :disabled="loading" @click="load()">刷新</button>
      </div>
      <p v-if="notice" role="status">{{ notice }}</p>
      <p v-if="error" class="notice" role="alert">{{ error }}</p>
      <template v-if="results">
        <p v-if="results.items.length===0" class="muted">{{ mine ? "你的内容暂无撤回记录。" : "你还没有提交过举报。" }}</p>
        <article v-for="item in results.items" :key="item.id">
          <div class="headline">
            <h2>{{ kindLabel(item.target.targetKind) }} · 案件 {{ item.id.slice(0,8) }}</h2>
            <strong>{{ stateLabel(item.state) }}</strong>
          </div>
          <small>更新于 {{ formatTime(item.updatedAt) }}</small>
          <p>{{ mine ? "处置理由" : "举报说明" }}　{{ item.reason }}</p>
          <RouterLink v-if="item.target.targetKind === 'thread' && ['dismissed','restored','pending','escalated'].includes(item.state)"
            :to="{ name: 'thread', params: { id: item.target.targetId } }">查看原帖</RouterLink>
          <template v-if="mine && item.state === 'withdrawn'">
            <button v-if="appeal !== item.id" class="secondary" @click="appeal=item.id; reason=''">提出申诉</button>
            <form v-else @submit.prevent="submit(item.id, item.revision)">
              <label>申诉理由<textarea v-model="reason" rows="4" maxlength="500" required :disabled="loading"></textarea></label>
              <small>请一次说明需要复核的情况，每个撤回决定只能申诉一次。</small>
              <div class="actions">
                <button class="primary" :disabled="loading || !reason.trim()">提交申诉</button>
                <button type="button" class="secondary" :disabled="loading" @click="appeal=''">取消</button>
              </div>
            </form>
          </template>
        </article>
        <div v-if="cursor || results.nextCursor" class="actions">
          <button v-if="cursor" class="secondary" @click="load()">回到首页</button>
          <button v-if="results.nextCursor" class="secondary" @click="load(results.nextCursor)">下一页</button>
        </div>
      </template>
      <p v-else-if="loading" role="status">正在读取…</p>
    </div>
  </section>
</template>
<style scoped>
.personal { max-width: 820px; margin: auto }
nav, .headline, .tabs, .actions { display: flex; flex-wrap: wrap; gap: .8rem; align-items: center; justify-content: space-between }
h1 { margin-block: 1.3rem }
h2 { font-size: 1.09rem }
.panel { padding: clamp(15px, 4vw, 30px) }
.tabs { margin-bottom: 1.1rem; justify-content: flex-start }
.tabs a { color: var(--muted); text-decoration: none; font-size: .93rem }
.tabs button { margin-left: auto; padding: .5rem .7rem; font-size: .91rem }
.tabs a[aria-current=page] { color: var(--brand); font-weight: 650; text-decoration: underline; text-underline-offset: 6px }
article { border-top: 1px solid var(--line); padding-block: 1.35rem }
small { display: block; color: var(--muted) }
strong { color: var(--brand); background: var(--pale); border-radius: var(--control-radius); padding: 3px 11px; font-size: .86rem }
p { white-space: pre-wrap; margin-block: .7rem }
textarea { display: block; margin-block: .6rem }
.actions { justify-content: flex-start; margin-top: 1rem }
</style>
