<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { Icon } from "@campusos/icons";
import { choices } from "@campusos/theme-schema";
import { matchesPage, type Page } from "./pages";
const props = defineProps<{ pages: Page[]; order: string[]; inline?: boolean; searchable?: boolean }>();
const emit = defineEmits<{ select: [] }>();
const sections: Record<string, string> = choices.admin.regions;
const keyword = ref("");
const groups = computed(() => props.order.map(group => ({
  label: sections[group],
  entries: props.pages.filter(p => group === p.group && matchesPage(p, sections[group], keyword.value)),
})).filter(group => group.entries.length));
const count = computed(() => groups.value.reduce((sum, group) => sum + group.entries.length, 0));
const route = useRoute();
const nav = ref<HTMLElement>();
function select() {
  keyword.value = "";
  emit("select");
}
function searchKey(event: KeyboardEvent) {
  if (event.isComposing || event.keyCode === 229) return;
  const first = nav.value?.querySelector<HTMLAnchorElement>("a");
  if (event.key === "ArrowDown" && first) {
    event.preventDefault();
    first.focus();
  } else if (event.key === "Enter" && keyword.value.trim() && count.value === 1) {
    event.preventDefault();
    first?.click();
  } else if (event.key === "Escape" && keyword.value) {
    event.preventDefault();
    keyword.value = "";
  }
}
watch([() => props.inline, () => route.path, () => props.pages], () => { keyword.value = ""; });
function revealCurrent() {
  const strip = nav.value;
  if (!props.inline || !strip) return;
  const current = strip.querySelector<HTMLElement>("[aria-current=page]");
  if (current) strip.scrollLeft = current.offsetLeft - (strip.clientWidth - current.offsetWidth) / 2;
}
watch([() => route.path, () => props.order, () => props.pages], revealCurrent, { flush: "post" });
// Top, stack and drawer share one strip. Its width can change without a
// route or inline-mode change, leaving the selected page outside the viewport.
watch([() => props.inline, nav], ([inline, element], _, cleanup) => {
  if (!inline || !element) return;
  revealCurrent();
  const observer = new ResizeObserver(revealCurrent);
  observer.observe(element);
  cleanup(() => observer.disconnect());
}, { flush: "post" });
</script>
<template>
  <div v-if="searchable || (!inline && pages.length > 1)" class="find" :class="{ sidebar: !searchable }">
    <Icon name="search" :size="16" />
    <input v-model="keyword" type="search" aria-label="搜索管理功能" :placeholder="searchable ? '搜索管理功能' : '搜索功能'"
      :autofocus="searchable" maxlength="64" autocomplete="off" @keydown="searchKey" />
    <span class="sr-only" role="status">{{ keyword.trim() && count ? `找到 ${count} 项管理功能` : "" }}</span>
  </div>
  <nav ref="nav" :aria-label="searchable ? '全部管理功能' : '管理菜单'" :class="{ inline }">
    <div v-for="group in groups" :key="group.label" class="group">
      <h2 v-if="!inline">{{ group.label }}</h2>
      <RouterLink v-for="page in group.entries" :key="page.to" :to="page.to" @click="select">
        <Icon :name="page.icon" :size="18" />{{ page.title }}
      </RouterLink>
    </div>
    <p v-if="!groups.length" role="status" class="muted">未找到匹配的管理功能。</p>
  </nav>
</template>
<style scoped>
.find { position: relative; color: var(--muted) }
.find.sidebar { margin-top: .7rem }
.find svg { position: absolute; pointer-events: none; top: 50%; left: .65rem; transform: translateY(-50%) }
.find input { padding-inline: 2.05rem .35rem; color: var(--ink); font-size: .9rem }
.find input::placeholder { color: var(--muted) }
nav { display: grid; gap: 1.05rem; padding-top: 1.1rem }
.group { display: grid; gap: 2px }
h2 { padding-inline: .75rem; font-size: .8rem; letter-spacing: .06em; color: var(--muted); font-weight: 550; margin-bottom: .3rem }
a { display: flex; align-items: center; gap: .64rem; padding: .48rem .75rem; min-height: 42px; border-radius: var(--control-radius); color: var(--ink); text-decoration: none; font-weight: 530; font-size: .94rem }
a:hover { background: var(--paper); color: var(--brand) }
a[aria-current=page] { background: var(--pale); color: var(--brand); font-weight: 700; box-shadow: inset 3px 0 var(--brand) }
.inline { position: relative; display: flex; padding: .25rem; gap: .25rem; overflow-x: auto; scrollbar-width: thin; overscroll-behavior-inline: contain; scroll-padding: 6px }
.inline .group { display: contents }
.inline a { flex: none; font-size: .91rem; padding-inline: .7rem; gap: .45rem; min-height: 44px }
.inline a[aria-current=page] { box-shadow: inset 0 -3px var(--brand) }
:is([data-density=compact]) .group a { min-height: 38px; padding-block: .32rem }
</style>
