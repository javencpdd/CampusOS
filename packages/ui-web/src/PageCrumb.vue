<script setup lang="ts">
import { Icon } from "@campusos/icons";
defineProps<{ current: string }>();
</script>
<template>
  <nav aria-label="面包屑" class="trail"><slot /><Icon name="right" :size="14" /><span aria-current="page">{{ current }}</span></nav>
</template>
<style scoped>
.trail { display: flex; flex-wrap: wrap; align-items: center; gap: .5rem; font-size: .9rem; margin-bottom: 1.1rem; color: var(--muted) }
.trail :deep(a) { text-decoration: none; padding-block: .4rem; font-weight: 600 }
.trail :deep(a:hover) { text-decoration: underline }
</style>
