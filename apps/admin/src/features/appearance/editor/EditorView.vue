<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref } from "vue";
import { onBeforeRouteLeave } from "vue-router";
import { Icon } from "@campusos/icons";
import { DialogPanel, formatBytes } from "@campusos/ui";
import { targets } from "@campusos/theme-schema";
import { targetOf, type Draft, type Site, type Source } from "../model/directory";
import { download } from "../model/transfer";
import { PreviewPanel } from "@campusos/theme-preview";
import PublishDialog from "../publication/PublishDialog.vue";
import MetadataFields from "./MetadataFields.vue";
import TokenFields from "./TokenFields.vue";
import LayoutFields from "./LayoutFields.vue";
import ImageField from "./ImageField.vue";
import ConfirmLeave from "./ConfirmLeave.vue";
import { workingCopy } from "./workingCopy";

const props = defineProps<{ site: Site; initial: Source; draft: Draft }>();
const emit = defineEmits<{ exit: []; saved: [text: string] }>();
const { value, valid, patch, undo, redo, canUndo, canRedo, dirty, status, pending, problem,
  issues, stale, blocked, source, save, replace, existing, linked } = workingCopy(props.site, props.initial, props.draft);
const target = targetOf(value.value);
const tabs = { base: "信息", style: "设计", layout: "布局", assets: "图片" };
const tab = ref<keyof typeof tabs>("base");
const reading = ref(false);
const busy = computed(() => pending.value || reading.value);
const publishing = ref(false);
const leaving = ref(false);
const title = ref<HTMLElement>();
const size = computed(() => formatBytes(new TextEncoder().encode(JSON.stringify(value.value)).length));
const notice = computed(() => issues.value.join(" ") || stale.value || blocked.value);
let resolve: ((ok: boolean) => void) | undefined;
function close() {
  if (dirty.value) leaving.value = true;
  else emit("exit");
}
function finish(leave: boolean) {
  leaving.value = false;
  if (resolve) { resolve(leave); resolve = undefined; }
  else if (leave) emit("exit");
}
function unload(e: BeforeUnloadEvent) {
  if (!dirty.value && !busy.value) return;
  e.preventDefault();
  e.returnValue = true;
}
onMounted(() => {
  title.value?.focus();
  window.addEventListener("beforeunload",unload);
});
onBeforeRouteLeave(() => {
  if (busy.value || publishing.value || replace.value || leaving.value) return false;
  if (!dirty.value) return true;
  leaving.value = true;
  return new Promise<boolean>(done => { resolve = done; });
});
onBeforeUnmount(() => { resolve?.(false); window.removeEventListener("beforeunload",unload); });
</script>
<template>
  <div class="editor">
    <div class="page-title">
      <div>
        <h1 ref="title" tabindex="-1">风格编辑器</h1>
        <p>{{ targets[target] }} · {{ size }} · {{ dirty ? "尚未保存" : linked ? "已保存草稿" : "编辑副本" }}</p>
      </div>
      <div class="actions">
        <button :disabled="busy" @click="close">返回目录</button>
        <button :disabled="busy || !!issues.length" @click="download(value)">导出 JSON</button>
        <button :disabled="busy || !!issues.length || !!stale" @click="save()">保存草稿</button>
        <button class="primary" :disabled="busy || !!notice" @click="publishing=true">检查发布</button>
      </div>
    </div>
    <p v-if="status" role="status" class="success">{{ status }}</p>
    <p v-if="problem && !replace" role="alert">{{ problem }}</p>
    <p v-if="notice" role="alert">{{ notice }}{{ issues.length ? "预览保留上一次有效配置。" : "" }}</p>
    <div class="columns">
      <fieldset class="card controls" :disabled="busy">
        <div class="bar">
          <strong>编辑选项</strong>
          <button aria-label="撤销" title="撤销" :disabled="!canUndo" @click="undo"><Icon name="undo" :size="18" /></button>
          <button aria-label="重做" title="重做" :disabled="!canRedo" @click="redo"><Icon name="redo" :size="18" /></button>
        </div>
        <div class="bar tabs" role="group" aria-label="编辑类别">
          <template v-for="(label,id) in tabs" :key="id">
            <button v-if="id!=='assets' || target!=='admin'" :aria-pressed="id===tab" @click="tab=id">{{ label }}</button>
          </template>
        </div>
        <MetadataFields v-if="tab==='base'" :pack="value" :lock-id="!!source.themeId" @patch="patch" />
        <TokenFields v-else-if="tab==='style'" :pack="value" @patch="patch" />
        <LayoutFields v-else-if="tab==='layout'" :pack="value" :target="target" @patch="patch" />
        <template v-else>
          <small>只使用有权再分发的图片。图片会随风格包公开，导出时一并包含。</small>
          <ImageField v-if="target==='web'" name="logo" :value="value.logo" @change="patch({logo:$event})" @busy="reading=$event" />
          <ImageField name="artwork" :value="value.artwork" @change="patch({artwork:$event})" @busy="reading=$event" />
        </template>
      </fieldset>
      <div class="card visual">
        <h2>实时预览</h2>
        <PreviewPanel :pack="valid" :target="target" :brand="site.brand" />
        <small>使用示例内容预览，发布前可对照当前版本。每位管理员可保留一份草稿。</small>
      </div>
    </div>
    <PublishDialog v-if="publishing" :site="site" :source="source" @close="publishing=false" @saved="emit('saved',$event)" />
    <ConfirmLeave v-if="leaving" :saved="!!linked" @stay="finish(false)" @leave="finish(true)" />
    <DialogPanel v-if="replace" title="替换现有草稿" :busy="pending" @close="replace=false">
      <p class="warning">保存后会替换草稿「{{ existing?.pack.name }}」。若仍需保留它，请先导出。</p>
      <p v-if="problem" role="alert">{{ problem }}</p>
      <div class="actions">
        <button :disabled="pending" @click="replace=false">取消</button>
        <button v-if="existing" :disabled="pending" @click="download(existing.pack)">导出旧草稿</button>
        <button class="danger" :disabled="pending" @click="save(true)">确认替换</button>
      </div>
    </DialogPanel>
  </div>
</template>
<style scoped>
.editor > [role=alert] { margin-bottom: .8rem }
.columns { display: grid; grid-template-columns: minmax(17rem,20rem) minmax(0,1fr); gap: 1rem; align-items: start }
.controls, .visual { margin: 0; min-width: 0; padding: 1rem }
.bar { display: flex; gap: .4rem; flex-wrap: wrap; align-items: center; margin-bottom: .75rem }
.bar strong { margin-right: auto }
.bar button { display: grid; place-items: center; min-width: 40px; padding: .38rem; font-size: .88rem }
.tabs { background: var(--canvas); padding: .25rem; border-radius: var(--control-radius); gap: .15rem }
.tabs button { flex: auto; border: none; background: transparent }
.tabs button[aria-pressed=true] { background: var(--paper); color: var(--brand); box-shadow: var(--shadow) }
.visual { position: sticky; top: 1rem }
.visual small { margin-top: .9rem }
h2 { font-size: 1rem; margin-bottom: .9rem }
dialog .actions { margin-top: 1rem }
@container workspace (max-width: 730px) {
  .columns { grid-template-columns: minmax(0,1fr) }
  .controls { max-height: 28rem; overflow-y: auto }
  .visual { position: static }
  .actions { justify-content: flex-start }
}
</style>
