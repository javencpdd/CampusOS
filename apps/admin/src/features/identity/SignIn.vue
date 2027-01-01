<script setup lang="ts">
import { ref } from "vue";
import type { IdentityAdminSignInInput } from "@campusos/api-client/admin";

const props = defineProps<{ pending: boolean; reason: string }>();
const emit = defineEmits<{ submit: [credentials: IdentityAdminSignInInput] }>();
const login = ref("");
const password = ref("");

function submit() {
  if (!props.pending && login.value.trim() && password.value) {
    emit("submit", { login: login.value.trim(), password: password.value });
    password.value = "";
  }
}
</script>

<template>
  <form class="card signin" @submit.prevent="submit" :aria-busy="pending">
    <div class="brand"><img src="/favicon.svg" width="40" height="40" alt="" />CampusOS</div>
    <h1>管理台登录</h1>
    <p class="muted">请使用独立的后台账号登录。</p>
    <label>账号<input v-model="login" autocomplete="username" required maxlength="120" :disabled="pending" /></label>
    <label>密码<input v-model="password" type="password" autocomplete="current-password" required :disabled="pending" /></label>
    <p v-if="reason" role="alert">{{ reason }}</p>
    <button class="primary" :disabled="pending">{{ pending ? "正在登录…" : "登录" }}</button>
  </form>
</template>
