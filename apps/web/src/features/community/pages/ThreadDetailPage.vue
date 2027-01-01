<script setup lang="ts">
import { PageCrumb } from "@campusos/ui-web/shell";
import PostEditor from "../components/PostEditor.vue";
import ThreadTags from "../components/ThreadTags.vue";
import { computed, ref, onUnmounted, watch } from "vue";
import { useRoute } from "vue-router";
import Discussion from "../components/Discussion.vue";
import { AidStatus } from "../../mutualaid";
import { ListingStatus } from "../../secondhand";
import { ArticleReader } from "../../publishing";
import { ReportForm } from "../../moderation";
import { readThread } from "../api";
import { threadReader } from "../model/thread";
import { useClient } from "../../../shared/api";

const route = useRoute();
const editing = ref(false);
const replyId = computed(() => typeof route.query.replyId === "string" ? route.query.replyId : undefined);
const props = defineProps<{ id: string; generation: number }>();
const emit = defineEmits<{ expired: [generation: number] }>();
const { state, load, clear } = threadReader(readThread(useClient()), () => emit("expired", props.generation));
const date = new Intl.DateTimeFormat("zh-CN", { dateStyle: "long", timeStyle: "short" });
watch(() => props.id, id => { editing.value = false; void load(id); }, { immediate: true, flush: "sync" });
onUnmounted(clear);
</script>

<template>
  <div class="reading">
    <PageCrumb current="帖子详情"><RouterLink to="/">校园社区</RouterLink></PageCrumb>
    <section v-if="state.phase === 'loading'" class="panel status" role="status">正在读取帖子…</section>
    <section v-else-if="state.phase === 'error'" class="panel status" role="alert">
      <h1>暂时无法加载帖子</h1>
      <p>请检查网络连接，稍后再试。</p>
      <p v-if="state.requestId">请求编号 {{ state.requestId }}</p>
      <button class="primary" @click="load(id)">重新加载</button>
    </section>
    <section v-else-if="state.phase === 'unavailable'" class="panel status" role="status">
      <h1>无法查看这篇帖子</h1>
      <p>版本可能已更新、帖子已撤回，或当前账号没有查看权限。</p>
      <button class="primary" @click="load(id)">重新读取</button>
      <RouterLink class="secondary" to="/">返回校园社区</RouterLink>
    </section>
    <article v-else class="panel">
      <div class="details">
        <span class="badge">{{ state.thread.board.name }}</span>
        <span>{{ state.thread.visibility === "owner" ? "仅自己可见" : "社区成员可见" }}</span>
      </div>
      <h1>{{ state.thread.title }}</h1>
      <div class="details">
        <span v-if="state.thread.mine">我发布的</span>
        <time :datetime="state.thread.createdAt">{{ date.format(new Date(state.thread.createdAt)) }}</time>
      </div>
      <component v-if="state.thread.kind === 'mutualaid' || state.thread.kind === 'secondhand'"
        :is="state.thread.kind === 'mutualaid' ? AidStatus : ListingStatus"
        :id="id" :revision="state.thread.revision" :archived="state.thread.archived"
        @expired="emit('expired', generation)" @stale="state = { phase: 'unavailable' }" @refresh="load(id)" />
      <ArticleReader v-if="state.thread.kind==='article'" :id="id" :revision="state.thread.revision"
        @expired="emit('expired', generation)" @stale="state = { phase: 'unavailable' }" />
      <div v-else class="body">{{ state.thread.body }}</div>
      <ThreadTags :tags="state.thread.tags" :private-post="state.thread.visibility==='owner'" />
      <PostEditor v-if="editing" :post="state.thread" @close="editing=false"
        @expired="emit('expired', generation)" @saved="editing=false; load(id)" />
      <footer class="details">
        <button v-if="state.thread.mine && state.thread.kind==='post' && !state.thread.archived"
          class="secondary" @click="editing=true">编辑帖子</button>
        <span>版本 {{ state.thread.revision }}</span>
        <RouterLink v-if="state.thread.mine && state.thread.kind==='article'" class="secondary"
          :to="{ name: 'edit-article', params: { id } }">修订文章</RouterLink>
        <button class="secondary" @click="load(id)">刷新帖子</button>
      </footer>
      <ReportForm v-if="!state.thread.mine && state.thread.visibility === 'members'" :key="state.thread.id"
        :id="state.thread.id" kind="thread" :revision="state.thread.revision" @expired="emit('expired', generation)" />
    </article>
    <Discussion v-if="state.phase === 'ready' && state.thread.visibility === 'members'"
      :key="id + (replyId || '')" :id="id" :revision="state.thread.revision" :reply-id="replyId"
      @expired="emit('expired', generation)" @changed="load(id)" />
  </div>
</template>

<style scoped>
.reading { margin: 0 auto; max-width: calc(var(--reading) + var(--panel-pad) * 2); }
nav, .details { display: flex; align-items: center; flex-wrap: wrap; gap: 13px; color: var(--muted); font-size: 14px; }
nav { margin-bottom: 22px; }
nav a { font-weight: 600; }
article { padding: clamp(18px, 1.5 * var(--panel-pad), 54px); }
.badge { color: var(--brand); background: var(--pale); padding: 3px 12px; border-radius: var(--chip-radius); font-weight: 650; }
h1 { margin: 20px 0 12px; }
.body { white-space: pre-wrap; font-size: 1.08rem; line-height: 1.95; padding: 30px 0; margin-top: 28px; border-top: 1px solid var(--line); min-height: 166px; }
footer { justify-content: space-between; padding-top: 20px; border-top: 1px solid var(--line); }
[data-reading="focus"] .body { font-family: var(--title-font) }
@media(max-width: 540px) { article { padding: 1.1rem } footer { gap: .6rem } }
</style>
