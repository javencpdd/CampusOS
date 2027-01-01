<script setup lang="ts">
import { ref } from "vue";
import { DialogPanel } from "@campusos/ui";
import { commandFor } from "@campusos/http-client";
import { useMutation } from "./resources";

const props = defineProps<{
  title: string;
  guidance: string;
  warning: string;
  record: { id: string; revision: number };
  submit: (path: { id: string },
    body: { expectedRevision: number; commandId: string; resolution: string },
    options: { signal: AbortSignal }) => Promise<unknown>;
}>();
const emit = defineEmits<{ saved: []; close: [] }>();
const { run, pending, problem } = useMutation();
const decision = ref("");
const key = commandFor();

function save() {
  if (!decision.value) return;
  const { id, revision } = props.record;
  const body = key({ expectedRevision: revision, resolution: decision.value });
  void run(signal => props.submit({ id }, body, { signal }), () => emit("saved"));
}
</script>

<template>
  <DialogPanel :title="title" :busy="pending" @close="emit('close')">
    <form @submit.prevent="save">
      <p>{{ guidance }}如无法确认，请保留待核对状态。</p>
      <code>{{ record.id }}</code>
      <slot />
      <label>对方的独立记录
        <select v-model="decision" required :disabled="pending">
          <option value="" disabled>请选择已确认的结果</option>
          <option value="processed">对方已处理</option>
          <option value="absent">对方未处理</option>
        </select>
      </label>
      <p class="warning">登记后无法修改。{{ warning }}</p>
      <p v-if="problem" role="alert">{{ problem }}</p>
      <button class="primary" :disabled="pending || !decision">确认登记</button>
    </form>
  </DialogPanel>
</template>
<style scoped>
code { user-select: all; font-size: .84rem; overflow-wrap: anywhere }
</style>
