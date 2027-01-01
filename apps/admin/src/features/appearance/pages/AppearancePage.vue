<script setup lang="ts">
import { defineAsyncComponent, inject, ref, shallowRef } from "vue";
import { PageTitle } from "@campusos/ui-admin";
import { Icon } from "@campusos/icons";
import { useRequest } from "@campusos/ui";
import { nextVersion, type Pack, type Theme } from "@campusos/theme-schema";
import { useClient } from "../../../shared/api";
import { unauthorized, useResource } from "../../../shared/resources";
import LoadNotice from "../../../shared/LoadNotice.vue";
import { useConsoleTheme } from "../model/console";
import { explain, prepare, type Decision, type Source } from "../model/directory";
import DraftStrip from "../editor/DraftStrip.vue";
import { suggestId } from "../editor/new";
import DefaultSlots from "../catalog/DefaultSlots.vue";
import PalettePanel from "../catalog/PalettePanel.vue";
import PackageList from "../catalog/PackageList.vue";
import DecisionDialog from "../publication/DecisionDialog.vue";

const TemplateGallery = defineAsyncComponent(() => import("../library/TemplateGallery.vue"));
const EditorView = defineAsyncComponent(() => import("../editor/EditorView.vue"));
const NewPackDialog = defineAsyncComponent(() => import("../editor/NewPackDialog.vue"));
const HistoryDialog = defineAsyncComponent(() => import("../publication/HistoryDialog.vue"));
const PublishDialog = defineAsyncComponent(() => import("../publication/PublishDialog.vue"));
const ImportDialog = defineAsyncComponent(() => import("../installation/ImportDialog.vue"));

const api = useClient();
const theme = useConsoleTheme();
const { data, reload, loading, error } = useResource(signal => api.appearanceManage({ signal }));
const { data: draft, reload: reloadDraft, error: draftError } = useResource(signal => api.appearanceDraft({ signal }));
const request = useRequest(inject(unauthorized, () => {}), undefined, explain);
const tab = ref<"active" | "removed" | "library">("active");
const message = ref("");
const importing = ref(false);
const creating = ref(false);
const editing = shallowRef<Source>();
const decision = shallowRef<Decision>();
const inspecting = shallowRef<Theme>();
const staged = shallowRef<Source>();
function start(source: Source) {
  request.cancel();
  creating.value = false;
  staged.value = undefined;
  editing.value = source;
  message.value = "";
}
function stage(pack: Pack) {
  if (!data.value) return;
  importing.value = false;
  staged.value = prepare(data.value, pack);
}
function copyPack(pack: Pack) {
  if (!data.value) return;
  const id = suggestId(data.value.themes.map(t => t.slug ?? ""),pack.id);
  start({ baseRevision: 0, pack: { ...pack, id, version: "1.0.0", name: Array.from(pack.name).slice(0,20).join("") + " 副本" } });
}
function edit(item: Theme, copy = false) {
  void request.run(signal => api.appearanceExport({ themeId: item.id, revision: String(item.revision) }, { signal }), pack => {
    if (!data.value) return;
    if (copy) {
      copyPack(pack);
    } else {
      start({ themeId: item.id, baseRevision: item.revision, pack: { ...pack, version: nextVersion(item.latest ?? pack.version) || pack.version } });
    }
  });
}
function refresh(text = "") {
  request.cancel();
  editing.value = decision.value = inspecting.value = staged.value = undefined;
  message.value = text;
  if (text) tab.value = "active";
  void reload();
  void reloadDraft();
  theme.refresh();
}
</script>
<template>
  <EditorView v-if="editing && data && draft" :site="data" :initial="editing" :draft="draft" @exit="refresh()" @saved="refresh" />
  <template v-else>
    <PageTitle title="站点外观" description="分别管理用户端、管理端和成员主页的风格。" icon="palette">
      <button :disabled="loading" @click="refresh()">刷新外观</button>
      <button :disabled="!data" @click="importing=true"><Icon name="upload" :size="17" />导入风格包</button>
      <button class="primary" :disabled="!data || !draft" @click="creating=true"><Icon name="plus" :size="17" />新建风格包</button>
    </PageTitle>
    <LoadNotice v-if="!data" :loading="loading" :error="error" @retry="reload" />
    <div v-else class="center-body">
      <p v-if="message" role="status" class="success">{{ message }}</p>
      <p v-if="request.error.value" role="alert">{{ request.error.value }}</p>
      <p v-if="request.loading.value" role="status">正在读取风格包…</p>
      <LoadNotice v-if="draftError" :loading="false" :error="draftError" @retry="reloadDraft" />
      <DraftStrip v-if="draft" :draft="draft" @edit="start" @discarded="message='草稿已丢弃。'; reloadDraft()" />
      <DefaultSlots :site="data" @decide="decision=$event" />
      <div class="catalog-tabs" role="group" aria-label="风格包目录">
        <button :aria-pressed="tab==='active'" @click="tab='active'">已安装</button>
        <button :aria-pressed="tab==='library'" @click="tab='library'">官方风格</button>
        <button :aria-pressed="tab==='removed'" @click="tab='removed'">已卸载</button>
      </div>
      <TemplateGallery v-if="tab==='library'" :site="data" :editable="!!draft" @stage="stage" @copy="copyPack" @inspect="inspecting=$event" @removed="tab='removed'" />
      <PackageList v-else :key="tab" :site="data" :removed="tab==='removed'" @inspect="inspecting=$event" @decide="decision=$event" :editable="!!draft" @edit="edit" @copy="edit($event,true)" />
      <div v-if="tab==='active'"><PalettePanel :data="data" @saved="refresh" /></div>
      <NewPackDialog v-if="creating" :site="data" @close="creating=false" @start="start({pack:$event,baseRevision:0})" />
      <ImportDialog v-if="importing" @inspected="stage" @close="importing=false" />
      <PublishDialog v-if="staged" :site="data" :source="staged" :editable="!!draft" @edit="start(staged)" @close="staged=undefined" @saved="refresh" />
      <HistoryDialog v-if="inspecting" :item="inspecting" :brand="data.brand" @close="inspecting=undefined" @decide="decision=$event" />
      <DecisionDialog v-if="decision" :site="data" :decision="decision" @close="decision=undefined" @saved="refresh" />
    </div>
  </template>
</template>
<style scoped>
.center-body { display: grid; gap: 1.25rem; grid-template-columns: minmax(0,1fr) }
.success { margin: 0 }
.page-title button { display: inline-flex; gap: .45rem; align-items: center }
.catalog-tabs { display: flex; gap: .65rem; flex-wrap: wrap; margin-bottom: -.4rem; border-bottom: 1px solid var(--line) }
.catalog-tabs button { padding-inline: .76rem; border: 0; background: transparent; border-radius: 0; color: var(--muted); border-bottom: 3px solid transparent }
.catalog-tabs button[aria-pressed=true] { color: var(--brand); border-bottom-color: currentColor }
.catalog-tabs button:hover { background: var(--pale) }
</style>
