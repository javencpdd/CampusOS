<script setup lang="ts">
import { PageCrumb } from "@campusos/ui-web/shell";
import { computed, ref, shallowRef, watch } from "vue";
import { useRoute } from "vue-router";
import type { NotificationsListResult } from "@campusos/api-client/web";
import { formatTime, useRequest } from "@campusos/ui";
import { stateLabel } from "@campusos/review-ui";
import { useClient } from "../../../shared/api";
import Preferences from "../components/Preferences.vue";
import { heading, target } from "../model/notice";

const props = defineProps<{ generation: number }>();
const emit = defineEmits<{ expired: [generation: number] }>();
const api = useClient();
const route = useRoute();
const unread = computed(() => route.query.view === "unread");
const page = shallowRef<NotificationsListResult>();
const rows = computed(() => page.value?.items.map(item => ({ item, link: target(item) })) ?? []);
const cursor = ref("");
const message = ref("");
const expire = () => emit("expired", props.generation);
const { run, error, loading } = useRequest(expire, () => { page.value = undefined; });

function load(position = "", confirmation = "") {
  cursor.value = position;
  message.value = confirmation;
  page.value = undefined;
  const q = { view: unread.value ? "unread" : "all", cursor: position || undefined };
  void run(signal => api.notificationsList(q, { signal }), data => { page.value = data; });
}
function mark(id: string) {
  if (loading.value) return;
  void run(signal => api.notificationsMarkRead({ id }, { signal }), () => load(cursor.value, "已标为已读"));
}
watch(unread, () => { if (route.name === "notifications") load(); }, { immediate: true });
</script>

<template>
  <PageCrumb current="个人中心"><RouterLink to="/">校园社区</RouterLink></PageCrumb>
  <h1>站内通知</h1>
  <div class="inbox">
    <section class="panel" aria-label="通知列表">
      <header>
        <RouterLink to="/notifications" :aria-current="unread ? 'false' : 'page'">全部</RouterLink>
        <RouterLink to="/notifications?view=unread" :aria-current="unread ? 'page' : 'false'">未读</RouterLink>
        <button class="secondary" :disabled="loading" @click="load()">刷新通知</button>
      </header>
      <p v-if="loading && !page" class="muted" role="status">正在加载通知…</p>
      <p v-if="error" role="alert" class="notice">{{ error }}</p>
      <p v-if="message" role="status">{{ message }}</p>
      <template v-if="page">
        <p v-if="!rows.length" class="empty muted">{{ page.nextCursor || cursor ? "本页没有可查看的通知。" : unread ? "没有未读通知。" : "暂无通知。" }}</p>
        <article v-for="{item,link} in rows" :key="item.id">
          <div class="line">
            <h2>{{ heading(item) }}</h2>
            <small :class="{ fresh: !item.read }">{{ item.read ? "已读" : "未读" }}</small>
          </div>
          <RouterLink v-if="link" :to="link">{{ item.title || stateLabel(item.state || "") + " · 查看记录" }}</RouterLink>
          <div class="line">
            <time :datetime="item.occurredAt">{{ formatTime(item.occurredAt) }}</time>
            <button v-if="!item.read" class="read" :disabled="loading" @click="mark(item.id)">标为已读</button>
          </div>
        </article>
        <footer v-if="cursor || page.nextCursor">
          <button class="secondary" v-if="cursor" :disabled="loading" @click="load()">最新通知</button>
          <button class="secondary" v-if="page.nextCursor" :disabled="loading" @click="load(page.nextCursor)">更早通知</button>
        </footer>
      </template>
    </section>
    <Preferences @expired="expire" />
  </div>
</template>

<style scoped>
nav, time, small { color: var(--muted); font-size: .88rem }
nav a { margin-right: 6px }
h1 { margin: 16px 0 26px }
.inbox { display: grid; grid-template-columns: minmax(0, 1fr) minmax(260px, 30%); gap: 22px; align-items: start }
section { padding: clamp(17px, 4vw, 32px) }
header, footer, .line { display: flex; gap: 10px; flex-wrap: wrap; align-items: center }
header a { font-weight: 650; text-decoration: none; padding: 8px 14px; border-radius: var(--control-radius) }
header a[aria-current=page], .fresh { color: var(--brand); background: var(--pale) }
header button { margin-left: auto }
.empty { padding: 3rem 0; text-align: center }
.line, footer { justify-content: space-between }
article { display: grid; gap: .55rem; padding-top: 18px; margin-top: 18px; border-top: 1px solid var(--line) }
article h2 { font-size: 1.06rem }
small { font-weight: 620; padding: 3px 10px; border-radius: var(--control-radius) }
.read { background: transparent; color: var(--brand); font-size: .9rem; font-weight: 600; min-height: 40px }
footer, p { margin-top: 1rem }
@media(max-width: 760px) {
  .inbox { grid-template-columns: minmax(0,1fr) }
  header { gap: 4px }
  header a { padding-inline: 9px }
  header button { padding-inline: 9px }
}
</style>
