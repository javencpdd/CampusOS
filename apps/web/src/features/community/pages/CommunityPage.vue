<script setup lang="ts">
import { computed, ref, onUnmounted, watch } from "vue";
import { useRoute, useRouter } from "vue-router";
import { useClient } from "../../../shared/api";
import { Icon } from "@campusos/icons";
import { LoadingState } from "@campusos/ui";
import { HomeHero, HomeGrid, FeedList } from "@campusos/ui-web/community";
import { useAppearance } from "../../appearance";
import BoardList from "../components/BoardList.vue";
import Shortcuts from "../components/Shortcuts.vue";
import ThreadItem from "../components/ThreadItem.vue";
import { listing, type Query } from "../api";
import { listReader } from "../model/list";
import { useDraft } from "../model/draft";

const props = defineProps<{ generation: number }>();
const emit = defineEmits<{ expired: [generation: number] }>();
const { pack, layout } = useAppearance();
const route = useRoute();
const router = useRouter();
const { data: draft } = useDraft();
const { state, load, clear } = listReader(listing(useClient()), () => emit("expired", props.generation));

function field(name: string) {
  const value = route.query[name];
  return typeof value === "string" ? value : value === undefined ? undefined : "invalid";
}
const query = computed<Query>(() => ({ kind: field("kind"), boardId: field("boardId"), tag: field("tag"), scope: field("scope"), cursor: field("cursor") }));
const tag = ref("");
watch(() => query.value.tag, v => { tag.value = v ?? ""; }, { immediate: true });
function filterByTag(value: string) {
  tag.value = value.trim();
  void router.push({ name: "home", query: { ...first.value.query, tag: tag.value || undefined } });
}
const mine = computed(() => query.value.scope === "mine");
const currentBoard = computed(() => query.value.boardId || "");
const kinds = [["", "全部"], ["post", "帖子"], ["article", "文章"], ["mutualaid", "互助"], ["secondhand", "二手"]];
const entry = computed(() => {
  switch (query.value.kind) {
    case "article": return { route: "new-article", text: "写文章", intro: "分享校园见闻、读书笔记和资料。" };
    case "mutualaid": return { route: "new-aid", text: "发布互助", intro: "提出需求，寻找一起解决问题的同学。" };
    case "secondhand": return { route: "new-listing", text: "发布二手", intro: "发现校内闲置物品，约定交接方式。" };
    default: return { route: "new-thread", text: draft.title || draft.body ? "继续写帖" : "发布帖子", intro: "发现校园新鲜事，和同学交流想法。" };
  }
});
const first = computed(() => ({ name: "home", query: { kind: query.value.kind, scope: query.value.scope, tag: query.value.tag, boardId: query.value.boardId } }));
const canGoBack = computed(() => {
  if (!query.value.cursor) return false;
  const previous = window.history.state?.back;
  if (typeof previous !== "string" || !previous.startsWith("/")) return false;
  const target = router.resolve(previous);
  return target.name === "home" && target.query.kind === query.value.kind && target.query.boardId === query.value.boardId && target.query.scope === query.value.scope && target.query.tag === query.value.tag;
});
const selected = (id: string) => ({ name: "home", query: { kind: query.value.kind, scope: query.value.scope, tag: query.value.tag, boardId: id || undefined } });
function choose(event: Event) {
  void router.push(selected((event.target as HTMLSelectElement).value));
}
watch(query, value => { if (route.name === "home") void load(value); }, { immediate: true });
onUnmounted(clear);
</script>

<template>
  <HomeHero heading="校园社区" :scene="layout.hero" :artwork="pack?.artwork"
    :description="entry.intro" :compact="layout.variant === 'forum'">
    <RouterLink class="primary" :to="{ name: entry.route, query: { boardId: currentBoard || undefined } }">
      <Icon name="pen" :size="18" />{{ entry.text }}
    </RouterLink>
  </HomeHero>

  <LoadingState v-if="state.phase === 'loading'" class="panel" label="正在加载社区…" />
  <section v-else-if="state.phase === 'error'" class="panel status" role="alert">
    <h2>{{ state.invalid ? "无法打开这个列表" : "暂时无法加载社区" }}</h2>
    <p>{{ state.invalid ? "版块可能已停用，或分页链接已失效。" : "请检查网络连接，稍后重试。" }}</p>
    <p v-if="state.requestId">请求编号 {{ state.requestId }}</p>
    <RouterLink v-if="state.invalid" class="primary" to="/">查看全部版块</RouterLink>
    <button v-else class="primary" @click="load(query)">重新加载</button>
  </section>
  <HomeGrid v-else :layout="layout">
    <template #boards>
      <BoardList v-if="state.phase === 'ready'" :boards="state.boards" :current="currentBoard" :selected="selected" @choose="choose" />
    </template>
    <template #shortcuts><Shortcuts /></template>
    <template #feed>
      <section v-if="state.phase === 'ready'" class="panel stream" aria-label="帖子列表">
        <div class="tabs">
          <RouterLink :to="{ name: 'home', query: { kind: query.kind, tag: query.tag, boardId: query.boardId } }" :aria-current="mine ? 'false' : 'page'" :class="{ active: !mine }">最新发布</RouterLink>
          <RouterLink :to="{ name: 'home', query: { kind: query.kind, tag: query.tag, scope: 'mine', boardId: query.boardId } }" :aria-current="mine ? 'page' : 'false'" :class="{ active: mine }">我的帖子</RouterLink>
          <button class="refresh" aria-label="刷新列表" title="刷新列表" @click="load(query)">
            <Icon name="refresh" :size="18" />
          </button>
        </div>
        <nav class="kinds" aria-label="内容类型">
          <RouterLink v-for="[id, label] in kinds" :key="id" :to="{ name: 'home', query: { ...first.query, kind: id || undefined } }"
            :aria-current="id === (query.kind || '') ? 'page' : 'false'">{{ label }}</RouterLink>
        </nav>
        <form v-if="!query.kind || query.kind === 'post' || query.tag" class="tag-filter" @submit.prevent="filterByTag(tag)">
          <input v-model="tag" type="search" aria-label="按标签筛选" placeholder="输入标签名称" maxlength="48" />
          <button class="secondary" type="submit">筛选</button>
          <button v-if="query.tag" class="secondary" type="button" @click="filterByTag('')">清除</button>
        </form>
        <FeedList v-if="state.page.items.length" :variant="layout.list">
          <ThreadItem v-for="(item, index) in state.page.items" :index="index" :key="item.id" :item="item" :variant="layout.list" />
        </FeedList>
        <div v-if="!state.page.items.length" class="status" role="status">
          <h2>{{ !state.boards.length ? "暂无开放版块" : query.cursor ? "已到最后一页" : query.kind || query.tag ? "暂无符合条件的内容" : mine ? "这里还没有你发布的帖子" : "这个版块还没有帖子" }}</h2>
          <p v-if="!state.boards.length">管理员开放版块后就可以发布帖子。</p>
          <p v-else-if="!query.cursor">{{ mine ? "发布后，可在这里找到自己写的内容。" : "欢迎分享第一条校园动态。" }}</p>
        </div>
        <nav v-if="state.page.nextCursor || query.cursor" class="pagination" aria-label="分页">
          <button v-if="canGoBack" class="secondary" @click="router.back()">上一页</button>
          <RouterLink v-else-if="query.cursor" class="secondary" :to="first">回到首页</RouterLink>
          <RouterLink v-if="state.page.nextCursor" class="secondary next"
            :to="{ name: 'home', query: { ...first.query, cursor: state.page.nextCursor } }">下一页</RouterLink>
        </nav>
      </section>
    </template>
  </HomeGrid>
</template>

<style scoped>
.tag-filter { display: flex; align-items: center; gap: .5rem; flex-wrap: wrap; padding: .8rem 0; border-bottom: 1px solid var(--line) }
.tag-filter input { flex: 1 1 8rem; min-height: 44px }
.tag-filter button { padding-inline: .75rem }
.stream { padding: 0 var(--panel-pad); min-width: 0 }
.tabs, .pagination { display: flex; align-items: center; gap: 24px; }
.tabs { border-bottom: 1px solid var(--line); }
.tabs a { color: var(--muted); border-block: 3px solid transparent; font-weight: 600; padding: 15px 0; text-decoration: none; }
.tabs .active { border-bottom-color: var(--brand); color: var(--brand); }
.kinds { display: flex; gap: 7px; flex-wrap: wrap; padding-block: 12px 4px }
.kinds a { border-radius: var(--control-radius); color: var(--muted); font-weight: 550; font-size: .92rem; padding: 8px 15px; text-decoration: none; line-height: 1.8 }
.kinds a[aria-current=page], .kinds a:hover { background: var(--pale); color: var(--brand) }
.refresh { display: grid; place-items: center; margin-left: auto; color: var(--brand); background: transparent; width: 44px; height: 44px; border-radius: 50%; }
.refresh:hover { background: var(--canvas); }
.pagination { padding: 20px 0; }
.next { margin-left: auto; }
.status h2 { font-size: 18px; color: var(--ink); }
@container (max-width: 540px) {
  .stream { padding: 0 .95rem }
  .tabs, .pagination { gap: .9rem }
  .tabs a { font-size: .92rem }
  .kinds { gap: 3px; justify-content: space-between }
  .kinds a { padding: .5rem .4rem; font-size: .86rem }
}
@media(max-width: 600px) {
  .primary { padding: 8px 12px; font-size: .9rem }
}
</style>
