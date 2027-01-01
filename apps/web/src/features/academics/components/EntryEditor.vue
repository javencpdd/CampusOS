<script setup lang="ts">
import { computed, reactive, ref } from "vue";
import { DialogPanel, dateAfter, useRequest } from "@campusos/ui";
import { commandFor } from "@campusos/http-client";
import { useClient } from "../../../shared/api";
import { describe, payload, versions, weekdays, type Entry, type Table } from "../model/timetable";

const props = defineProps<{ table: Table; personal: boolean; entry?: Entry }>();
const emit = defineEmits<{ saved: [message: string]; expired: []; close: [] }>();
const api = useClient();
const { loading, run, error } = useRequest(() => emit("expired"), () => {}, describe);
const command = commandFor();
const confirm = ref(false);
const term = props.table.term;
const type = props.personal ? "个人安排" : "课程";
const draft = reactive<Entry>({ id: "", title: "", begins: "08:00", ends: "09:30", weekday: 1, firstWeek: 1, lastWeek: term.weeks,
  step: 1, date: props.table.days.find(d => d.date === props.table.today)?.date ?? props.table.days[0].date, ...props.entry });
const invalid = computed(() => {
  if (draft.ends <= draft.begins) return "结束时间须晚于开始时间。";
  if (!props.personal && draft.firstWeek! > draft.lastWeek!) return "结束周不能早于开始周。";
  if (Array.from(draft.title.trim()).length > 80) return "名称最多 80 个字符。";
  return "";
});
function save() {
  if (loading.value || confirm.value || invalid.value || !draft.title.trim()) return;
  const body = command(payload(props.table, draft, props.personal));
  const termID = term.id;
  void run(signal => props.entry
    ? api.academicsUpdateEntry({ term: termID, entry: props.entry.id }, body, { signal })
    : api.academicsAddEntry({ term: termID }, body, { signal }), () => emit("saved", type + "已保存"));
}
function remove() {
  if (!props.entry || loading.value) return;
  const path = { term: term.id, entry: props.entry.id };
  const body = command(versions(props.table));
  void run(signal => api.academicsRemoveEntry(path, body, { signal }), () => emit("saved", "已移除" + type));
}
</script>
<template>
  <DialogPanel :title="(entry ? '编辑' : '添加') + type" :busy="loading" @close="emit('close')">
    <form @submit.prevent="save">
      <fieldset :disabled="loading || confirm">
        <label>{{ type }}名称<input v-model="draft.title" autofocus required :placeholder="personal ? '例如 社团面试' : '例如 微积分'" /></label>
        <div class="columns">
          <label>开始时间<input v-model="draft.begins" required type="time" /></label>
          <label>结束时间<input v-model="draft.ends" required type="time" /></label>
        </div>
        <label v-if="personal">安排日期
          <input v-model="draft.date" type="date" :min="term.startsOn" :max="dateAfter(term.startsOn, term.weeks * 7 - 1)" required />
        </label>
        <template v-else>
          <div class="columns">
            <label>星期<select v-model="draft.weekday">
              <option v-for="(day,i) in weekdays" :key="day" :value="i+1">{{ day }}</option>
            </select></label>
            <label>重复方式<select v-model="draft.step"><option :value="1">每周</option><option :value="2">从开始周起隔周</option></select></label>
          </div>
          <div class="columns">
            <label>开始周<input v-model.number="draft.firstWeek" type="number" min="1" :max="term.weeks" required /></label>
            <label>结束周<input v-model.number="draft.lastWeek" type="number" min="1" :max="term.weeks" required /></label>
          </div>
          <label>授课教师<input v-model="draft.teacher" maxlength="48" placeholder="选填" /></label>
        </template>
        <label>地点<input v-model="draft.location" maxlength="80" placeholder="选填" /></label>
        <p class="muted">{{ personal ? "个人安排固定在所选日期，不随调课移动。" : "每次编辑都会更新这门课在本学期的全部上课日期。" }}</p>
      </fieldset>
      <p v-if="invalid || error" class="notice" role="alert">{{ invalid || error }}</p>
      <div v-if="confirm" class="actions">
        <p>确定移除“{{ entry?.title }}”{{ personal ? "？" : "在本学期的所有课次？" }}</p>
        <button type="button" class="primary warn" :disabled="loading" @click="remove">确认移除</button>
        <button type="button" class="secondary" :disabled="loading" @click="confirm=false">取消</button>
      </div>
      <div v-else class="actions">
        <button class="primary" :disabled="loading || !!invalid || !draft.title.trim()">保存{{ type }}</button>
        <button type="button" class="secondary" :disabled="loading" @click="emit('close')">取消</button>
        <button v-if="entry" type="button" class="secondary" :disabled="loading" @click="confirm=true">移除{{ type }}</button>
      </div>
    </form>
  </DialogPanel>
</template>
<style scoped>
fieldset { padding: 0; margin: 0; border: 0; min-width: 0; display: grid; gap: 12px }
label { display: grid; gap: 5px; min-width: 0; font-size: .93rem; font-weight: 600 }
input, select { font-weight: 400; font-size: 1rem; max-width: 100% }
.columns { display: grid; grid-template-columns: repeat(2,minmax(0,1fr)); gap: 14px }
.actions { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 18px }
.actions p { width: 100% }
.muted { font-size: .9rem }
.warn { background: var(--danger) }
@media(max-width: 470px) { .columns { grid-template-columns: minmax(0,1fr); gap: 10px } }
</style>
