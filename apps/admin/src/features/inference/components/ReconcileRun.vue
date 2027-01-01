<script setup lang="ts">
import { ref } from "vue";
import { DialogPanel } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { commandForForm, useMutation } from "../../../shared/resources";
import { message, type Run } from "../model/policy";
const props = defineProps<{ item: Run }>();
const emit = defineEmits<{ close: []; saved: [] }>();
const api = useClient();
const { run, pending, problem } = useMutation(message);
const reason = ref("");
const evidence = ref("");
const decision = ref("");
const id = commandForForm();
function save() {
  if (!reason.value || !decision.value || !evidence.value.trim()) return;
  const input = { expectedRevision: props.item.revision, resolution: decision.value, reason: reason.value, evidenceId: evidence.value.trim() };
  void run(signal => api.inferenceReconcile({ id: props.item.id }, { ...input, commandId: id(input) }, { signal }),
    () => emit("saved"));
}
</script>
<template>
  <DialogPanel title="核对计费结果" :busy="pending" @close="emit('close')">
    <form @submit.prevent="save">
      <p>{{ item.providerId }} · {{ item.modelId }} · {{ item.day }} UTC</p>
      <code>{{ item.id }}</code>
      <label>核对依据<select v-model="reason" required>
        <option value="" disabled>选择独立记录</option>
        <option value="provider-statement">服务商账单</option>
        <option value="gateway-receipt">网关回执</option>
      </select></label>
      <label>外部凭据编号<input v-model="evidence" required minlength="3" maxlength="80" autocomplete="off"
        pattern="[A-Za-z0-9][A-Za-z0-9._\x2f\x2d]{2,79}" /></label>
      <small>仅填数字、英文字母和 . _ / - 组成的编号。请勿填写令牌、链接或正文。</small>
      <label>核对结论<select v-model="decision" required>
        <option value="" disabled>未查明请保留待核对</option>
        <option value="billed">确认计费，保留用量</option>
        <option value="unbilled">确认未计费，修正原日用量</option>
      </select></label>
      <p class="warning">只能核对一次，登记后不会重新发送。未计费只修正 {{ item.day }} UTC 的用量。</p>
      <p v-if="problem" role="alert">{{ problem }}</p>
      <button class="primary" :disabled="pending || !decision || !reason || !evidence.trim()">确认登记</button>
    </form>
  </DialogPanel>
</template>
<style scoped>
code { overflow-wrap: anywhere; user-select: all }
</style>
