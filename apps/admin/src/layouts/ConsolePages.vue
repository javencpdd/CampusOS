<script setup lang="ts">
import { computed, ref } from "vue";
import { useRoute } from "vue-router";
import { Icon } from "@campusos/icons";
import { Drawer, Workspace } from "@campusos/ui-admin";
import { useConsoleTheme } from "../features/appearance";
import { useClient } from "../shared/api";
import { useResource } from "../shared/resources";
import LoadNotice from "../shared/LoadNotice.vue";
import ConsoleMenu from "./ConsoleMenu.vue";
import { availablePages } from "./pages";

const route = useRoute();
const api = useClient();
const { layout } = useConsoleTheme();
const { data: scope, reload, loading, error } = useResource(signal => api.identityAdminScope({ signal }));
const pages = computed(() => availablePages(!!scope.value?.owner, !!scope.value?.boards.length));
const inline = computed(() => !["sidebar", "rail"].includes(layout.value.variant));
const open = ref(false);
</script>
<template>
  <Workspace v-if="scope" class="console-shell" :variant="layout.variant">
    <template #directory>
      <aside :class="{ strip: inline }">
        <div class="access">
          <strong><Icon name="shield" :size="17" /><span class="sr-only">管理范围</span>{{ scope.owner ? "实例所有者" : "后台审核员" }}</strong>
          <button class="refresh" aria-label="刷新权限" title="刷新权限" @click="reload">
            <Icon name="refresh" :size="17" />
          </button>
          <button v-if="pages.length && inline" class="all" aria-haspopup="dialog" @click="open=true"><Icon name="menu" :size="18" />功能菜单</button>
        </div>
        <ConsoleMenu v-if="pages.length" :pages="pages" :order="layout.regions" :inline="inline" />
      </aside>
    </template>
    <main id="main" tabindex="-1">
      <slot v-if="scope.owner || (route.name === 'review' && scope.boards.length)" />
      <section v-else class="card empty">
        <h1>我的审核范围</h1>
        <p v-if="scope.boards.length">已获 {{ scope.boards.length }} 个版块的审核权限。</p>
        <p v-else>尚未分配版块，请联系实例所有者。</p>
      </section>
    </main>
    <Drawer v-if="open" title="功能菜单" @close="open=false">
      <ConsoleMenu :pages="pages" :order="layout.regions" searchable @select="open=false" />
    </Drawer>
  </Workspace>
  <main v-else id="main" class="center" tabindex="-1"><LoadNotice :loading="loading" :error="error" @retry="reload" /></main>
</template>
<style scoped>
.access, button, strong { display: flex; gap: .45rem; align-items: center }
.access { border-bottom: 1px solid var(--line); padding: 0 0 .6rem .72rem; justify-content: space-between }
strong { font-size: .88rem; font-weight: 650 }
button { font-size: .88rem; min-height: 42px; padding: .42rem .6rem }
.refresh { border-color: transparent; color: var(--muted); background: transparent; width: 40px; justify-content: center }
.refresh:hover { color: var(--ink); background: var(--pale) }
.all { margin-left: auto }
.strip .access { padding: 0 0 .3rem; border-bottom: none; justify-content: flex-start; flex-wrap: wrap; gap: .25rem }
.strip { border-bottom: 1px solid var(--border) }
[data-workspace=rail] .access { padding-left: .2rem; gap: 0 }
[data-workspace=rail] strong { gap: .25rem; font-size: .82rem }
[data-workspace=rail] button { width: 34px; padding-inline: .3rem }
</style>
