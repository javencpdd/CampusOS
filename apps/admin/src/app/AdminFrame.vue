<script setup lang="ts">
import { ModeSwitch } from "@campusos/ui";
import { provideConsoleTheme } from "../features/appearance";
import { provide } from "vue";
import { RouterView } from "vue-router";
import { unauthorized } from "../shared/resources";
import ConsolePages from "../layouts/ConsolePages.vue";

const props = defineProps<{ generation: number; name: string }>();
const emit = defineEmits<{ logout: []; expired: [generation: number] }>();
provide(unauthorized, () => emit("expired", props.generation));
provideConsoleTheme();
</script>
<template>
  <a class="skip-content" href="#main">跳到主要内容</a>
  <header class="mast">
    <div class="top">
      <div class="brand"><img src="/favicon.svg" width="36" height="36" alt="" />CampusOS <span>管理台</span></div>
      <span class="operator">{{ name }}</span>
      <ModeSwitch />
      <button class="logout" @click="emit('logout')">退出登录</button>
    </div>
  </header>
  <ConsolePages>
    <RouterView v-slot="{ Component }">
      <component :is="Component" />
    </RouterView>
  </ConsolePages>
</template>
