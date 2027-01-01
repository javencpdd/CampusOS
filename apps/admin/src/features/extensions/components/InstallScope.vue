<script setup lang="ts">
import type { Board } from "../model/directory";
defineProps<{ boards: Board[]; busy: boolean }>();
const selected = defineModel<string[]>({ required: true });
</script>
<template>
  <fieldset :disabled="busy">
    <legend>可用版块 · 已选 {{ selected.length }}/32</legend>
    <p v-if="!boards.some(board => board.enabled)" class="warning">请先开放一个版块。</p>
    <label v-for="b in boards.filter(board => board.enabled)" :key="b.id" class="check">
      <input v-model="selected" type="checkbox" :value="b.id" :disabled="selected.length >= 32 && !selected.includes(b.id)" />
      {{ b.name }}
    </label>
    <small>仅本次勾选的版块获批，新增版块不会自动加入。更改范围前需先停用。</small>
  </fieldset>
</template>
<style scoped>
fieldset { min-width: 0; margin: 0; padding: .8rem; border-radius: var(--control-radius); border: 1px solid var(--border) }
label { overflow-wrap: anywhere }
input { flex: none }
small { margin-top: .4rem }
</style>
