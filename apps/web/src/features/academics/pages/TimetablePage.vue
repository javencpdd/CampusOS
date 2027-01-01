<script setup lang="ts">
import { PageCrumb } from "@campusos/ui-web/shell";
import { computed, onMounted, ref, shallowRef } from "vue";
import { useRequest } from "@campusos/ui";
import type { AcademicsTermsResult } from "@campusos/api-client/web";
import { useClient } from "../../../shared/api";
import { initialTerm, scheduleLabel, describe, type Entry, type Table } from "../model/timetable";
import WeekBoard from "../components/WeekBoard.vue";
import EntryEditor from "../components/EntryEditor.vue";

const props = defineProps<{ generation: number }>();
const emit = defineEmits<{ expired: [generation: number] }>();
const api = useClient();
function expire() { emit("expired", props.generation); }
const catalog = shallowRef<AcademicsTermsResult>();
const current = ref("");
const table = shallowRef<Table>();
const all = ref(false);
const message = ref("");
const modal = shallowRef<{ personal: boolean; entry?: Entry }>();
const { loading, error, run } = useRequest(expire, () => { table.value = undefined; }, describe);
const clash = computed(() => table.value?.days.some(d => d.items.some(i => i.conflict)));
function show(entry: Entry) {
  if (!table.value?.term.closed) modal.value = { entry, personal: !!entry.date };
}
function load(week?: number, reload = false) {
  const value = current.value;
  table.value = undefined;
  if (reload) catalog.value = undefined;
  void run(async signal => {
    const data = catalog.value ?? await api.academicsTerms({ signal });
    const term = data.terms.find(t => t.id === value) ?? initialTerm(data);
    const number = week && term && week <= term.weeks ? String(week) : undefined;
    const result = term ? await api.academicsTimetable({ term: term.id }, { week: number }, { signal }) : undefined;
    return { data, result };
  }, ({ data, result }) => {
    catalog.value = data;
    table.value = result;
    current.value = result?.term.id ?? "";
  });
}
function navigate(week?: number, reload = false) {
  message.value = "";
  load(week, reload);
}
function saved(text: string) {
  modal.value = undefined;
  message.value = text;
  load(table.value?.week);
}
onMounted(() => load());
</script>
<template>
  <div class="timetable">
    <PageCrumb current="个人中心"><RouterLink to="/">校园社区</RouterLink></PageCrumb>
    <header>
      <div><h1>我的课表</h1><p class="muted">仅本人可见 · 使用北京时间</p></div>
      <div v-if="table && !table.term.closed" class="row">
        <button class="secondary" @click="modal={ personal: true }">添加个人安排</button>
        <button class="primary" @click="modal={ personal: false }">添加课程</button>
      </div>
    </header>
    <div class="controls panel">
      <select v-if="catalog?.terms.length" v-model="current" aria-label="选择学期" :disabled="loading" @change="navigate()">
        <option v-for="term in catalog.terms" :key="term.id" :value="term.id">{{ term.name }}{{ term.closed ? "（只读）" : "" }}</option>
      </select>
      <div v-if="table" class="row">
        <button :aria-pressed="!all" @click="all=false">周视图</button>
        <button :aria-pressed="all" @click="all=true">全部安排</button>
      </div>
      <button :disabled="loading" @click="navigate(table?.week,true)">刷新课表</button>
    </div>
    <p v-if="message" role="status" class="message">{{ message }}</p>
    <p v-if="error" role="alert" class="notice">{{ error }}</p>
    <p v-else-if="loading" class="status" role="status">正在读取课表…</p>
    <template v-else-if="table">
      <p v-if="table.term.closed" class="message">学期已关闭，可查看已有安排。</p>
      <template v-if="!all">
        <div class="week-nav">
          <div class="row pager">
            <button class="secondary" :disabled="table.week === 1" @click="navigate(table.week-1)">上周</button>
            <select :value="table.week" aria-label="选择教学周" @change="navigate(Number(($event.target as HTMLSelectElement).value))">
              <option v-for="week in table.term.weeks" :key="week" :value="week">第 {{ week }} 周</option>
            </select>
            <button class="secondary" :disabled="table.week === table.term.weeks" @click="navigate(table.week+1)">下周</button>
          </div>
          <p class="muted">{{ table.days[0].date }} 至 {{ table.days[6].date }}</p>
        </div>
        <p v-if="clash" role="status" class="conflict">校历变更后本周有时间冲突，请核对标记的安排。</p>
        <WeekBoard :table="table" @edit="show" />
        <p v-if="!table.term.closed" class="muted tip">选择课程或个人安排可编辑。查看“全部安排”可管理本周没有课次的课程。</p>
      </template>
      <section v-else class="panel entries">
        <h2>全部安排</h2>
        <p v-if="!table.entries.length" class="muted">本学期尚无安排。</p>
        <article v-for="entry in table.entries" :key="entry.id">
          <div>
            <strong>{{ entry.title }}</strong>
            <p class="muted">{{ scheduleLabel(entry) }} · {{ entry.begins }}–{{ entry.ends }}</p>
            <p>{{ [entry.location, entry.teacher].filter(Boolean).join(" · ") }}</p>
          </div>
          <button v-if="!table.term.closed" class="secondary" @click="show(entry)">编辑</button>
        </article>
      </section>
    </template>
    <p v-else class="status panel">暂无学期，请等待管理员发布校历。</p>
    <EntryEditor v-if="modal && table" :entry="modal.entry" :personal="modal.personal" :table="table" @close="modal=undefined" @expired="expire" @saved="saved" />
  </div>
</template>
<style scoped>
nav, .muted { color: var(--muted); font-size: .93rem }
header, .controls, .week-nav, article, .row { display: flex; align-items: center; gap: 12px; flex-wrap: wrap }
header, .controls, .week-nav, article { justify-content: space-between }
header { margin: 20px 0 24px }
header p { margin-top: 8px }
.row { gap: 8px }
.controls { padding: 14px 18px; margin-bottom: 16px }
.controls button { min-height: 44px; padding: 8px 12px; color: var(--brand); background: transparent; border-radius: var(--control-radius) }
.controls button[aria-pressed=true], .controls button:hover { background: var(--pale); font-weight: 650 }
.controls select { width: min(19rem,100%) }
.week-nav { margin: 20px 0 }
.pager select { width: auto; min-width: 7rem }
.message, .tip, .conflict { margin: 14px 0 }
.message { color: var(--brand) }
.conflict { color: var(--danger) }
.entries { padding: clamp(16px, 3vw, 26px) }
.entries h2 { margin-bottom: 16px; font-size: 1.2rem }
article { padding: 14px 0; border-top: 1px solid var(--line) }
article > div { min-width: 0 }
@media(max-width: 520px) {
  .controls { padding: 12px; gap: 6px }
  .controls button { padding-inline: 8px; font-size: .93rem }
  .controls .row { gap: 3px }
  .pager { gap: 6px; width: 100% }
  .pager select { flex: 1 1 auto; padding-inline: 8px; min-width: 0 }
  .pager button { padding-inline: 14px }
  .week-nav { justify-content: center }
}
</style>
