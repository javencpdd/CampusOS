<script setup lang="ts">
withDefaults(defineProps<{ label?: string }>(), { label: "正在读取…" });
</script>
<template>
  <div class="loading-state" role="status"><span aria-hidden="true" />{{ label }}</div>
</template>
<style scoped>
.loading-state { display: flex; justify-content: center; align-items: center; gap: .65rem; color: var(--muted); padding: 2rem 1rem }
span { border: 2px solid var(--line); border-top-color: var(--brand); border-radius: 50%; width: 1.1rem; height: 1.1rem; animation: turn .85s linear infinite }
@keyframes turn { to { transform: rotate(360deg) } }
</style>
