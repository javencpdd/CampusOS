<script setup lang="ts">
import { ref } from "vue";
import { commandFor } from "@campusos/http-client";
import { useRequest } from "@campusos/ui";
import { useClient } from "../../../shared/api";

const emit = defineEmits<{ expired: [] }>();
const api = useClient();
const command = commandFor();
const replies = ref(true);
const likes = ref(true);
const aid = ref(true);
const revision = ref(-1);
const status = ref("");
const { run, loading, error } = useRequest(() => emit("expired"), () => { revision.value = -1; });

function load() {
  status.value = "";
  void run(signal => api.notificationsPreferences({ signal }), current => {
    revision.value = current.revision;
    replies.value = current.replies;
    likes.value = current.likes;
    aid.value = current.aid;
  });
}
function save() {
  if (loading.value || revision.value < 0) return;
  status.value = "";
  const input = command({ expectedRevision: revision.value, replies: replies.value, likes: likes.value, aid: aid.value });
  void run(signal => api.notificationsUpdatePreferences(input, { signal }), saved => {
    revision.value = saved.revision;
    status.value = "接收设置已保存";
  });
}
load();
</script>

<template>
  <form class="panel" @submit.prevent="save" @change="status=''">
    <h2>接收设置</h2>
    <p>选择想收到的互动通知。举报和处置结果始终送达。</p>
    <template v-if="revision >= 0">
      <label><input type="checkbox" v-model="replies" :disabled="loading" />回复我的帖子</label>
      <label><input type="checkbox" v-model="likes" :disabled="loading" />点赞我的内容</label>
      <label><input type="checkbox" v-model="aid" :disabled="loading" />互助进度变化</label>
      <button class="secondary" :disabled="loading">保存设置</button>
    </template>
    <p v-else-if="loading" role="status">正在读取设置…</p>
    <p v-if="status" role="status">{{ status }}</p>
    <p v-if="error" class="notice" role="alert">{{ error }}</p>
    <button v-if="error" type="button" class="secondary" @click="load">重新读取设置</button>
  </form>
</template>

<style scoped>
form { padding: 23px }
h2 { font-size: 1.13rem }
p { color: var(--muted); font-size: .9rem; margin: .75rem 0 }
.notice { color: var(--danger) }
label { display: flex; align-items: center; gap: 10px; min-height: 44px; cursor: pointer }
input { accent-color: var(--brand); width: 18px; height: 18px; min-height: 0 }
button { width: 100%; margin-top: 1rem }
</style>
