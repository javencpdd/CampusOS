<script setup lang="ts">
import { nextTick, onMounted, onScopeDispose, ref, shallowRef, watch } from "vue";
import { EditorView } from "prosemirror-view";
import { setBlockType } from "prosemirror-commands";
import { undo, redo } from "prosemirror-history";
import type { Command } from "prosemirror-state";
import { validURL } from "@campusos/article-ui";
import { schema, initialState, serialize, link, bold, italic, inlineCode, hasMark } from "../model/editor";
import { formats, type Blocks } from "../model/manuscript";
import "prosemirror-view/style/prosemirror.css";

const props = defineProps<{ blocks: Blocks; disabled: boolean }>();
const emit = defineEmits<{ "update:blocks": [value: Blocks] }>();
const target = ref<HTMLDivElement>();
const field = ref<HTMLInputElement>();
const show = ref(false);
const value = ref("");
const message = ref("");
const state = shallowRef(initialState(props.blocks));
let view: EditorView | undefined;
onMounted(() => {
  view = new EditorView(target.value!, {
    state: state.value,
    attributes: { role: "textbox", "aria-multiline": "true", "aria-label": "文章正文", lang: "zh-CN" },
    editable: () => !props.disabled,
    dispatchTransaction(transaction) {
      if (!view || (transaction.docChanged && props.disabled)) return;
      const updated = state.value.apply(transaction);
      view.updateState(updated);
      state.value = updated;
      if (transaction.docChanged) emit("update:blocks", serialize(updated.doc));
      if (transaction.selectionSet || transaction.docChanged) { show.value = false; message.value = ""; }
    },
    handleDOMEvents: {
      paste(editor, event) {
        event.preventDefault();
        const text = event.clipboardData?.getData("text/plain");
        if (!props.disabled && text) editor.pasteText(text, event);
        return true;
      },
      drop(_editor, event) { event.preventDefault(); return true; },
    },
  });
});
watch(() => props.disabled, () => view?.setProps({ editable: () => !props.disabled }), { flush: "sync" });
onScopeDispose(() => { view?.destroy(); view = undefined; });

function apply(command: Command) {
  if (view && !props.disabled) {
    command(state.value, view.dispatch, view);
    view.focus();
  }
}
function select(event: Event) {
  const input = event.target as HTMLSelectElement;
  apply(setBlockType(schema.nodes[input.value]));
  input.value = state.value.selection.$from.parent.type.name;
}
function openLink() {
  message.value = "";
  if (show.value) return closeLink();
  if (!link("")(state.value)) {
    message.value = "请在同一段选中一段普通文字，再添加链接。";
    return;
  }
  const { from, to } = state.value.selection;
  const marks = state.value.doc.nodeAt(from)?.marks || [];
  value.value = schema.marks.link.isInSet(marks)?.attrs.href ?? "";
  if (!state.value.doc.rangeHasMark(from, to, schema.marks.link)) value.value = "";
  show.value = true;
  void nextTick(() => field.value?.focus());
}
function closeLink() {
  show.value = false;
  message.value = "";
  view?.focus();
}
function save(url: string) {
  if (url && !validURL(url)) {
    message.value = "请填写完整 HTTPS 地址，不含账号、空格或控制字符。";
    return;
  }
  apply(link(url));
  closeLink();
}
</script>

<template>
  <section class="editor" aria-label="正文编辑器">
    <div class="tools" role="group" aria-label="文字格式">
      <select aria-label="段落样式" :value="state.selection.$from.parent.type.name" @change="select">
        <option v-for="[id, name] in formats" :key="id" :value="id">{{ name }}</option>
      </select>
      <button type="button" aria-label="加粗" title="加粗" :aria-pressed="hasMark(state, 'bold')"
        :disabled="!bold(state)" @mousedown.prevent @click="apply(bold)"><b>B</b></button>
      <button type="button" aria-label="斜体" title="斜体" :aria-pressed="hasMark(state, 'italic')"
        :disabled="!italic(state)" @mousedown.prevent @click="apply(italic)"><i>I</i></button>
      <button type="button" aria-label="行内代码" title="行内代码" :aria-pressed="hasMark(state, 'inlineCode')"
        :disabled="!inlineCode(state)" @mousedown.prevent @click="apply(inlineCode)">&lt;/&gt;</button>
      <button type="button" :aria-expanded="show" :aria-pressed="hasMark(state, 'link')" @mousedown.prevent @click="openLink">链接</button>
      <span class="split"></span>
      <button type="button" :disabled="!undo(state)" @mousedown.prevent @click="apply(undo)">撤销</button>
      <button type="button" :disabled="!redo(state)" @mousedown.prevent @click="apply(redo)">重做</button>
    </div>
    <div v-if="show" class="url" @keydown.esc.prevent="closeLink">
      <input ref="field" v-model="value" type="url" autocomplete="off" aria-label="链接地址"
        placeholder="https://" @keydown.enter.prevent="save(value.trim())" />
      <button class="primary" type="button" :disabled="!value.trim()" @click="save(value.trim())">应用链接</button>
      <button v-if="hasMark(state, 'link')" class="secondary" type="button" @click="save('')">移除链接</button>
      <button class="secondary" type="button" @click="closeLink">取消</button>
    </div>
    <p v-if="message" class="notice" role="alert">{{ message }}</p>
    <div ref="target" class="paper" />
  </section>
</template>

<style scoped>
.editor { background: var(--paper); border: 1px solid var(--edge); border-radius: var(--control-radius) }
.editor:focus-within { border-color: var(--brand); box-shadow: 0 0 0 2px var(--pale) }
.tools, .url { display: flex; flex-wrap: wrap; gap: 5px; padding: 8px 10px; border-bottom: 1px solid var(--line); align-items: center }
.tools { position: sticky; top: 0; z-index: 2; background: var(--canvas); border-radius: var(--control-radius) var(--control-radius) 0 0; font-size: .95rem }
.tools select { width: auto; background: var(--paper); min-height: 44px; padding: 4px 8px }
.tools button { background: transparent; color: var(--brand); border-radius: var(--chip-radius); min-height: 44px; min-width: 44px; padding: 5px 9px }
.tools button:hover:not(:disabled), .tools button[aria-pressed=true] { background: var(--pale) }
.tools button:disabled { color: var(--muted) }
.split { flex: 1 }
.url input { flex: 1 1 265px }
.notice { padding-inline: 14px }
.paper :deep(.ProseMirror) { scroll-margin-top: 7rem; min-height: 235px; padding: 18px; outline: none; font-size: 1.05rem; line-height: 1.84; overflow-wrap: anywhere }
.paper :deep(p) { margin: 0 0 .5rem }
.paper :deep(h2) { font-size: 1.25em; margin: .6em 0 }
.paper :deep(blockquote) { margin: 1em 0; border-left: 4px solid var(--brand); padding: .45em 1em; background: var(--pale) }
.paper :deep(.bullet) { margin-left: 1.5em; display: list-item; list-style-type: disc }
.paper :deep(pre) { padding: 12px; background: var(--code); color: var(--code-text); white-space: pre-wrap; border-radius: var(--control-radius) }
.paper :deep(code) { color: var(--warn); background: var(--warn-wash); border-radius: var(--chip-radius) }
.paper :deep(.link) { color: var(--brand); text-underline-offset: 4px; text-decoration: underline }
@media(max-width: 480px) {
  .tools { padding: 6px; gap: 3px }
  .tools button { padding-inline: 6px }
  .paper :deep(.ProseMirror) { min-height: 185px; padding: 14px; scroll-margin-top: 8rem }
}
</style>
