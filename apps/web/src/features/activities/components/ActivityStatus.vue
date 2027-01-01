<script setup lang="ts">
import { ref, shallowRef, watch } from "vue";
import { formatTime, useRequest } from "@campusos/ui";
import { commandFor } from "@campusos/http-client";
import type { RequestOptions } from "@campusos/http-client";
import type { StatusView, Verb } from "../model/status";

const props = defineProps<{
  id: string; revision: number; title: string; verbs: Record<string, Verb>; archived?: boolean;
  read: (id: string, signal: AbortSignal) => Promise<StatusView>;
  change: (path: { id: string }, body: { commandId: string; expectedRevision: number; threadRevision: number; action: string },
    options?: RequestOptions) => Promise<{ id: string; revision: number }>;
}>();
const emit = defineEmits<{ expired: []; stale: []; refresh: [] }>();
const pending = ref("");
const item = shallowRef<StatusView>();
const command = commandFor();
const success = ref("");
const { run, loading, error } = useRequest(() => emit("expired"), status => {
  item.value = undefined;
  if (status === 404 || status === 403) emit("stale");
});

function load(message = "") {
  const id = props.id;
  item.value = undefined;
  pending.value = "";
  success.value = message;
  void run(signal => props.read(id, signal), result => {
    if (result.id !== id || result.threadRevision !== props.revision) return emit("stale");
    if (result.archived !== !!props.archived) return emit("refresh");
    item.value = result;
  });
}
function submit() {
  const current = item.value;
  const action = pending.value;
  if (!current || loading.value || !current.actions.includes(action)) return;
  const { id, ...body } = command({ id: props.id, threadRevision: props.revision, expectedRevision: current.revision, action });
  success.value = "";
  void run(signal => props.change({ id }, body, { signal }), () => {
    if (props.verbs[action].terminal) emit("refresh");
    else load("状态已更新");
  });
}
watch(() => [props.id, props.revision], () => load(), { immediate: true });
</script>

<template>
  <section class="activity" :aria-label="title + '进度'">
    <div class="top">
      <h2>{{ title }}<span v-if="item">{{ item.state }}</span></h2>
      <button type="button" class="refresh" :disabled="loading" @click="load()">刷新状态</button>
    </div>
    <p v-if="loading" role="status">正在更新…</p>
    <p v-if="error" class="notice" role="alert">{{ error }}</p>
    <p v-if="success" class="success" role="status">{{ success }}</p>
    <template v-if="item">
      <p v-if="item.note">{{ item.note }}</p>
      <p v-if="archived" class="archive">已移出公共列表，原讨论仍可通过链接查看。</p>
      <p class="muted">最近更新 {{ formatTime(item.changedAt) }}</p>
      <div v-if="!pending && item.actions.length" class="choices">
        <template v-for="action in item.actions" :key="action">
          <button v-if="verbs[action]" type="button" class="secondary" :disabled="loading"
            @click="pending=action">{{ verbs[action].title }}</button>
        </template>
      </div>
      <section v-else-if="verbs[pending]" class="confirm">
        <p>{{ verbs[pending].explanation }}</p>
        <p v-if="verbs[pending].terminal">确认后无法再次变更状态，帖子将移出公共列表。有链接的社区成员仍能阅读与举报。</p>
        <div class="choices">
          <button type="button" class="primary" :disabled="loading" @click="submit">确认{{ verbs[pending].title }}</button>
          <button type="button" class="secondary" :disabled="loading" @click="pending=''">取消</button>
        </div>
      </section>
    </template>
  </section>
</template>

<style scoped>
.activity { border-radius: var(--panel-radius); margin: 24px 0 0; padding: 14px 20px 20px; font-size: .93rem; background: var(--canvas) }
.top, .choices, h2 { display: flex; flex-wrap: wrap; align-items: center; gap: 8px }
h2 { font-size: 1.08rem }
h2 span { padding: .3em .7em; font-size: .84em; background: var(--ok-wash); color: var(--ok); border-radius: 25px }
.top { justify-content: space-between }
.choices { margin-top: 15px }
.refresh { color: var(--brand); font-size: .95em; min-height: 42px; text-decoration: underline; text-underline-offset: 4px; background: transparent }
.muted, .success { margin-top: 5px; font-size: .9em }
.success { color: var(--ok) }
.confirm { background: var(--paper); margin-top: 14px; padding: 14px 16px; border-radius: var(--control-radius) }
.confirm p + p { color: var(--warn); margin-top: 8px }
@media (max-width: 450px) {
  .activity { padding-inline: 13px }
  .primary, .secondary { padding-inline: 12px }
}
</style>
