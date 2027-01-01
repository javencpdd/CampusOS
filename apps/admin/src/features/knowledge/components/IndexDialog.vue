<script setup lang="ts">
import { ref } from "vue";
import { DialogPanel, formatTime } from "@campusos/ui";
import { commandFor } from "@campusos/http-client";
import { useClient } from "../../../shared/api";
import { useMutation, useResource } from "../../../shared/resources";
import LoadNotice from "../../../shared/LoadNotice.vue";

defineEmits<{ close: [] }>();
const api = useClient();
const { data, loading, error, reload } = useResource(signal => api.knowledgeIndexStatus({ signal }));
const { pending, problem, run } = useMutation();
const kinds = [{ key: "material", name: "官方资料" }, { key: "thread", name: "校园帖子" }];
const selection = ref<string>();
const message = ref("");
let command = commandFor();
function schedule() {
  const kind = selection.value;
  if (!kind) return;
  const body = command({ kind });
  void run(signal => api.knowledgeRebuild(body, { signal }), () => {
    selection.value = undefined;
    command = commandFor();
    message.value = "已提交重建请求，请稍后刷新进度。";
    void reload();
  });
}
</script>
<template>
  <DialogPanel title="管理检索索引" :busy="pending" @close="$emit('close')">
    <p>这里记录两类来源的全量重建。单条内容会在发布或修改后自动更新。</p>
    <p v-if="message" role="status" class="success">{{ message }}</p>
    <LoadNotice :loading="loading" :error="error" @retry="reload" />
    <div v-if="data">
      <article v-for="type in kinds" :key="type.key">
        <h2>{{ type.name }}</h2>
        <p v-if="!data.runs.some(r => r.kind === type.key)" class="muted">没有全量重建记录</p>
        <div v-for="record in data.runs.filter(r => r.kind === type.key)" :key="record.id">
          <p>{{ record.finished ? "本次已完成" : "等待或处理中" }} · 已扫描 {{ record.processed }} 条</p>
          <small>{{ formatTime(record.updatedAt) }}</small>
        </div>
        <button v-if="selection !== type.key" :disabled="pending" @click="selection=type.key; message=''">重建{{ type.name }}索引</button>
        <template v-else>
          <p class="warning">提交后会从头扫描，之前同类的全量重建将停止。</p>
          <div class="actions">
            <button :disabled="pending" @click="selection=undefined">取消</button>
            <button class="primary" :disabled="pending" @click="schedule">确认重建</button>
          </div>
        </template>
      </article>
      <p>待处理的版块或集合共 {{ data.pendingScopes }} 个。</p>
      <small>若长时间没有进展，请联系运维人员检查本地消费者和投递回执。</small>
    </div>
    <p v-if="problem" role="alert">{{ problem }}</p>
    <div class="actions"><button :disabled="loading || pending" @click="reload">刷新进度</button></div>
  </DialogPanel>
</template>
<style scoped>
article { display: grid; border-top: 1px solid var(--border); gap: .7rem; margin-top: 1rem; padding: 1rem 0 }
p { margin: .5rem 0 }
article p { margin: 0 }
article > button { justify-self: start }
.actions { margin-top: 1rem }
</style>
