<script setup lang="ts">
import { ref } from "vue";
import { DialogPanel, formatTime } from "@campusos/ui";
import LoadNotice from "../../../shared/LoadNotice.vue";
import { useResource } from "../../../shared/resources";
import { useClient } from "../../../shared/api";
import type { Material } from "../model/materials";

const props = defineProps<{ item: Material }>();
const emit = defineEmits<{ close: []; edit: [revision: number] }>();
const api = useClient();
const before = ref<string>();
const { data, error, loading, reload } = useResource(signal =>
  api.knowledgeHistory({ id: props.item.id }, { before: before.value }, { signal }));
function page(value?: string) {
  before.value = value;
  void reload();
}
</script>
<template>
  <DialogPanel class="panel" title="修订记录" :busy="false" @close="emit('close')">
    <p class="muted">可核对任一历史版本。保存或发布时会创建新版本。</p>
    <LoadNotice :loading="loading" :error="error" @retry="reload" />
    <article v-for="row in data?.items" :key="row.revision">
      <div>
        <strong>第 {{ row.revision }} 版 · {{ row.action === "withdraw" ? "撤回" : row.action === "draft" ? "草稿" : "发布" }}</strong>
        <span v-if="row.publishedRevision === row.revision"> · 当前发布版</span>
        <p>{{ row.title }}</p>
        <small>{{ formatTime(row.time) }}</small>
      </div>
      <button @click="emit('edit', row.revision)">查看与使用</button>
    </article>
    <div class="actions">
      <button v-if="before" @click="page()">回到最新</button>
      <button v-if="data?.nextBefore" @click="page(data.nextBefore)">更早的版本</button>
    </div>
  </DialogPanel>
</template>
<style scoped>
.panel { width: min(36rem, 100% - 1.5rem) }
article { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: .5rem; border-top: 1px solid var(--border); padding: .85rem 0; overflow-wrap: anywhere }
p { margin-block: .25rem }
</style>
