<script setup lang="ts">
import { computed, ref, shallowRef, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { ApiError } from "@campusos/http-client";
import type { CommunityListBoardsResult } from "@campusos/api-client/web";
import { useRequest } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { useArticles } from "../model/drafts";
import { blank, content, measure, problem, retained, type Manuscript } from "../model/manuscript";
import Editor from "../components/Editor.vue";
import Attachments from "../components/Attachments.vue";

type Choices = CommunityListBoardsResult["items"];
const props = withDefaults(defineProps<{ id?: string; generation: number }>(), { id: "" });
const emit = defineEmits<{ expired: [generation: number] }>();
const api = useClient();
const route = useRoute();
const router = useRouter();
const drafts = useArticles();
const boards = shallowRef<Choices>([]);
const draft = shallowRef<ReturnType<typeof drafts.open>>();
const data = computed(() => draft.value?.data);
const count = computed(() => measure(data.value?.blocks || []));
const issue = computed(() => data.value && problem(data.value, count.value));
const clear = ref(false);
const expire = () => emit("expired", props.generation);
const { loading, error, run } = useRequest(expire, () => {
  if (props.id) drafts.forget(props.id);
});
const { loading: saving, error: failure, run: send, cancel } = useRequest(expire, undefined, err => {
  if (err instanceof ApiError) {
    if (err.status === 409) return "文章正在审核中，或文章或附件版本已更改。请核对后重试。";
    if (err.status === 404 || err.status === 403) return "文章、版块或附件已不可用，请检查授权和文件库。";
    if (err.status === 400 || err.status === 413) return "请检查正文格式、链接和附件，勿重复添加同一文件。";
  }
  return "提交结果未确认，保留了本次草稿。可按原内容重试。";
});

function load() {
  const id = props.id;
  cancel();
  clear.value = false;
  draft.value = undefined;
  void run(async (signal): Promise<{ options: Choices; initial: Manuscript }> => {
    if (!id) {
      const options = (await api.communityListBoards({ signal })).items;
      return { options, initial: blank() };
    }
    const thread = await api.communityGetThread({ id }, { signal });
    if (thread.id !== id || !thread.mine || thread.kind !== "article") throw new ApiError(404, "unavailable");
    const article = await api.publishingReadArticle({ id }, { revision: String(thread.revision) }, { signal });
    if (article.id !== id || article.revision !== thread.revision) throw new ApiError(409, "stale");
    return { options: [thread.board], initial: {
      title: thread.title, boardId: thread.board.id, visibility: thread.visibility, revision: article.revision,
      blocks: article.blocks, files: article.files.map(retained),
    } };
  }, ({ options, initial }) => {
    boards.value = options;
    draft.value = drafts.open(id, initial);
    const input = draft.value.data;
    if (!options.some(b => b.id === input.boardId)) {
      input.boardId = input.boardId ? "" : options.find(b => b.id === route.query.boardId)?.id || (options.length === 1 ? options[0].id : "");
    }
  });
}

function submit() {
  const local = draft.value;
  const id = props.id;
  if (!local || saving.value || issue.value) return;
  const input = local.data;
  const body = content(input);
  local.attempted = true;
  void send(signal => id
    ? api.publishingRevise({ id }, local.command({ ...body, expectedRevision: input.revision }), { signal })
    : api.publishingPublish(local.command({ ...body, boardId: input.boardId, visibility: input.visibility }), { signal }),
  result => {
    drafts.forget(id);
    void router.replace({ name: "thread", params: { id: result.id } });
  });
}
function reset() { drafts.forget(props.id); load(); }
watch(() => props.id, load, { immediate: true });
</script>

<template>
  <div class="writer">
    <nav aria-label="当前位置">
      <RouterLink to="/">校园社区</RouterLink> /
      <RouterLink v-if="id" :to="{ name: 'thread', params: { id } }">返回原文</RouterLink>
      <RouterLink v-else :to="{ name: 'new-thread', query: { boardId: data?.boardId || undefined } }">写普通帖</RouterLink>
    </nav>
    <div class="panel surface">
      <h1>{{ id ? "修订文章" : "写文章" }}</h1>
      <p class="tip">草稿暂存在此标签页，刷新或退出登录后清除。粘贴只保留文字。</p>
      <p v-if="loading" role="status">正在准备编辑器…</p>
      <div v-else-if="error" role="alert">
        <p>{{ error }}</p>
        <button class="secondary" @click="load">重新加载</button>
      </div>
      <p v-else-if="!boards.length">暂无开放版块。</p>
      <div v-else-if="data && draft">
        <fieldset :disabled="saving">
          <div v-if="!id" class="settings">
            <div class="field">
              <label for="article-board">版块</label>
              <select id="article-board" v-model="data.boardId" required>
                <option disabled value="">请选择</option>
                <option v-for="item in boards" :key="item.id" :value="item.id">{{ item.name }}</option>
              </select>
            </div>
            <div class="field">
              <label for="article-visibility">可见范围</label>
              <select id="article-visibility" v-model="data.visibility">
                <option value="members">社区成员可见</option>
                <option value="owner">仅自己可见</option>
              </select>
            </div>
          </div>
          <p v-else class="version">版本 {{ data.revision }} · {{ boards[0].name }} · {{ data.visibility === "owner" ? "仅自己可见" : "社区成员可见" }}</p>
          <div class="field">
            <label for="article-title">文章标题</label>
            <input id="article-title" v-model="data.title" required placeholder="为文章起个标题" @keydown.enter.prevent />
          </div>
          <div class="field">
            <div class="caption"><strong>正文</strong><span>含链接地址 {{ count.length }} / 20000</span></div>
            <Editor v-model:blocks="data.blocks" :disabled="saving" />
          </div>
          <Attachments v-model="data.files" @expired="expire" />
          <p v-if="failure" class="notice" role="alert">{{ failure }}</p>
          <p v-else-if="!saving && draft.attempted" class="notice" role="status">上次提交尚未确认，请先核对发布记录。</p>
          <p v-if="issue" class="muted hint">{{ issue }}</p>
          <footer>
            <template v-if="clear">
              <span>丢弃未保存内容？</span>
              <button class="secondary" type="button" @click="reset">确认丢弃</button>
              <button class="secondary" type="button" @click="clear=false">取消</button>
            </template>
            <button v-else class="discard" type="button" @click="clear=true">{{ id ? "放弃更改" : "清空草稿" }}</button>
            <button class="primary" type="button" @click="submit" :disabled="!!issue || saving || clear">
              {{ saving ? "提交中…" : id ? "保存修订" : "发布文章" }}
            </button>
          </footer>
        </fieldset>
      </div>
    </div>
  </div>
</template>

<style scoped>
.writer { max-width: 900px; margin-inline: auto }
nav, .tip, .hint, .caption { font-size: .9rem; color: var(--muted) }
nav { word-spacing: .35em; margin-bottom: 18px }
.surface { padding: clamp(16px, 4vw, 42px) }
h1 { font-size: clamp(24px, 3vw, 30px) }
.tip { margin: 8px 0 20px }
fieldset { min-width: 0; padding: 0; margin: 0; border: 0 }
.settings { display: grid; grid-template-columns: repeat(auto-fit, minmax(min(220px, 100%), 1fr)); gap: 14px }
.settings .field { margin-top: 0 }
input { font-size: 1.2rem; font-weight: 600 }
.caption, footer { display: flex; flex-wrap: wrap; gap: 10px; align-items: center }
.caption { justify-content: space-between }
.caption strong { color: var(--ink) }
.version { color: var(--brand); font-weight: 600 }
footer { margin-top: 20px; border-top: 1px solid var(--line); padding-top: 20px }
.discard { background: transparent; color: var(--muted); padding: 9px 0 }
.primary { margin-left: auto }
</style>
