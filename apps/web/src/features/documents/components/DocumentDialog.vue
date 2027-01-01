<script setup lang="ts">
import { DialogPanel } from "@campusos/ui";
import type { DocumentItem, Intent } from "../model/documents";
import DocumentForm from "./DocumentForm.vue";
import DocumentHistory from "./DocumentHistory.vue";

defineProps<{ mode: "create" | "rename" | "replace" | "history" | "purge" | "trash"; item?: DocumentItem; busy: boolean; error: string }>();
const emit = defineEmits<{ close: []; submit: [value: Intent]; stale: []; expired: [] }>();
const headings = { create: "新建文档", replace: "添加新版本", rename: "重命名", history: "版本记录", trash: "移入回收站", purge: "永久删除文档" };
</script>
<template>
  <DialogPanel :title="headings[mode]" :busy="busy" @close="emit('close')">
    <p v-if="item" class="title">{{ item.title }}</p>
    <p v-if="error" role="alert" class="notice">{{ error }}</p>
    <DocumentForm v-if="mode === 'create' || mode === 'replace' || mode === 'rename'" :mode="mode" :item="item" :busy="busy"
      @cancel="emit('close')" @expired="emit('expired')" @submit="value => emit('submit', value)" />
    <DocumentHistory v-else-if="mode === 'history' && item" :item="item" :busy="busy" @submit="value => emit('submit', value)"
      @stale="emit('stale')" @expired="emit('expired')" />
    <template v-else-if="item && (mode === 'trash' || mode === 'purge')">
      <p v-if="mode === 'purge'">将移除这份文档及所有历史版本，无法撤销。文件库中的原件和文章附件仍会保留。</p>
      <p v-else>文档和所有版本将暂停访问，之后可在文档回收站还原。文章中的附件不受影响。</p>
      <button class="primary confirm" :disabled="busy" @click="emit('submit', { type: mode, item })">{{ mode === "trash" ? "确认移入" : "确认永久删除" }}</button>
    </template>
  </DialogPanel>
</template>
<style scoped>
.title { font-weight: 650; margin-bottom: 12px }
.notice { margin-bottom: 12px }
.confirm { margin-top: 20px; background: var(--danger) }
</style>
