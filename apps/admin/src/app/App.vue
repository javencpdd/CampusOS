<script setup lang="ts">
import { provideDisplay } from "@campusos/ui";
import { onMounted, onUnmounted } from "vue";
import { SignIn } from "../features/identity";
import AdminFrame from "./AdminFrame.vue";
import { useAdminSession } from "./session";

provideDisplay("admin");
const { state, restore, logout, signIn, expire, dispose } = useAdminSession();
onMounted(restore);
onUnmounted(dispose);
</script>
<template>
  <AdminFrame v-if="state.phase === 'active'" :key="state.generation"
    :generation="state.generation" :name="state.session.account.displayName"
    @expired="expire" @logout="logout" />
  <main v-else class="center">
    <SignIn v-if="state.phase === 'guest' || state.phase === 'signing-in'"
      :reason="state.phase === 'guest' ? state.reason : ''"
      :pending="state.phase === 'signing-in'" @submit="signIn" />
    <section v-else-if="state.phase === 'unavailable'" class="card empty" role="alert">
      <h1>{{ state.retry === "logout" ? "退出尚未确认" : "无法确认登录状态" }}</h1>
      <p>请检查网络连接后重试。</p>
      <p v-if="state.requestId">请求编号 {{ state.requestId }}</p>
      <button @click="state.retry === 'logout' ? logout() : restore()">重试</button>
    </section>
    <p v-else role="status">{{ state.phase === "signing-out" ? "正在退出…" : "正在检查登录状态…" }}</p>
  </main>
</template>
