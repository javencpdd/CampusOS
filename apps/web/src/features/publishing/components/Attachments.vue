<script setup lang="ts">
import { computed, ref } from "vue";
import { formatBytes } from "@campusos/ui";
import { FileLibrary, type LibraryFile } from "../../assets";
import { selected, type Selection } from "../model/manuscript";

const files = defineModel<Selection[]>({ required: true });
const emit = defineEmits<{ expired: [] }>();
const show = ref(false);
const ids = computed(() => files.value.flatMap(item => item.objectId ? [item.objectId] : []));
function pick(item: LibraryFile) {
  if (files.value.length >= 8 || ids.value.includes(item.id)) return;
  files.value.push(selected(item));
  show.value = false;
}
</script>

<template>
  <section class="attachments">
    <div class="heading">
      <h2>文章附件 · {{ files.length }} / 8</h2>
      <button type="button" class="secondary" :aria-expanded="show" :disabled="files.length>=8"
        @click="show=!show">{{ show ? "收起文件库" : "添加附件" }}</button>
    </div>
    <p class="muted">读者可按文章权限下载原件。移除后保存可解除文章引用，你的文件库会保留原件。</p>
    <div v-for="(item, i) in files" :key="item.keepId || item.objectId" class="selected">
      <div class="heading">
        <span>{{ item.name }} · {{ formatBytes(item.size) }}</span>
        <button class="remove" type="button" :aria-label="'移除 ' + item.name" @click="files.splice(i, 1)">移除</button>
      </div>
      <input v-model="item.caption" :aria-label="'附件说明 ' + item.name" placeholder="添加说明或图片替代文字（可选）" />
      <label v-if="item.mediaType.startsWith('image/')">
        <input v-model="item.inline" type="checkbox" />在正文下方显示图片
      </label>
    </div>
    <FileLibrary v-if="show" picker :selected="ids" @pick="pick" @expired="emit('expired')" />
  </section>
</template>

<style scoped>
.attachments { margin-top: 28px; border-top: 1px solid var(--line); padding-top: 20px; font-size: .92rem }
.heading, label { display: flex; align-items: center; gap: 8px; flex-wrap: wrap }
.heading { justify-content: space-between; margin-bottom: 5px }
h2 { font-size: 1.05rem }
p { margin-bottom: 14px }
.selected { padding: 10px 16px 18px; background: var(--canvas); border-radius: var(--control-radius); margin: 14px 0 }
span { flex: 1; min-width: 0 }
.remove { color: var(--danger); padding: 8px; background: transparent; min-height: 42px }
label { margin-top: 8px }
input[type=checkbox] { min-height: 0; width: 18px; height: 18px; accent-color: var(--brand) }
</style>
