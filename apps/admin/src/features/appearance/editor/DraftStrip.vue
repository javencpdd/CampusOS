<script setup lang="ts">
import { ref } from "vue";
import { DialogPanel } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { commandForForm, useMutation } from "../../../shared/resources";
import { explain, targetLabel, type Draft, type Source } from "../model/directory";
import { download } from "../model/transfer";
const props = defineProps<{ draft: Draft }>();
const emit = defineEmits<{ edit: [source: Source]; discarded: [] }>();
const api = useClient();
const key = commandForForm();
const { pending, problem, run } = useMutation(explain);
const confirm = ref(false);
function clear() {
  const value = { expectedRevision: props.draft.revision };
  void run(signal => api.appearanceDiscard({ ...value, commandId: key(value) }, { signal }), () => emit("discarded"));
}
</script>
<template>
  <div v-for="entry in draft.entries" :key="draft.revision" class="draft">
    <div><strong>我的草稿 · {{ entry.pack.name }}</strong><small>{{ targetLabel(entry.pack) }} · {{ entry.pack.version }} · 草稿版本 {{ draft.revision }}</small></div>
    <div class="actions">
      <button @click="confirm=true">丢弃草稿</button>
      <button @click="download(entry.pack)">导出草稿</button>
      <button class="primary" @click="emit('edit',{ ...entry, draftRevision:draft.revision })">恢复草稿</button>
    </div>
    <DialogPanel v-if="confirm" title="丢弃草稿" :busy="pending" @close="confirm=false">
      <p class="warning">删除「{{ entry.pack.name }}」的编辑草稿后无法恢复，已发布的版本不受影响。</p>
      <p v-if="problem" role="alert">{{ problem }}</p>
      <div class="actions">
        <button :disabled="pending" autofocus @click="confirm=false">保留</button>
        <button class="danger" :disabled="pending" @click="clear">确认丢弃</button>
      </div>
    </DialogPanel>
  </div>
</template>
<style scoped>
.draft { display: flex; justify-content: space-between; flex-wrap: wrap; gap: 1rem; padding: var(--row-pad) var(--panel-pad); background: var(--pale); border-radius: var(--panel-radius); color: var(--ink); align-items: center }
.actions { justify-content: flex-start }
dialog .actions { margin-top: 1rem }
</style>
