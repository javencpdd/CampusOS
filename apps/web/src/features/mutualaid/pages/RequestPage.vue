<script setup lang="ts">
import { ActivityForm, useForm, type CommonFields } from "../../activities";
import { useClient } from "../../../shared/api";
import { categories, token } from "../model/request";

defineProps<{ generation: number }>();
defineEmits<{ expired: [generation: number] }>();
const { draft, forget } = useForm(token, { category: "request" });
const api = useClient();
function publish(values: CommonFields, signal: AbortSignal) {
  draft.attempted = true;
  return api.mutualaidOpen(draft.command({ ...values, category: draft.fields.category }), { signal });
}
</script>

<template>
  <ActivityForm title="校园互助" kind="mutualaid" subtitle="向同学发出请求或分享资源，每件事项可由一位成员受理。"
    hint="如借阅一本校园植物图册" :prefix="categories[draft.fields.category]" :fields="draft.fields" :attempted="draft.attempted"
    :publish="publish" @forget="forget" @expired="$emit('expired', generation)">
    <div class="field">
      <label for="aid-kind">互助类型</label>
      <select id="aid-kind" v-model="draft.fields.category" required>
        <option v-for="(name, id) in categories" :key="id" :value="id">{{ name }}</option>
      </select>
    </div>
  </ActivityForm>
</template>
