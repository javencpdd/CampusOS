<script setup lang="ts">
import { inject, ref } from "vue";
import { DialogPanel, useRequest } from "@campusos/ui";
import { accepted, isTarget, type Pack } from "@campusos/theme-schema";
import { useClient } from "../../../shared/api";
import { unauthorized } from "../../../shared/resources";
import { explain } from "../model/directory";
import { checkSource, readSource } from "../model/transfer";

const emit = defineEmits<{ close: []; inspected: [pack: Pack] }>();
const api = useClient();
const source = ref("");
const issue = ref("");
const reading = ref(false);
const { run, loading, error } = useRequest(inject(unauthorized, () => {}), undefined, explain);
async function choose(event: Event) {
  const input = event.target as HTMLInputElement;
  const file = input.files?.[0];
  if (!file) return;
  reading.value = true;
  issue.value = error.value = source.value = "";
  try { source.value = await readSource(file); }
  catch (err) { issue.value = (err as Error).message; }
  finally { reading.value = false; input.value = ""; }
}
function inspect() {
  issue.value = checkSource(source.value);
  if (issue.value) return;
  // Keep the original string until the server checked duplicate keys.
  void run(signal => api.appearanceInspect({ source: source.value }, { signal }), pack => {
    if (isTarget(pack.target) && accepted(pack, pack.target)) emit("inspected", pack);
    else issue.value = "风格包与当前客户端不兼容。";
  });
}
</script>
<template>
  <DialogPanel title="导入风格包" :busy="loading" @close="emit('close')">
    <form @submit.prevent="inspect">
      <p class="muted">选择一个不超过 256 KiB 的 v3 JSON 文件，或粘贴内容。校验通过后可预览和发布。</p>
      <label>选择风格包文件<input type="file" accept=".json,application/json" :disabled="loading || reading" @change="choose" /></label>
      <label>风格包内容<textarea v-model="source" rows="7" spellcheck="false" :disabled="loading || reading" @input="issue=error=''" /></label>
      <p v-if="issue || error" role="alert">{{ issue || error }}</p>
      <div class="actions">
        <button type="button" :disabled="loading" @click="emit('close')">取消</button>
        <button class="primary" :disabled="loading || reading || !source.trim()">{{ loading ? "校验中…" : "校验并预览" }}</button>
      </div>
    </form>
  </DialogPanel>
</template>
<style scoped>
textarea { resize: vertical; font-family: ui-monospace, monospace; font-size: .86rem }
input[type=file] { padding: .55rem; font-size: .85rem }
</style>
