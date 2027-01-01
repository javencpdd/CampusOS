<script setup lang="ts">
import { useRoute } from "vue-router";
import { Icon, type SymbolName } from "@campusos/icons";
import { navigation, type NavKey } from "@campusos/theme-schema";
defineProps<{ order: NavKey[]; dock: boolean }>();
const route = useRoute();
const items: Record<NavKey, { path: string; icon: SymbolName }> = {
  community: { path: "/", icon: "home" }, knowledge: { path: "/knowledge", icon: "book" },
  documents: { path: "/documents", icon: "file" }, inbox: { path: "/notifications", icon: "bell" },
};
function selected(name: NavKey) {
  return name === "community" ? /^\/(threads|articles|mutualaid|secondhand)(\/|$)/.test(route.path) || route.path === "/"
    : route.path.startsWith(items[name].path);
}
</script>
<template>
  <nav class="primary-nav" aria-label="常用功能" :class="{ dock }">
    <template v-for="(key,index) in order" :key="key">
      <RouterLink v-if="dock && index === 2" class="compose" aria-label="快速发布" to="/threads/new">
        <Icon name="plus" :size="23" />
      </RouterLink>
      <RouterLink :to="items[key].path" :class="{ current: selected(key) }">
        <Icon :name="items[key].icon" :size="dock ? 20 : 18" />
        <span>{{ navigation[key] }}</span>
      </RouterLink>
    </template>
  </nav>
</template>
<style scoped>
.primary-nav { display: flex; align-items: stretch; gap: clamp(.35rem, 1.3vw, 1.3rem); align-self: stretch; flex: none }
a { display: inline-flex; position: relative; align-items: center; justify-content: center; gap: .42rem; padding-inline: .4rem; color: var(--muted); font-size: .95rem; font-weight: 560; text-decoration: none }
.current, a:hover { color: var(--brand); font-weight: 700 }
.current::after { content: ""; position: absolute; inset: auto 15% 0; height: 3px; background: currentColor; border-radius: 8px 8px 0 0 }
.dock { position: fixed; z-index: 6; inset: auto 0 0; background: var(--paper); border-top: 1px solid var(--line); display: grid; grid-template-columns: repeat(5, minmax(0,1fr)); gap: 0; padding: 6px max(6px,env(safe-area-inset-right)) calc(env(safe-area-inset-bottom) + 6px) max(6px,env(safe-area-inset-left)) }
.dock a { min-height: 48px; padding: 0; gap: 2px; flex-direction: column; font-size: .75rem }
.dock .current::after { display: none }
.dock .compose { align-self: center; justify-self: center; background: var(--brand); color: var(--on-brand); width: 44px; min-height: 42px; border-radius: var(--button-radius) }
@media (min-width: 701px) and (max-width: 990px) {
  .primary-nav { gap: .45rem }
  a svg { display: none }
}
@media (max-width: 700px) { .primary-nav:not(.dock) { display: none } }
</style>
