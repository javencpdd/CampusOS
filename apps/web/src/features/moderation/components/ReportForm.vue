<script setup lang="ts">
import { ref } from "vue";
import { commandFor, useRequest } from "@campusos/review-ui";
import { useClient } from "../../../shared/api";

const props = defineProps<{ id: string; revision: number; kind: "thread" | "reply" }>();
const emit = defineEmits<{ expired: [] }>();
const api = useClient();
const text = ref("");
const sent = ref(false);
const shown = ref(false);
const command = commandFor();
const { run, loading, error } = useRequest(() => emit("expired"));

function submit() {
  const reason = text.value.trim();
  if (loading.value || !reason) return;
  const input = command({ targetKind: props.kind, targetId: props.id, targetRevision: props.revision, reason });
  void run(signal => api.moderationReport(input, { signal }), () => {
    text.value = "";
    shown.value = false;
    sent.value = true;
  });
}
</script>

<template>
  <div class="report">
    <p v-if="sent" role="status">举报已提交。<RouterLink to="/cases">查看处理进度</RouterLink></p>
    <button v-else-if="!shown" class="trigger" @click="shown=true">举报{{ kind === "thread" ? "帖子" : "回复" }}</button>
    <form v-else @submit.prevent="submit">
      <label>举报理由<textarea v-model="text" autofocus required rows="3" maxlength="500" :disabled="loading" placeholder="请具体说明需要审核的问题"></textarea></label>
      <small class="muted">审核人员可见此说明。请勿包含不必要的个人信息。</small>
      <p v-if="error" class="notice" role="alert">{{ error }}</p>
      <div>
        <button class="primary" :disabled="loading || !text.trim()">{{ loading ? "提交中…" : "提交举报" }}</button>
        <button type="button" class="secondary" :disabled="loading" @click="shown=false">取消</button>
      </div>
    </form>
  </div>
</template>
<style scoped>
.report { margin-top: .6rem; font-size: .94rem }
.trigger { color: var(--muted); background: transparent; padding: .35rem 0; text-decoration: underline; text-underline-offset: 4px; min-height: 40px }
label { font-weight: 650 }
textarea { display: block; margin: .5rem 0; font-weight: 400 }
form { background: var(--canvas); border-radius: var(--control-radius); padding: 1rem }
form div { display: flex; gap: .5rem; flex-wrap: wrap; margin-top: 1rem }
</style>
