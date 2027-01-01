<script setup lang="ts">
import { Icon } from "@campusos/icons";
import type { Preference } from "@campusos/design-tokens";
import { useDisplay } from "./display";
const { mode, preferred, choose } = useDisplay();
function select(event: Event) { choose((event.target as HTMLSelectElement).value as Preference); }
</script>
<template>
  <label class="display-mode" :title="'显示模式 · 当前为' + (mode === 'light' ? '浅色' : '深色')">
    <Icon :name="mode === 'light' ? 'sun' : 'moon'" :size="19" />
    <select aria-label="显示模式" :value="preferred" @change="select">
      <option value="default">主题默认</option>
      <option value="system">跟随系统</option>
      <option value="light">浅色</option>
      <option value="dark">深色</option>
    </select>
  </label>
</template>
<style scoped>
.display-mode { position: relative; flex: none; display: grid; place-items: center; width: 42px; height: 44px; border-radius: var(--control-radius); cursor: pointer }
.display-mode:hover { background: color-mix(in srgb, currentColor 10%, transparent) }
.display-mode:focus-within { outline: 2px solid currentColor; outline-offset: 1px }
.display-mode select { position: absolute; inset: 0; padding: 0; margin: 0; min-height: 0; height: 100%; width: 100%; opacity: 0; cursor: pointer; color: var(--ink); background: var(--paper) }
</style>
