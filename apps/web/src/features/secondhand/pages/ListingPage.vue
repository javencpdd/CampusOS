<script setup lang="ts">
import { computed } from "vue";
import { ActivityForm, useForm, type CommonFields } from "../../activities";
import { useClient } from "../../../shared/api";
import { amount, toFen, conditions, methods, token } from "../model/listing";

defineProps<{ generation: number }>();
defineEmits<{ expired: [generation: number] }>();
const { draft, forget } = useForm(token, { condition: "good", method: "in_person", price: "" });
const api = useClient();
const fen = computed(() => toFen(draft.fields.price));
const summary = computed(() => [amount(fen.value ?? 0), conditions[draft.fields.condition], methods[draft.fields.method]].join(" · "));
function publish(values: CommonFields, signal: AbortSignal) {
  if (fen.value === undefined) throw new Error("Invalid amount");
  draft.attempted = true;
  const { condition, method } = draft.fields;
  return api.secondhandPublish(draft.command({ ...values, priceFen: fen.value, condition, method }), { signal });
}
</script>

<template>
  <ActivityForm title="二手物品" kind="secondhand" hint="如九成新的建筑学教材" :prefix="summary"
    subtitle="填写标价、成色和交接方式。平台只展示信息，不提供付款或资金托管。"
    :reason="fen === undefined ? '请输入 0 至 1000000 元，最多保留两位小数。' : ''"
    :fields="draft.fields" :attempted="draft.attempted" :publish="publish" @forget="forget" @expired="$emit('expired', generation)">
    <div class="field">
      <label for="price">标价（元）</label>
      <input id="price" v-model="draft.fields.price" inputmode="decimal" required placeholder="0.00"
        :aria-invalid="!!draft.fields.price && fen === undefined" />
    </div>
    <div class="field">
      <label for="condition">物品成色</label>
      <select id="condition" v-model="draft.fields.condition" required>
        <option v-for="(name, id) in conditions" :key="id" :value="id">{{ name }}</option>
      </select>
    </div>
    <div class="field">
      <label for="method">交接方式</label>
      <select id="method" v-model="draft.fields.method" required>
        <option v-for="(name, id) in methods" :key="id" :value="id">{{ name }}</option>
      </select>
    </div>
  </ActivityForm>
</template>
