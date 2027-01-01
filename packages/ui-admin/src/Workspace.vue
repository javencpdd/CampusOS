<script setup lang="ts">
defineProps<{ variant: string }>();
</script>
<template>
  <div class="workspace" :data-workspace="variant">
    <div class="directory"><slot name="directory" /></div>
    <div class="work"><slot /></div>
  </div>
</template>
<style scoped>
.workspace { display: grid; align-items: start; gap: var(--gutter); grid-template-columns: minmax(0,1fr) }
.directory, .work { min-width: 0 }
.work { container: workspace / inline-size }
[data-workspace=sidebar] { grid-template-columns: 12.5em minmax(0,1fr); gap: clamp(1.5rem, 3vw, 3.25rem) }
[data-workspace=rail] { grid-template-columns: 9em minmax(0,1fr); gap: 1rem }
:is([data-workspace=sidebar],[data-workspace=rail]) .directory { position: sticky; top: 1rem; max-height: calc(100dvh - 2rem); overflow-y: auto; scrollbar-width: thin; padding: 4px; margin: -4px }
</style>
