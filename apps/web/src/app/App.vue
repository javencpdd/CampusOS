<script setup lang="ts">
import { provideDisplay } from "@campusos/ui";
import { onMounted, onUnmounted, watch } from "vue";
import { provideThemePreference } from "../features/space";
import { provideAppearance } from "../features/appearance";
import { provideActivities } from "../features/activities";
import { provideArticles } from "../features/publishing";
import { provideDraft } from "../features/community";
import { RouterView, useRoute } from "vue-router";
import { SignIn } from "../features/identity";
import SiteHeader from "../layouts/SiteHeader.vue";
import { useSession } from "./session";

const display = provideDisplay("web");
const route = useRoute();
const { preference } = provideAppearance(display);
const applyPreference = provideThemePreference(preference);
const selectActivities = provideActivities();
const selectPost = provideDraft();
const selectArticles = provideArticles();
function selectDraft(account: string) {
  selectActivities(account);
  selectPost(account);
  selectArticles(account);
}
const { state, account, signIn, logout, restore, expire, dispose } = useSession(() => selectDraft(""));
watch(state, value => {
  applyPreference(value.phase === "active");
  if (value.phase === "active") selectDraft(value.session.account.id);
  if (value.phase === "signing-out" || value.phase === "guest") selectDraft("");
}, { flush: "sync" });
onMounted(restore);
onUnmounted(dispose);
</script>

<template>
  <a class="skip-content" href="#main">跳到主要内容</a>
  <SiteHeader :name="account?.displayName" :guest="state.phase === 'guest'" @logout="logout" />
  <main id="main" tabindex="-1" :class="{ center: !account && route.name !== 'knowledge' }">
    <RouterView v-if="state.phase === 'active' || (state.phase === 'guest' && route.name === 'knowledge')" v-slot="{ Component }">
      <component :is="Component" :key="state.phase === 'active' ? state.generation : 'guest'"
        :generation="state.phase === 'active' ? state.generation : 0"
        v-bind="route.name === 'knowledge' || route.name === 'account-devices' ? { member: account?.id } : {}" @expired="expire" />
    </RouterView>
    <SignIn v-else-if="state.phase === 'guest' || state.phase === 'signing-in'"
      :pending="state.phase === 'signing-in'"
      :reason="state.phase === 'guest' ? state.reason : ''"
      @sign-in="signIn" />
    <section v-else-if="state.phase === 'unavailable'" class="panel status" role="alert">
      <h1>{{ state.retry === "logout" ? "退出尚未确认" : "暂时无法检查登录状态" }}</h1>
      <p v-if="state.retry === 'logout'">请重试退出。确认成功后再将这台设备交给他人。</p>
      <p v-else>请确认网络连接后重试。</p>
      <p v-if="state.requestId" class="muted">请求编号 {{ state.requestId }}</p>
      <button class="primary" @click="state.retry === 'logout' ? logout() : restore()">重试</button>
    </section>
    <div v-else class="status" role="status">
      {{ state.phase === "signing-out" ? "正在退出…" : "正在检查登录状态…" }}
    </div>
  </main>
</template>
