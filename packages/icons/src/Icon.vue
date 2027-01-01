<script setup lang="ts">
import { symbols, type SymbolName } from "./symbols";
withDefaults(defineProps<{ name: SymbolName; size?: number }>(), { size: 20 });
</script>
<template>
  <svg viewBox="0 0 24 24" :width="size" :height="size" fill="none" stroke="currentColor"
    stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false"
    style="flex: none; stroke-width: var(--symbol-weight)">
    <path :d="symbols[name]" />
  </svg>
</template>
