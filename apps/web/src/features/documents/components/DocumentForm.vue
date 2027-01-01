<script setup lang="ts">
import { computed, ref, shallowRef } from "vue";
import { formatBytes } from "@campusos/ui";
import { FileLibrary, type LibraryFile } from "../../assets";
import { initialTitle, type DocumentItem, type Intent } from "../model/documents";

const props = defineProps<{ item?: DocumentItem; mode: "rename" | "create" | "replace"; busy: boolean }>();
const emit = defineEmits<{ cancel: []; expired: []; submit: [value: Intent] }>();
const title = ref(props.item?.title ?? "");
const file = shallowRef<LibraryFile>();
const ready = computed(() => {
  const value = title.value.trim();
  if (props.mode === "replace") return !!file.value;
  if (!value || Array.from(value).length > 100) return false;
  return props.mode === "rename" ? props.item?.title !== value : !!file.value;
});
function pick(value: LibraryFile) {
  if (!title.value.trim()) title.value = initialTitle(value.name);
  file.value = value;
}
function submit() {
  if (!ready.value || props.busy) return;
  const item = props.item;
  if (props.mode === "rename" && item) emit("submit", { type: "rename", item, title: title.value });
  if (!file.value) return;
  const { id, revision } = file.value;
  if (props.mode === "replace" && item) emit("submit", { type: "replace", item, file: { id, revision } });
  if (props.mode === "create") emit("submit", { type: "create", title: title.value, file: { id, revision } });
}
</script>

<template>
  <div class="form">
    <p v-if="mode === 'replace'" class="muted">新原件将成为当前版本，原有版本保留在版本记录中。</p>
    <FileLibrary v-if="mode !== 'rename' && !file" picker @pick="pick" @expired="emit('expired')" />
    <form v-else @submit.prevent="submit">
      <div v-if="file" class="original">
        <span><strong>{{ file.name }}</strong> · {{ formatBytes(file.size) }}</span>
        <button class="secondary" type="button" :disabled="busy" @click="file = undefined">重新选择</button>
      </div>
      <label v-if="mode !== 'replace'">文档标题
        <input v-model="title" required :disabled="busy" placeholder="为这份资料起个名字" />
        <small :class="{ notice: Array.from(title.trim()).length > 100 }">{{ Array.from(title.trim()).length }} / 100</small>
      </label>
      <div class="actions">
        <button class="primary" type="submit" :disabled="!ready || busy">{{ mode === "create" ? "创建文档" : mode === "replace" ? "保存新版本" : "保存标题" }}</button>
        <button class="secondary" type="button" :disabled="busy" @click="emit('cancel')">取消</button>
      </div>
    </form>
  </div>
</template>
<style scoped>
.form, form, label { display: grid; gap: 14px; min-width: 0 }
label { gap: 5px; font-weight: 600 }
small { font-weight: 400; justify-self: end }
.original, .actions { display: flex; align-items: center; gap: 10px; flex-wrap: wrap }
.original { justify-content: space-between; padding: 12px 16px; background: var(--pale); border-radius: var(--control-radius) }
</style>
