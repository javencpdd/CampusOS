<script setup lang="ts">
import { computed, inject, ref, shallowRef, watch } from "vue";
import { DialogPanel, useRequest } from "@campusos/ui";
import type { Pack, Theme } from "@campusos/theme-schema";
import { useClient } from "../../../shared/api";
import { unauthorized, useResource } from "../../../shared/resources";
import LoadNotice from "../../../shared/LoadNotice.vue";
import { explain, targetOf, type Decision, type Edition } from "../model/directory";
import { download } from "../model/transfer";
import { PreviewPanel } from "@campusos/theme-preview";
import PackSummary from "../preview/PackSummary.vue";
import HistoryList from "./HistoryList.vue";

const props = defineProps<{ item: Theme; brand: string }>();
const emit = defineEmits<{ close: []; decide: [value: Decision] }>();
const api = useClient();
function load(revision: number, signal: AbortSignal) {
  return api.appearanceExport({ themeId: props.item.id, revision: String(revision) }, { signal });
}
const { data: current, loading, error, reload } = useResource(signal => load(props.item.revision, signal));
const request = useRequest(inject(unauthorized, () => {}), undefined, explain);
const selected = ref<Edition>();
const older = shallowRef<Pack>();
const revision = computed(() => selected.value?.revision ?? props.item.revision);
const viewing = computed(() => revision.value === props.item.revision ? current.value : older.value);
const rollback = computed(() => !props.item.removed && selected.value && viewing.value &&
  props.item.version !== viewing.value.version && ["install","update","rollback"].includes(selected.value.action));
watch(revision, () => {
  request.cancel();
  older.value = undefined;
  if (revision.value !== props.item.revision) fetchPrior();
});
function fetchPrior() { void request.run(signal => load(revision.value, signal), value => { older.value = value; }); }
</script>
<template>
  <DialogPanel class="versions" title="预览与历史" :busy="false" @close="emit('close')">
    <LoadNotice v-if="!current" :loading="loading" :error="error" @retry="reload" />
    <div v-else class="split">
      <HistoryList :item="item" :selected="revision" @choose="selected=$event" />
      <div v-if="viewing" class="preview">
        <PackSummary :pack="viewing" />
        <PreviewPanel :pack="viewing" :before="current" :compare="viewing.version!==current.version" :target="targetOf(item)" :brand="brand" />
        <div class="actions">
          <button @click="download(viewing)">导出此版本</button>
          <button v-if="rollback" class="danger" @click="emit('decide',{action:'rollback',item,revision,version:viewing.version})">回滚到此版本</button>
        </div>
      </div>
      <LoadNotice v-else :loading="request.loading.value" :error="request.error.value" @retry="fetchPrior" />
    </div>
  </DialogPanel>
</template>
<style scoped>
dialog.versions { width: min(72rem,100% - 1.4rem) }
.split { display: grid; grid-template-columns: 12rem minmax(0,1fr); align-items: start; gap: 1.2rem }
.actions { margin-top: 1rem }
@media(max-width: 750px) { .split { grid-template-columns: minmax(0,1fr); gap: .7rem } }
</style>
