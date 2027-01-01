<script setup lang="ts">
import { useRoute } from "vue-router";
import { ModeSwitch } from "@campusos/ui";
import { BrandMark } from "@campusos/ui-web/shell";
import { Icon } from "@campusos/icons";
import { useAppearance } from "../features/appearance";
import AppMenu from "./AppMenu.vue";
import PrimaryNav from "./PrimaryNav.vue";
defineProps<{ name?: string; guest: boolean }>();
defineEmits<{ logout: [] }>();
const route = useRoute();
const { brand, pack, layout } = useAppearance();
</script>
<template>
  <header class="site-header" :class="{ 'with-dock': name && layout.variant === 'dock' }">
    <div class="header-content">
      <RouterLink class="brand" to="/" :aria-label="brand + ' 首页'">
        <BrandMark :logo="pack?.logo" />
        <span>{{ brand }}</span>
      </RouterLink>
      <PrimaryNav v-if="name && layout.variant !== 'drawer'" :order="layout.navigation" :dock="layout.variant === 'dock'" />
      <div class="account">
        <ModeSwitch />
        <template v-if="name">
          <AppMenu :name="name" :mobile="layout.device === 'mobile'" />
          <button class="secondary exit" type="button" aria-label="退出登录" title="退出登录" @click="$emit('logout')">
            <Icon name="logout" :size="18" /><span>退出登录</span>
          </button>
        </template>
        <template v-else-if="guest">
          <RouterLink v-if="route.name === 'knowledge'" class="secondary" to="/">登录</RouterLink>
          <RouterLink v-else class="secondary" to="/knowledge">公开资料</RouterLink>
        </template>
      </div>
    </div>
  </header>
</template>
<style scoped>
.header-content { gap: clamp(.75rem, 2.8vw, 2rem) }
.brand { margin-right: auto }
.account { margin-left: auto; max-width: 37%; min-width: 0; flex: 0 1 auto }
.exit { flex: none; padding: 6px 11px; font-size: .83rem; color: var(--muted); font-weight: 500 }
.exit svg { display: none }
@media(max-width: 990px) {
  .exit { padding-inline: 10px; width: 42px; min-height: 42px; border-color: transparent }
  .exit svg { display: block }
  .exit span { display: none }
}
@media(max-width: 850px) {
  .account :deep(.name) { display: none }
}
@media(max-width: 700px) {
  .header-content { gap: 8px }
  .brand :deep(svg), .brand :deep(img) { width: 31px; height: 31px }
  .account { flex-shrink: 0; max-width: none }
}
</style>
