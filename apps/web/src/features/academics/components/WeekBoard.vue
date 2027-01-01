<script setup lang="ts">
import { computed } from "vue";
import { weekdays, type Entry, type Table } from "../model/timetable";

const props = defineProps<{ table: Table }>();
defineEmits<{ edit: [entry: Entry] }>();
const days = computed(() => {
  const byID = new Map(props.table.entries.map(e => [e.id, e]));
  return props.table.days.map(day => ({ ...day, events: day.items.map(i => ({ entry: byID.get(i.entryId)!, conflict: i.conflict })) }));
});
</script>
<template>
  <div class="week">
    <section v-for="(day,index) in days" :key="day.date" :aria-label="weekdays[index] + ' ' + day.date"
      class="day panel" :class="{ today: day.date === table.today }">
      <h3>{{ weekdays[index] }} <time :datetime="day.date">{{ day.date.slice(5) }}</time>
        <span v-if="day.date === table.today">今天</span>
      </h3>
      <p v-if="day.reason" class="exception">{{ day.follows ? "按 " + day.follows.slice(5) + " 上课" : "停课" }} · {{ day.reason }}</p>
      <p v-if="!day.events.length" class="empty">暂无安排</p>
      <component :is="table.term.closed ? 'div' : 'button'" v-for="{ entry, conflict } in day.events" :key="entry.id"
        class="event" :class="{ personal: !!entry.date, conflict }" @click="!table.term.closed && $emit('edit', entry)">
        <span v-if="conflict" class="alert">时间冲突</span>
        <span class="time">{{ entry.begins }}–{{ entry.ends }}</span>
        <strong>{{ entry.title }}</strong>
        <span v-if="entry.location">{{ entry.location }}</span>
        <span v-if="entry.teacher">{{ entry.teacher }}</span>
        <span v-if="entry.date">个人安排</span>
      </component>
    </section>
  </div>
</template>
<style scoped>
.week { display: grid; grid-template-columns: repeat(7,minmax(0,1fr)); gap: 7px }
.day { border-radius: 13px; padding: 12px 7px; min-height: 260px; min-width: 0 }
.today { border-color: var(--brand) }
h3 { display: flex; align-items: center; justify-content: center; flex-wrap: wrap; gap: 6px; padding: 5px 0 13px; font-size: .96rem }
h3 span { font-size: .8rem; color: var(--brand) }
time { font-size: .82rem; font-weight: 500; color: var(--muted) }
.event { display: grid; text-align: left; margin-top: 7px; padding: 9px 7px; border-radius: var(--control-radius); width: 100%; gap: 2px; min-width: 0;
  color: var(--ink); background: var(--pale); border-left: 3px solid var(--brand); font-size: .83rem; overflow-wrap: anywhere }
.event strong { font-size: .96rem }
button.event:hover { outline: 1px solid var(--brand) }
.personal { background: var(--warn-wash); border-color: var(--warn) }
.conflict { border-color: var(--danger) }
.alert { color: var(--danger); font-weight: 650 }
.empty { color: var(--muted); font-size: .82rem; text-align: center; padding: 10px 0 }
.exception { color: var(--warn); font-size: .83rem; padding: 4px }
.time { font-variant-numeric: tabular-nums; letter-spacing: -.03em }
@media(max-width: 940px) {
  .week { grid-template-columns: repeat(2,minmax(0,1fr)); gap: 10px }
  .day { min-height: auto; padding: 12px 14px }
  h3 { justify-content: flex-start; padding: 0 }
  .empty { text-align: left; padding: 5px 0 0 }
  .event { padding: 10px 14px; font-size: .93rem }
  .event strong { font-size: 1rem }
}
@media(max-width: 570px) { .week { grid-template-columns: minmax(0,1fr) } }
</style>
