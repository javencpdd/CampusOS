<script setup lang="ts">
import TagFields from "../components/TagFields.vue";
import { DialogPanel } from "@campusos/ui";
import { computed, onMounted, onUnmounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ApiError } from "@campusos/http-client";
import { useClient } from "../../../shared/api";
import { listing, publish, type Board } from "../api";
import { useDraft } from "../model/draft";
import { publisher } from "../model/publish";

const props = defineProps<{ generation: number }>();
const emit = defineEmits<{ expired: [generation: number] }>();
const client = useClient();
const sources = listing(client);
const route = useRoute();
const router = useRouter();
const draft = useDraft();
const data = draft.data;

const boards = ref<Board[]>([]);
const phase = ref<"loading" | "ready" | "error">("loading");
const failed = ref("");
const titleLength = computed(() => Array.from(data.title.trim()).length);
const bodyLength = computed(() => Array.from(data.body.trim()).length);
const valid = computed(() => phase.value === "ready" && titleLength.value > 0 && titleLength.value <= 160
  && data.tags.every(tag => Array.from(tag.trim().normalize("NFKC")).length <= 24)
  && bodyLength.value > 0 && bodyLength.value <= 20_000 && boards.value.some(board => board.id === data.boardId));
const expire = () => emit("expired", props.generation);
const { busy, message, submit, close } = publisher(draft, publish(client),
  id => { void router.replace({ name: "thread", params: { id } }); }, expire);
let loadTask: AbortController | undefined;

async function loadBoards() {
  loadTask?.abort();
  const task = new AbortController();
  loadTask = task;
  phase.value = "loading";
  try {
    const items = await sources.boards(task.signal);
    if (task.signal.aborted) return;
    boards.value = items;
    if (data.boardId && !items.find(board => board.id === data.boardId)) {
      data.boardId = "";
      message.value = "原来的版块已停用，请为草稿重新选择版块。";
    } else if (!data.boardId && !data.title && !data.body) {
      const board = items.find(b => b.id === route.query.boardId);
      data.boardId = board?.id ?? (items.length === 1 ? items[0].id : "");
    }
    phase.value = "ready";
  } catch (err) {
    if (task.signal.aborted) return;
    if (err instanceof ApiError && err.status === 401) return expire();
    failed.value = err instanceof ApiError ? err.requestId : "";
    phase.value = "error";
  }
}
const erasing = ref(false);
function reset() {
  erasing.value = false;
  draft.clear();
  message.value = "";
  if (boards.value.length === 1) data.boardId = boards.value[0].id;
}
onMounted(loadBoards);
onUnmounted(() => { close(); loadTask?.abort(); });
</script>

<template>
  <div class="writer">
    <nav aria-label="当前位置"><RouterLink to="/">校园社区</RouterLink><span>/</span>写帖子
      <RouterLink class="switch" :to="{ name: 'new-article', query: { boardId: data.boardId || undefined } }">写文章与添加附件</RouterLink>
    </nav>
    <div class="panel editor">
      <h1>发布帖子</h1>
      <p class="intro">草稿暂存在此标签页，刷新页面或退出登录后清除。</p>
      <div v-if="phase === 'loading'" class="status" role="status">正在加载版块…</div>
      <section v-else-if="phase === 'error'" class="status" role="alert">
        <h2>暂时无法加载版块</h2>
        <p v-if="failed">请求编号 {{ failed }}</p>
        <button class="secondary" @click="loadBoards">重新加载</button>
      </section>
      <section v-else-if="!boards.length" class="status" role="status">
        <h2>暂无开放版块</h2>
        <p>管理员开放版块后就可以发布帖子。</p>
        <RouterLink to="/">返回校园社区</RouterLink>
      </section>
      <form v-else @submit.prevent="valid && submit()">
        <fieldset :disabled="busy">
          <div class="settings">
            <div class="field">
              <label for="board">发布版块</label>
              <select id="board" v-model="data.boardId" required>
                <option disabled value="">选择一个版块</option>
                <option v-for="board in boards" :key="board.id" :value="board.id">{{ board.name }}</option>
              </select>
            </div>
            <div class="field">
              <label for="visibility">可见范围</label>
              <select id="visibility" v-model="data.visibility">
                <option value="members">社区成员可见</option>
                <option value="owner">仅自己可见</option>
              </select>
            </div>
          </div>
          <div class="field">
            <div class="caption">
              <label for="title">标题</label>
              <span id="title-count" :class="{ excess: titleLength > 160 }">{{ titleLength }} / 160</span>
            </div>
            <input id="title" v-model="data.title" placeholder="一句话概括你想分享的内容" required
              aria-describedby="title-count" :aria-invalid="titleLength > 160" />
          </div>
          <div class="field">
            <div class="caption">
              <label for="body">正文</label>
              <span id="body-count" :class="{ excess: bodyLength > 20_000 }">{{ bodyLength }} / 20000</span>
            </div>
            <textarea id="body" v-model="data.body" rows="7" placeholder="写下你的见闻或想法…" required
              aria-describedby="body-count" :aria-invalid="bodyLength > 20_000"></textarea>
          </div>
          <TagFields v-model="data.tags" />
          <div v-if="message" role="alert" class="notice">{{ message }}</div>
          <div v-else-if="data.attempted && !busy" class="notice" role="status">上一次提交尚未确认，请检查我的帖子或按原内容重试。</div>
          <footer>
            <button v-if="data.title || data.body || data.tags.length" type="button" class="erase" @click="erasing=true">清空草稿</button>
            <button type="submit" class="primary" :disabled="!valid || busy">{{ busy ? "正在发布…" : "确认发布" }}</button>
          </footer>
        </fieldset>
      </form>
    </div>
    <DialogPanel v-if="erasing" title="清空草稿" :busy="busy" @close="erasing=false">
      <p>清空后无法恢复这份草稿。确定继续吗？</p>
      <footer>
        <button class="secondary" type="button" @click="erasing=false">保留草稿</button>
        <button class="primary clear" type="button" @click="reset">确认清空</button>
      </footer>
    </DialogPanel>
  </div>
</template>

<style scoped>
.writer { max-width: 820px; margin: 0 auto; }
nav, .caption, footer { display: flex; align-items: center; gap: 12px; color: var(--muted); font-size: 14px; }
nav { margin-bottom: 22px; flex-wrap: wrap }
.switch { margin-left: auto }
nav a { font-weight: 600; }
.editor { padding: clamp(20px, 4vw, 42px); }
h1 { font-size: clamp(23px, 3vw, 30px); }
h2 { font-size: 20px; }
.intro { margin: 8px 0 24px; font-size: 14px; color: var(--muted); }
fieldset { margin: 0; padding: 0; border: 0; min-width: 0; }
.settings { display: grid; grid-template-columns: 1fr 1fr; gap: 20px; }
.field { min-width: 0; }
.settings .field { margin-top: 0; }
.caption { justify-content: space-between; }
.caption label { color: var(--ink); }
.caption span { font-variant-numeric: tabular-nums; }
.excess { color: var(--danger); }
textarea { resize: vertical; min-height: 150px; line-height: 1.75; }
footer { margin-top: 24px; flex-wrap: wrap; }
.primary { margin-left: auto; font-size: 16px; }
.erase { color: var(--muted); padding: 10px 0; background: transparent; }
.erase:hover { text-decoration: underline; }
@media (max-width: 550px) {
  .settings { grid-template-columns: minmax(0, 1fr); gap: 15px; }
  .intro { margin-bottom: 19px; }
}
.clear, .clear:hover { background: var(--danger) }
#title { font-size: 1.1rem; font-weight: 620 }
#body { min-height: 12rem; line-height: 1.8 }
@media(max-width: 520px) { .editor { padding: var(--panel-pad) } }
</style>
