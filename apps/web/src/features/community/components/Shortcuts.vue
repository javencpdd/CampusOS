<script setup lang="ts">
import { Icon } from "@campusos/icons";
const links = [
  { to: "/articles/new", title: "创作文章", icon: "pen" },
  { to: "/timetable", title: "查看课表", icon: "calendar" },
  { to: "/files", title: "文件管理", icon: "folder" },
  { to: "/space?view=style", title: "装扮主页", icon: "palette" },
] as const;
</script>
<template>
  <aside class="panel">
    <h2>快捷入口</h2>
    <nav aria-label="快捷入口">
      <RouterLink v-for="link in links" :key="link.to" :to="link.to">
        <span><Icon :name="link.icon" :size="18" /></span>{{ link.title }}
      </RouterLink>
    </nav>
  </aside>
</template>
<style scoped>
aside { padding: 1.1rem }
h2 { font-size: 1rem; margin: .1rem .25rem 1rem }
nav { display: grid; gap: .5rem }
a { display: flex; align-items: center; gap: .75rem; color: var(--ink); font-weight: 550; font-size: .91rem; text-decoration: none; min-height: 44px; border-radius: var(--control-radius); padding: .25rem }
a:hover { color: var(--brand); background: var(--canvas) }
span { display: grid; flex: none; place-items: center; background: var(--pale); border-radius: var(--control-radius); width: 36px; height: 36px; color: var(--brand) }
a:nth-child(2) span { color: var(--warn); background: var(--warn-wash) }
a:nth-child(3) span { color: var(--ok); background: var(--ok-wash) }
@container (min-width: 330px) {
  nav { grid-template-columns: repeat(4, minmax(0,1fr)) }
  a { flex-direction: column; justify-content: center; text-align: center; font-size: .84rem }
}
@container (min-width: 260px) and (max-width: 329px) { nav { grid-template-columns: 1fr 1fr } a { gap: .4rem; font-size: .82rem } }
@container (max-width: 174px) { aside { padding: .75rem } a { gap: .5rem; font-size: .82rem } }
</style>
