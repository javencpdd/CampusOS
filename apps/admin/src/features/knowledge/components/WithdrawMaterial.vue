<script setup lang="ts">
import { DialogPanel } from "@campusos/ui";
import { commandFor } from "@campusos/http-client";
import { useClient } from "../../../shared/api";
import LoadNotice from "../../../shared/LoadNotice.vue";
import { useMutation, useResource } from "../../../shared/resources";
import { reference, type Collection, type Material } from "../model/materials";

const props = defineProps<{ item: Material; group: Collection }>();
const emit = defineEmits<{ close: []; saved: [message: string] }>();
const command = commandFor();
const api = useClient();
const { run, pending, problem } = useMutation();
const { data: published, error, loading, reload } = useResource(signal =>
  api.knowledgeRevision({ id: props.item.id }, { revision: String(props.item.publishedRevision) }, { signal }));
function withdraw() {
  const input = command({ collection: reference(props.group), expectedRevision: props.item.revision });
  void run(signal => api.knowledgeWithdrawMaterial({ id: props.item.id }, input, { signal }),
    () => emit("saved", "已撤回第 " + props.item.publishedRevision + " 版。修订记录已保留。"));
}
</script>
<template>
  <DialogPanel title="撤回资料" :busy="pending" @close="emit('close')">
    <LoadNotice :loading="loading" :error="error" @retry="reload" />
    <p v-if="published && published.publishedRevision !== item.publishedRevision" role="alert">
      发布状态已变化，请关闭并刷新资料。
    </p>
    <p v-else-if="published">撤回「{{ published.title }}」的第 {{ published.revision }} 版后，读者将无法再打开这份资料。最新的编辑内容和历史记录仍会保留。</p>
    <p v-if="problem" role="alert">{{ problem }}</p>
    <div class="actions">
      <button :disabled="pending" @click="emit('close')">取消</button>
      <button class="danger" :disabled="pending || published?.publishedRevision !== item.publishedRevision" @click="withdraw">确认撤回</button>
    </div>
  </DialogPanel>
</template>
