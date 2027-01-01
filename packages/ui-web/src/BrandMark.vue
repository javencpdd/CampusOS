<script setup lang="ts">
import { computed } from "vue";
import { pngSource } from "@campusos/theme-schema";
const props = defineProps<{ logo?: string }>();
const src = computed(() => pngSource(props.logo, 32 * 1024));
</script>
<template>
  <img v-if="src" :src="src" width="36" height="36" alt="" />
  <svg v-else viewBox="0 0 48 48" width="36" height="36" aria-hidden="true">
    <rect width="48" height="48" rx="14" fill="var(--tone)" />
    <path fill="var(--art-sun)" d="M5 17 24 8l19 9-19 9z"/>
    <path fill="white" d="M11 22v12l13 6V28zm26 0v12l-11 5V28z"/>
  </svg>
</template>
<style scoped>
svg, img { flex: none; object-fit: contain }
</style>
