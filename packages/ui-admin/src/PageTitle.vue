<script setup lang="ts">
import { Icon, type SymbolName } from "@campusos/icons";
defineProps<{ title: string; description?: string; icon?: SymbolName }>();
</script>
<template>
  <div class="page-title">
    <div class="title-body">
      <span v-if="icon" class="emblem"><Icon :name="icon" :size="23" /></span>
      <div><h1>{{ title }}</h1><p v-if="description">{{ description }}</p><slot name="description" /></div>
    </div>
    <div v-if="$slots.default" class="actions"><slot /></div>
  </div>
</template>
<style scoped>
.title-body { display: flex; gap: 1rem; align-items: center; min-width: 0 }
.emblem { display: grid; flex: none; place-items: center; color: var(--brand); width: 46px; height: 46px; background: var(--pale); border-radius: var(--control-radius) }
@media(max-width: 640px) { .emblem { display: none } }
</style>
