<script setup lang="ts">
import { ref } from "vue";
import { ApiError, commandId } from "@campusos/http-client";
import { DialogPanel, useRequest } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import type { Thread } from "../api";
import TagFields from "./TagFields.vue";

const props = defineProps<{ post: Thread }>();
const emit = defineEmits<{ saved: []; expired: []; close: [] }>();
const api = useClient();
const title = ref(props.post.title);
const body = ref(props.post.body);
const tags = ref([...(props.post.tags ?? [])]);
const { loading, error, run } = useRequest(() => emit("expired"), undefined, e => {
  const status = e instanceof ApiError ? e.status : 0;
  if (status === 409) return "帖子已更新。请先复制改动，关闭编辑后刷新帖子再合并。";
  if (status === 404 || status === 403) return "帖子已无法编辑。请保留改动后刷新。";
  if (status === 413 || status === 400) return "请检查标题、正文和标签长度。";
  return "尚未确认保存结果。原样重试可核对本次操作。";
});
let last = "";
let command = "";
function submit() {
  if (loading.value) return;
  const patch = { expectedRevision: props.post.revision, title: title.value.trim(), body: body.value.trim(),
    tags: tags.value.map(x => x.trim()).filter(Boolean) };
  const intent = JSON.stringify(patch);
  if (last !== intent) {
    command = commandId();
    last = intent;
  }
  void run(signal => api.communityEditPost({ id: props.post.id }, { ...patch, commandId: command }, { signal }),
    () => emit("saved"));
}
</script>
<template>
  <DialogPanel title="编辑帖子" :busy="loading" @close="emit('close')">
    <form @submit.prevent="submit">
      <p class="muted">{{ post.board.name }} · 版本 {{ post.revision }} · {{ post.visibility === "owner" ? "仅自己可见" : "社区成员可见" }}</p>
      <label class="field">标题<input v-model="title" required /></label>
      <label class="field">正文<textarea v-model="body" required rows="7" /></label>
      <TagFields v-model="tags" />
      <p v-if="error" class="notice" role="alert">{{ error }}</p>
      <div class="buttons">
        <button type="button" class="secondary" :disabled="loading" @click="emit('close')">取消</button>
        <button class="primary" :disabled="loading || !title.trim() || !body.trim()">保存修改</button>
      </div>
    </form>
  </DialogPanel>
</template>
<style scoped>
.buttons { display: flex; justify-content: end; gap: .7rem; flex-wrap: wrap; margin-top: 1rem }
textarea { resize: vertical }
</style>
