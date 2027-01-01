<script setup lang="ts">
import { ref, watch } from "vue";
import { DialogPanel } from "@campusos/ui";
import { commandFor } from "@campusos/http-client";
import LoadNotice from "../../../shared/LoadNotice.vue";
import { useClient } from "../../../shared/api";
import { useMutation, useResource } from "../../../shared/resources";
import { audience, reference, type Collection, type Material } from "../model/materials";

const props = defineProps<{ group: Collection; item?: Material; revision?: number }>();
const emit = defineEmits<{ close: []; saved: [message: string] }>();
const api = useClient();
const title = ref("");
const origin = ref("");
const body = ref("");
const confirm = ref(false);
const command = commandFor();
const { pending, problem, run } = useMutation();
const { data, error, loading, reload } = useResource(async signal => {
  if (!props.item) return;
  return api.knowledgeRevision({ id: props.item.id }, { revision: String(props.revision ?? props.item.revision) }, { signal });
});
watch(data, source => {
  if (!source) return;
  title.value = source.title;
  origin.value = source.origin;
  body.value = source.body;
});
function save(action: "publish" | "draft") {
  if (action === "publish" && (!props.group.enabled || !confirm.value)) return;
  const input = command({ title: title.value.trim(), body: body.value.trim(), origin: origin.value.trim(),
    expectedRevision: props.item?.revision ?? 0, collection: reference(props.group), action });
  void run(signal => props.item ? api.knowledgeReviseMaterial({ id: props.item.id }, input, { signal })
    : api.knowledgeCreateMaterial(input, { signal }), () => {
    emit("saved", (action === "publish" ? "已发布" : "已保存草稿") + "「" + input.title + "」");
  });
}
</script>
<template>
  <DialogPanel class="editor" :title="!item ? '新建资料' : revision ? '使用历史版本' : '编辑资料'" :busy="pending" @close="emit('close')">
    <LoadNotice :loading="loading" :error="error" @retry="reload" />
    <form v-if="!loading && !error" @submit.prevent="save(confirm ? 'publish' : 'draft')">
      <small>{{ group.name }} · {{ audience(group.audience).text }}{{ group.enabled ? "" : " · 集合停用中" }}</small>
      <p v-if="revision" class="muted">内容来自第 {{ revision }} 版。保存后将新增一个版本。</p>
      <template v-if="!confirm">
        <label>资料标题<input v-model="title" required maxlength="160" :disabled="pending" /></label>
        <label>发布单位或出处<input v-model="origin" required maxlength="160" :disabled="pending" /></label>
        <label>正文<textarea v-model="body" required rows="10" maxlength="20000" :disabled="pending" /></label>
        <small v-if="item?.publishedRevision">保存草稿后，读者仍可查看第 {{ item.publishedRevision }} 版。</small>
      </template>
      <section v-else>
        <h2>{{ title }}</h2>
        <p class="muted">{{ origin }}</p>
        <p class="body">{{ body }}</p>
        <p><strong>{{ audience(group.audience).hint }}</strong> {{ item?.publishedRevision ? "发布后，新版会立即替换原有发布版。" : "发布后，资料会立即向该范围内的读者开放。" }}</p>
      </section>
      <p v-if="problem" role="alert">{{ problem }}</p>
      <div v-if="confirm" class="actions" key="publish">
        <button type="button" :disabled="pending" @click="confirm=false">返回编辑</button>
        <button class="primary" :disabled="pending">确认发布</button>
      </div>
      <div v-else class="actions" key="draft">
        <button :disabled="pending">保存草稿</button>
        <button type="button" class="primary" :disabled="pending || !group.enabled || !title.trim() || !origin.trim() || !body.trim()"
          @click="confirm = true">发布前核对</button>
      </div>
    </form>
  </DialogPanel>
</template>
<style scoped>
.editor { width: min(44rem, 100% - 1.25rem); overflow-wrap: anywhere }
.body { white-space: pre-wrap; border-top: 1px solid var(--border); padding-top: 1rem; line-height: 1.8 }
textarea { resize: vertical }
</style>
