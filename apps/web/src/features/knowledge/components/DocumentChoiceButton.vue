<script setup lang="ts">
import { computed, ref, shallowRef, useId } from "vue";
import { DialogPanel, useRequest } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { canSearchText, currentMode, explain, makeSelection, type Choice, type Document, type Mode } from "../model/documents";

const props = defineProps<{ item: Document; disabled: boolean }>();
const emit = defineEmits<{ expired: []; saved: [message: string]; stale: [] }>();
const api = useClient();
const radio = useId();
const visible = ref(false);
const selected = ref<Mode>("off");
const choice = shallowRef<Choice>();
const read = useRequest(() => emit("expired"));
const write = useRequest(() => emit("expired"), status => { if (status === 404) emit("stale"); }, explain);
const original = computed(() => choice.value ? currentMode(choice.value, props.item.revision) : "off");
const previous = computed(() => choice.value && choice.value.mode !== "off" && original.value === "off");
const intent = makeSelection();
function close() {
  if (write.loading.value) return;
  read.cancel();
  write.cancel();
  visible.value = false;
  choice.value = undefined;
}
function show() {
  visible.value = true;
  choice.value = undefined;
  write.cancel();
  void read.run(signal => api.knowledgeDocumentChoice({ id: props.item.id }, { signal }), value => {
    choice.value = value;
    selected.value = original.value;
  });
}
function save() {
  if (!choice.value || write.loading.value || (selected.value === original.value && !previous.value)) return;
  const body = intent(choice.value, props.item.revision, selected.value);
  void write.run(signal => api.knowledgeChooseDocument({ id: props.item.id }, body, { signal }), () => {
    visible.value = false;
    emit("saved", body.mode === "off" ? "已撤回这份文档的检索授权。" : "已保存。可在校园知识中选择“我的文档”检索。");
  });
}
</script>
<template>
  <button class="secondary" :disabled="disabled" @click="show">检索设置</button>
  <DialogPanel v-if="visible" title="个人检索设置" :busy="write.loading.value" @close="close">
    <h3>{{ item.title }}</h3>
    <p class="muted">{{ item.current.name }} · 文件版本 {{ item.current.number }}</p>
    <p v-if="read.loading.value" role="status">正在核对选择…</p>
    <form v-else-if="choice" @submit.prevent="save">
      <p>仅你能在校园知识中检索。设置只对当前文档生效，修改标题或版本后需重新选择。</p>
      <p v-if="previous" class="notice">原选择已失效，可以撤回或重新选择。</p>
      <fieldset :disabled="write.loading.value">
        <legend>本地检索范围</legend>
        <label><input v-model="selected" :name="radio" type="radio" value="off" />关闭检索</label>
        <label><input v-model="selected" :name="radio" type="radio" value="title" />仅标题</label>
        <label><input v-model="selected" :name="radio" type="radio" value="text" :disabled="!canSearchText(item.current)" />标题和正文</label>
      </fieldset>
      <p class="muted">正文支持不超过 256 KiB 的 UTF-8 纯文本。最多同时选择 32 份文档。</p>
      <button type="submit" class="primary" :disabled="write.loading.value || (!previous && selected === original)">
        {{ write.loading.value ? "正在保存…" : selected === "off" && choice.mode !== "off" ? "撤回授权" : "保存设置" }}
      </button>
    </form>
    <p v-if="read.error.value || write.error.value" role="alert" class="notice">
      {{ read.error.value || write.error.value }}
      <button class="secondary" @click="show">刷新设置</button>
    </p>
  </DialogPanel>
</template>
<style scoped>
p { margin: .6rem 0 1rem }
.muted { color: var(--muted); font-size: .94rem }
fieldset { border: none; padding: 0; margin: 1rem 0 0; min-inline-size: 0 }
legend { font-weight: 650; margin-bottom: .35rem }
label { display: flex; align-items: center; gap: .75rem; min-height: 44px; cursor: pointer }
input { accent-color: var(--brand); width: 1.15rem; height: 1.15rem; min-height: auto; margin: 0; padding: 0 }
label:has(:disabled) { color: var(--muted); cursor: default }
</style>
