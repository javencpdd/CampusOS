<script setup lang="ts">
import { DialogPanel } from "@campusos/ui";
defineProps<{ saved: boolean }>();
defineEmits<{ stay: []; leave: [] }>();
</script>
<template>
  <DialogPanel title="离开编辑器" :busy="false" @close="$emit('stay')">
    <p class="warning">尚有未保存的改动。{{ saved ? "已保存的草稿仍可恢复。" : "可以先保存草稿或导出文件。" }}</p>
    <div class="actions">
      <button autofocus @click="$emit('stay')">留在编辑器</button>
      <button class="danger" @click="$emit('leave')">放弃未保存的改动</button>
    </div>
  </DialogPanel>
</template>
<style scoped>
.actions { margin-top: 1rem }
</style>
