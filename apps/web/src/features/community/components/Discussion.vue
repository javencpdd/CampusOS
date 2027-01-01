<script setup lang="ts">
import { ref, shallowRef } from "vue";
import { useRouter } from "vue-router";
import type { CommunityDiscussionResult } from "@campusos/api-client/web";
import { commandFor } from "@campusos/http-client";
import { useRequest, formatTime } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { ReportForm } from "../../moderation";
import LikeButton from "./LikeButton.vue";

const props = defineProps<{ id: string; revision: number; replyId?: string }>();
const emit = defineEmits<{ expired: []; changed: [] }>();
const api = useClient();
const router = useRouter();
const list = shallowRef<CommunityDiscussionResult>();
const body = ref("");
const status = ref("");
const cursor = ref("");
const { run, loading, error } = useRequest(() => emit("expired"), code => {
  list.value = undefined;
  if (code === 403 || (code === 404 && !props.replyId)) emit("changed");
});
let replyCommand = commandFor();
const likeCommand = commandFor();

function load(position = "", message = "") {
  list.value = undefined;
  status.value = message;
  cursor.value = position;
  void run(signal => api.communityDiscussion({ id: props.id },
    { replyId: props.replyId, cursor: position || undefined }, { signal }), page => {
    if (page.threadRevision !== props.revision) return emit("changed");
    list.value = page;
  });
}

function like(targetKind: string, targetId: string, targetRevision: number, reaction: CommunityDiscussionResult["like"]) {
  if (loading.value) return;
  status.value = "";
  const input = likeCommand({ targetKind, targetId, targetRevision, active: !reaction.active, expectedRevision: reaction.revision });
  void run(signal => api.communityLike(input, { signal }),
    () => load(cursor.value, input.active ? "已点赞" : "已取消点赞"));
}

function reply() {
  const text = body.value.trim();
  if (!text || loading.value) return;
  status.value = "";
  const input = replyCommand({ threadRevision: props.revision, body: text });
  void run(signal => api.communityReply({ id: props.id }, input, { signal }), () => {
    replyCommand = commandFor();
    body.value = "";
    if (props.replyId) void router.replace({ name: "thread", params: { id: props.id } });
    else load("", "回复已发布");
  });
}

load();
</script>

<template>
  <section class="panel discussion" aria-labelledby="discussion-title">
    <header>
      <h2 id="discussion-title">讨论</h2>
      <button class="secondary" :disabled="loading" @click="load()">刷新讨论</button>
    </header>
    <p v-if="error" class="notice" role="alert">{{ error }}</p>
    <p v-if="status" :class="status === '回复已发布' ? 'message' : 'sr-only'" role="status">{{ status }}</p>
    <RouterLink v-if="replyId" :to="{ name: 'thread', params: { id } }">查看全部回复</RouterLink>
    <p v-if="loading && !list" role="status">正在加载讨论…</p>
    <template v-if="list">
      <div class="byline">
        <span>帖主 · {{ list.authorName }}</span>
        <LikeButton :like="list.like" target="帖子" :busy="loading" @toggle="like('thread', id, revision, list.like)" />
      </div>
      <form @submit.prevent="reply">
        <label for="reply-body">回复帖子</label>
        <textarea id="reply-body" v-model="body" rows="3" :disabled="loading" required
          maxlength="5000" placeholder="写下你的想法，和大家一起讨论"></textarea>
        <div class="actions">
          <small>{{ body.length }} / 5000</small>
          <button class="primary" :disabled="loading || !body.trim()">发布回复</button>
        </div>
      </form>
      <p class="empty muted" v-if="!list.items.length">{{ cursor ? "本页暂无可见回复" : "还没有回复，欢迎参与讨论。" }}</p>
      <h3 v-else>{{ replyId ? "通知中的回复" : "回复 · 最新在前" }}</h3>
      <article v-for="item in list.items" :key="item.id" aria-label="回复">
        <div class="byline">
          <b>{{ item.displayName }}<span v-if="item.mine"> · 我</span></b>
          <time :datetime="item.createdAt">{{ formatTime(item.createdAt) }}</time>
        </div>
        <p class="text">{{ item.body }}</p>
        <LikeButton :like="item.like" target="回复" :busy="loading" @toggle="like('reply', item.id, item.revision, item.like)" />
        <ReportForm v-if="!item.mine" :id="item.id" kind="reply" :revision="item.revision" @expired="emit('expired')" />
      </article>
      <footer v-if="cursor || list.nextCursor">
        <button v-if="cursor" class="secondary" :disabled="loading" @click="load()">最新回复</button>
        <button v-if="list.nextCursor" class="secondary" :disabled="loading" @click="load(list.nextCursor)">更早回复</button>
      </footer>
    </template>
  </section>
</template>

<style scoped>
.discussion { margin-top: 22px; padding: clamp(20px, 4vw, 42px) }
header, .byline, .actions, footer { display: flex; gap: .75rem; align-items: center; justify-content: space-between; flex-wrap: wrap }
header { margin-bottom: 14px }
h2 { font-size: 1.36rem }
h3 { font-size: 1rem; margin-top: 30px }
form { margin-top: 16px; padding: clamp(12px, 3vw, 22px); background: var(--canvas); border-radius: var(--panel-radius) }
label { font-size: .96rem; font-weight: 650 }
textarea { margin: 8px 0 4px; resize: vertical }
article { padding: 21px 0 0; border-top: 1px solid var(--line); margin-top: 18px }
.byline, .actions, time { color: var(--muted); font-size: .93rem }
b { color: var(--ink) }
.text { margin: .8rem 0 1rem; white-space: pre-wrap }
.message { color: var(--brand); margin-bottom: .5rem }
footer, .empty { margin-top: 24px }
</style>
