<script setup lang="ts">
import { ref } from "vue";
import { ApiError, commandId } from "@campusos/http-client";
import { DialogPanel } from "@campusos/ui";
import { errorMessage, useClient } from "../../../shared/api";
import { useMutation } from "../../../shared/resources";
import { reasons } from "../model/personal";

const emit = defineEmits<{ close: []; saved: [] }>();
const api = useClient();
const member = ref("");
const reason = ref("");
const password = ref("");
const { pending, problem, run } = useMutation(e => e instanceof ApiError && e.status === 403
  ? "请核实当前后台密码与所有者身份。" : errorMessage(e));
function submit() {
  if (pending.value) return;
  const id = member.value.trim();
  const input = { commandId: commandId(), password: password.value, reason: reason.value };
  password.value = "";
  void run(signal => api.identityEmergencyRevoke({ id }, input, { signal }), () => emit("saved"));
}
</script>
<template>
  <DialogPanel title="紧急撤销成员设备" :busy="pending" @close="emit('close')">
    <form @submit.prevent="submit">
      <p>请先核实成员身份。操作会记入审计，该成员的所有设备和子授权将立即失效。</p>
      <label>成员编号<input v-model.trim="member" required pattern="[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}" autocomplete="off" /></label>
      <small>可由成员在账号安全的“已授权设备”页查看。</small>
      <p v-if="member" class="member">请核对完整编号 <code>{{ member }}</code></p>
      <label>处置原因<select v-model="reason" required>
        <option disabled value="">请选择</option>
        <option v-for="(name, key) in reasons" :key="key" :value="key">{{ name }}</option>
      </select></label>
      <label>当前后台密码<input v-model="password" autocomplete="current-password" required type="password" /></label>
      <p v-if="problem" role="alert">{{ problem }}</p>
      <div class="actions">
        <button type="button" :disabled="pending" @click="emit('close')">取消</button>
        <button class="danger" :disabled="pending">撤销全部设备</button>
      </div>
    </form>
  </DialogPanel>
</template>
<style scoped>
.member { overflow-wrap: anywhere }
</style>
