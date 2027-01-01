<script setup lang="ts">
import { reactive, ref } from "vue";
import { registrationError } from "@campusos/session";
import { DialogPanel } from "@campusos/ui";
import { ApiError } from "@campusos/http-client";
import { errorMessage, useClient } from "../../../shared/api";
import { useMutation } from "../../../shared/resources";

const emit = defineEmits<{ close: []; created: [login: string] }>();
const api = useClient();
const form = reactive({ login: "", displayName: "", password: "" });
const confirmation = ref("");
const { pending, problem, run } = useMutation(err =>
  err instanceof ApiError && err.status >= 400 && err.status < 500
    ? errorMessage(err) : "创建结果未确认，请先核实账号是否已建立。");
async function submit() {
  problem.value = registrationError(form, confirmation.value);
  if (problem.value) return;
  const login = form.login.trim().toLowerCase();
  const payload = { login, displayName: form.displayName.trim(), password: form.password };
  confirmation.value = form.password = "";
  await run(signal => api.identityProvisionAdmin(payload, { signal }), () => emit("created", login));
}
</script>
<template>
  <DialogPanel title="新建后台账号" :busy="pending" @close="emit('close')">
    <form @submit.prevent="submit">
      <p class="muted">账号创建后默认没有权限。下一步可选择审核版块。</p>
      <label>后台账号<input v-model="form.login" required maxlength="120" autocomplete="off" :disabled="pending" /></label>
      <label>昵称<input v-model="form.displayName" required maxlength="80" :disabled="pending" /></label>
      <label>初始密码<input v-model="form.password" type="password" required autocomplete="new-password" :disabled="pending" /></label>
      <small>至少 12 个字符，最多 72 个 UTF-8 字节。</small>
      <label>确认密码<input v-model="confirmation" type="password" required autocomplete="new-password" :disabled="pending" /></label>
      <p v-if="problem" role="alert">{{ problem }}</p>
      <div class="actions">
        <button type="button" :disabled="pending" @click="emit('close')">取消</button>
        <button class="primary" :disabled="pending">{{ pending ? "创建中…" : "创建账号" }}</button>
      </div>
    </form>
  </DialogPanel>
</template>
