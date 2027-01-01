<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from "vue";
import { useRoute } from "vue-router";
import { DialogPanel } from "@campusos/ui";
import { Icon } from "@campusos/icons";

const props = defineProps<{ name: string; mobile: boolean }>();
const route = useRoute();
const open = ref(false);
const root = ref<HTMLElement>();
const toggle = ref<HTMLButtonElement>();
const links = [
  ["/", "社区首页","home"], ["/knowledge","校园知识","book"], ["/space","我的主页","user"],
  ["/?scope=mine","我发布的帖子","grid"], ["/articles/new","写文章","pen"], ["/timetable","我的课表","calendar"],
  ["/documents","我的文档","file"], ["/files","我的文件","folder"], ["/notifications","站内通知","bell"],
  ["/account/recovery","账号安全","shield"],
  ["/cases","举报与申诉","info"], ["/review","版块审核","check"],
] as const;
function close() { open.value = false; }
function outside(event: Event) {
  if (!props.mobile && event.target instanceof Node && !root.value?.contains(event.target)) close();
}
onMounted(() => {
  document.addEventListener("pointerdown", outside);
  document.addEventListener("focusin", outside);
});
onUnmounted(() => {
  document.removeEventListener("pointerdown", outside);
  document.removeEventListener("focusin", outside);
});
watch([() => route.fullPath, () => props.mobile], close);
</script>
<template>
  <div ref="root" class="menu" @keydown.esc="close(); toggle?.focus()">
    <button ref="toggle" class="toggle" :aria-expanded="open" aria-label="我的菜单" @click="open=!open">
      <span class="avatar" aria-hidden="true">{{ Array.from(name)[0] }}</span>
      <span class="name">{{ name }}</span>
      <Icon :name="mobile ? 'menu' : 'down'" :size="mobile ? 21 : 15" />
    </button>
    <component v-if="open" :is="mobile ? DialogPanel : 'div'" class="menu-body panel" title="个人中心" :busy="false" @close="close">
      <nav aria-label="个人中心" @click="close">
        <strong>{{ name }}</strong>
        <RouterLink v-for="[to,label,icon] in links" :key="to" :to="to"><Icon :name="icon" :size="17" />{{ label }}</RouterLink>
      </nav>
    </component>
  </div>
</template>
<style scoped>
.menu { position: relative; min-width: 0 }
.menu .toggle { display: flex; align-items: center; gap: 7px; border-radius: var(--control-radius); margin: 0; padding: 4px; max-width: 100%; min-height: 44px; background: transparent; color: var(--brand) }
.toggle:hover, nav a:hover { background: var(--pale) }
.menu-body { padding: .65rem; max-height: min(72dvh, 620px); overflow: auto; color: var(--ink) }
div.menu-body { position: absolute; z-index: 8; top: calc(100% + 8px); right: 0; width: min(250px, 90vw); box-shadow: var(--lift) }
nav { display: grid; text-align: left }
nav a, nav strong { display: flex; gap: .75rem; align-items: center; padding: .65rem .85rem; font-size: .94rem; font-weight: 550; text-decoration: none; border-radius: var(--control-radius); min-height: 44px }
nav strong { color: var(--muted); border-bottom: 1px solid var(--line); margin-bottom: 5px; font-size: .84rem }
@media(max-width: 700px) {
  .menu .toggle { justify-content: center; width: 42px }
  .name { display: none }
  dialog.menu-body { max-width: min(88vw,350px); width: 100%; max-height: 100dvh; height: 100dvh; margin: 0 0 0 auto; padding: 1rem 1rem calc(1rem + env(safe-area-inset-bottom)); border-radius: var(--panel-radius) 0 0 var(--panel-radius) }
}
</style>
