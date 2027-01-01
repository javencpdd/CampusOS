<script setup lang="ts">
import { computed, onMounted, shallowRef } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useRequest } from "@campusos/ui";
import type { CommunityListBoardsResult } from "@campusos/api-client/web";
import { useClient } from "../../../shared/api";
import type { CommonFields } from "../model/drafts";

const props = defineProps<{
  title: string; subtitle: string; hint: string; kind: string; fields: CommonFields;
  attempted: boolean; reason?: string; prefix: string;
  publish: (values: CommonFields, signal: AbortSignal) => Promise<{ id: string }>;
}>();
const emit = defineEmits<{ expired: []; forget: [] }>();
const route = useRoute();
const router = useRouter();
const api = useClient();
const boards = shallowRef<CommunityListBoardsResult["items"]>();
const { run, error, loading } = useRequest(() => emit("expired"));
const { run: write, error: failure, loading: busy } = useRequest(() => emit("expired"));
const data = props.fields;
const length = computed(() => Array.from(props.prefix + (data.location.trim() ? " · " + data.location.trim() : "")
  + "\n" + data.body.trim()).length);
const issue = computed(() => {
  if (!boards.value?.some(b => b.id === data.boardId)) return "请选择版块。";
  if (props.reason) return props.reason;
  if (Array.from(data.location.trim()).length > 80) return "地点最多 80 个字符。";
  if (!data.title.trim() || !data.body.trim()) return "请填写标题和详细说明。";
  if (Array.from(data.title.trim()).length > 160 || length.value > 20000) return "标题限 160 字，正文含信息摘要限 20000 字。";
  return "";
});

function load() {
  void run(signal => api.communityListBoards({ signal }), result => {
    boards.value = result.items;
    if (!data.boardId) data.boardId = result.items.find(b => b.id === route.query.boardId)?.id ||
      (result.items.length === 1 ? result.items[0].id : "");
    if (!result.items.some(b => b.id === data.boardId)) data.boardId = "";
  });
}
function submit() {
  if (busy.value || issue.value) return;
  const values = { title: data.title.trim(), boardId: data.boardId, location: data.location.trim(), body: data.body.trim() };
  void write(signal => props.publish(values, signal), result => {
    emit("forget");
    void router.replace({ name: "thread", params: { id: result.id } });
  });
}
onMounted(load);
</script>

<template>
  <div class="composer">
    <nav aria-label="当前位置"><RouterLink to="/">校园社区</RouterLink> /
      <RouterLink :to="{ name: 'home', query: { kind, boardId: data.boardId || undefined } }">{{ title }}</RouterLink>
    </nav>
    <section class="panel">
      <h1>发布{{ title }}</h1>
      <p class="muted">{{ subtitle }}</p>
      <p v-if="loading" role="status">正在加载版块…</p>
      <div v-else-if="error" class="notice" role="alert">
        <p>{{ error }}</p>
        <button class="secondary" @click="load">重试</button>
      </div>
      <p v-else-if="!boards?.length">暂无开放版块。</p>
      <form v-else @submit.prevent="submit">
        <fieldset :disabled="busy">
          <div class="layout">
            <div class="field">
              <label for="activity-board">版块</label>
              <select id="activity-board" v-model="data.boardId" required>
                <option disabled value="">请选择</option>
                <option v-for="b in boards" :key="b.id" :value="b.id">{{ b.name }}</option>
              </select>
            </div>
            <slot></slot>
            <div class="field">
              <label for="activity-place">校内地点（可选）</label>
              <input id="activity-place" v-model="data.location" placeholder="如图书馆正门" />
            </div>
          </div>
          <div class="field">
            <label for="activity-title">标题</label>
            <input id="activity-title" v-model="data.title" required :placeholder="hint" />
          </div>
          <div class="field">
            <label for="activity-body">详细说明</label>
            <textarea id="activity-body" v-model="data.body" rows="5" required placeholder="请写明情况，在帖子下回复沟通。"></textarea>
          </div>
          <p class="guidance">面向社区成员发布。请勿填写私人联系方式、宿舍号等敏感信息。草稿仅保留在本标签页，刷新或退出后清除。</p>
          <p v-if="failure" class="notice" role="alert">{{ failure }}</p>
          <p v-else-if="attempted && !busy" role="status" class="notice">上次提交未确认，可核对我的帖子或按原内容重试。</p>
          <footer>
            <span class="muted">{{ issue || ("正文含摘要 " + length + " / 20000") }}</span>
            <button class="primary" type="submit" :disabled="busy || !!issue">{{ busy ? "正在发布…" : "确认发布" }}</button>
          </footer>
        </fieldset>
      </form>
    </section>
  </div>
</template>

<style scoped>
.composer { max-width: 820px; margin-inline: auto }
nav, .muted, .guidance { font-size: .92rem; color: var(--muted) }
nav { margin-bottom: 18px; word-spacing: .25rem }
.panel { padding: clamp(18px, 4vw, 38px) }
h1 { font-size: clamp(24px, 3vw, 30px); margin-bottom: 10px }
.layout { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(100%, 225px), 1fr)); column-gap: 18px }
fieldset { min-width: 0; padding: 0; margin: 0; border: 0 }
textarea { resize: vertical }
.guidance { margin-top: 20px; background: var(--canvas); padding: 12px 16px; border-radius: var(--control-radius) }
footer { display: flex; align-items: center; flex-wrap: wrap; gap: 14px; margin-top: 20px }
.primary { margin-left: auto }
</style>
