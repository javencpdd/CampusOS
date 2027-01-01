<script setup lang="ts">
import { DialogPanel } from "@campusos/ui";
defineProps<{ title: string; busy?: boolean }>();
defineEmits<{ close: [] }>();
</script>
<template>
  <DialogPanel class="drawer" :title="title" :busy="!!busy" @close="$emit('close')">
    <slot />
  </DialogPanel>
</template>
<style scoped>
dialog.drawer { margin: 0 0 0 auto; width: min(28rem, 100% - 1rem); max-height: 100dvh; height: 100dvh; padding: var(--panel-pad); padding-bottom: max(1.5rem, env(safe-area-inset-bottom)); border-radius: 0 }
</style>
