<script setup lang="ts">
import { computed, reactive, ref } from "vue";
import { dateAfter, DialogPanel } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { commandForForm, useMutation } from "../../../shared/resources";
import { form, problem as describe, validation, type Term } from "../model/term";

const props = defineProps<{ term?: Term }>();
const emit = defineEmits<{ close: []; saved: [name: string] }>();
const draft = reactive(form(props.term));
const end = computed(() => dateAfter(draft.startsOn, draft.weeks * 7 - 1));
const invalid = ref("");
const api = useClient();
const key = commandForForm();
const { pending, problem, run } = useMutation(describe);
function save() {
  if ((invalid.value = validation(draft))) return;
  const body = { ...draft, name: draft.name.trim(), adjustments: draft.adjustments.map(a => ({
    date: a.date, reason: a.reason.trim(), follows: a.follows || undefined,
  })) };
  const input = { ...body, commandId: key(body) };
  void run(signal => props.term
    ? api.academicsUpdateTerm({ term: props.term.id }, input, { signal })
    : api.academicsCreateTerm(input, { signal }), () => emit("saved", body.name));
}
</script>
<template>
  <DialogPanel :title="term ? '编辑校历' : '新建学期'" :busy="pending" @close="emit('close')">
    <form @submit.prevent="save" @input="invalid = ''">
      <label>学期名称<input v-model="draft.name" required :disabled="pending" placeholder="例如 2027 春季" /></label>
      <div class="dates">
        <label>第一周周一<input v-model="draft.startsOn" type="date" required :disabled="pending" /></label>
        <label>教学周数<input v-model.number="draft.weeks" type="number" min="1" max="52" required :disabled="pending" /></label>
      </div>
      <small v-if="end">学期截至 {{ end }}，课程跟随教学周，个人安排保留原日期。</small>
      <label class="check"><input v-model="draft.closed" type="checkbox" :disabled="pending" />关闭学期，仅允许查看课表</label>
      <div class="row">
        <strong>停课与调课</strong>
        <button type="button" :disabled="pending || draft.adjustments.length >= draft.weeks * 7" @click="draft.adjustments.push({ date: '', reason: '' })">添加调整</button>
      </div>
      <small>停课时留空参照日期。调课时使用参照日期的常规课程，不会连带执行参照日的其他调整。</small>
      <fieldset v-for="(a, i) in draft.adjustments" :key="i" :disabled="pending">
        <legend>调整 {{ i + 1 }}</legend>
        <div class="dates">
          <label>调整日期<input v-model="a.date" type="date" :min="draft.startsOn" :max="end" required /></label>
          <label>参照日期（可选）<input v-model="a.follows" type="date" :min="draft.startsOn" :max="end" /></label>
        </div>
        <label>调整原因<input v-model="a.reason" required placeholder="例如 运动会停课" /></label>
        <button type="button" @click="draft.adjustments.splice(i,1)">移除调整 {{ i + 1 }}</button>
      </fieldset>
      <p v-if="invalid || problem" class="notice" role="alert">{{ invalid || problem }}</p>
      <div class="actions">
        <button type="button" :disabled="pending" @click="emit('close')">取消</button>
        <button class="primary" :disabled="pending">{{ pending ? "保存中…" : "保存校历" }}</button>
      </div>
    </form>
  </DialogPanel>
</template>
<style scoped>
.dates { display: grid; grid-template-columns: repeat(2,minmax(0,1fr)); gap: 12px }
.row { display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: 8px }
.row + small { margin-top: -8px }
fieldset { min-width: 0; display: grid; gap: 10px; padding: .9rem; margin: 0; border: 1px solid var(--border); border-radius: var(--control-radius) }
legend { color: var(--muted); font-size: .9rem }
label { min-width: 0 }
@media(max-width: 520px) { .dates { grid-template-columns: minmax(0,1fr) } }
</style>
