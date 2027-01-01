<script setup lang="ts">
import { Icon } from "@campusos/icons";
import type { RouteLocationRaw } from "vue-router";
import type { Board } from "../api";
defineProps<{ boards: Board[]; current: string; selected: (id: string) => RouteLocationRaw }>();
defineEmits<{ choose: [event: Event] }>();
</script>
<template>
  <nav aria-label="版块">
    <div class="panel boards">
      <h2>版块</h2>
      <RouterLink :to="selected('')" :aria-current="!current ? 'page' : 'false'" :class="{ chosen: !current }">
        <Icon name="grid" :size="17" />全部版块
      </RouterLink>
      <RouterLink v-for="board in boards" :key="board.id" :to="selected(board.id)"
        :aria-current="current === board.id ? 'page' : 'false'" :class="{ chosen: current === board.id }">
        <span class="hash" aria-hidden="true">#</span>{{ board.name }}
      </RouterLink>
    </div>
    <select :value="current" aria-label="选择版块" @change="$emit('choose', $event)">
      <option value="">全部版块</option>
      <option v-for="board in boards" :key="board.id" :value="board.id">{{ board.name }}</option>
    </select>
  </nav>
</template>
<style scoped>
.boards { display: var(--board-mode); align-items: center; flex-wrap: wrap; padding: .85rem; gap: .25rem }
select { display: var(--select-mode) }
h2 { font-size: 1rem; padding: .55rem .7rem }
a { display: flex; gap: .6rem; align-items: center; min-height: 44px; padding: .55rem .7rem; text-decoration: none; color: var(--ink); font-size: .93rem; border-radius: var(--control-radius) }
a:hover { background: var(--canvas) }
.chosen { background: var(--pale); color: var(--brand); font-weight: 670 }
.hash { color: var(--muted); width: 17px; text-align: center; flex: none; font-weight: 580 }
@container (max-width: 170px) { .boards { padding: .52rem } a { font-size: .86rem; padding-inline: .42rem; gap: .35rem } }
</style>
