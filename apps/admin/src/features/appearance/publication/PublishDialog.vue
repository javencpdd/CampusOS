<script setup lang="ts">
import { computed } from "vue";
import { DialogPanel } from "@campusos/ui";
import { problems } from "@campusos/theme-schema";
import { useClient } from "../../../shared/api";
import { commandForForm, useMutation, useResource } from "../../../shared/resources";
import LoadNotice from "../../../shared/LoadNotice.vue";
import { blocker, explain, targetOf, type Site, type Source } from "../model/directory";
import { download } from "../model/transfer";
import { PreviewPanel } from "@campusos/theme-preview";
import PackSummary from "../preview/PackSummary.vue";

const props = defineProps<{ site: Site; source: Source; editable?: boolean }>();
const emit = defineEmits<{ close: []; edit: []; saved: [text: string] }>();
const { pack, themeId, baseRevision } = props.source;
const api = useClient();
const key = commandForForm();
const { data, loading, error, reload } = useResource(async signal => {
  const previous = themeId ? await api.appearanceExport({ themeId, revision: String(baseRevision) }, { signal }) : undefined;
  return { previous };
});
const { problem, run, pending } = useMutation(explain);
const blocked = computed(() => problems(pack).join(" ") || blocker(props.site, props.source));
function publish() {
  if (blocked.value || !data.value) return;
  const value = props.source;
  void run(signal => api.appearanceInstall({ ...value, commandId: key(value) }, { signal }),
    () => emit("saved", "已发布「" + pack.name + "」" + pack.version + "。"));
}
</script>
<template>
  <DialogPanel class="publish-dialog" title="发布检查" :busy="pending" @close="emit('close')">
    <PackSummary :pack="pack" />
    <LoadNotice v-if="!data" :loading="loading" :error="error" @retry="reload" />
    <PreviewPanel v-else :pack="pack" :target="targetOf(pack)" :brand="site.brand" :before="data.previous" compare />
    <p v-if="blocked || problem" role="alert">{{ blocked || problem }}</p>
    <p v-else class="warning">
      {{ themeId ? "更新后立即启用，已选用该包的页面将使用新版本。旧版本保留在历史中。" : "安装后立即启用。默认风格保持不变，可在目录中单独设置。" }}
      {{ source.draftRevision ? "发布成功后会清除此草稿。" : "" }}
    </p>
    <div class="actions">
      <button :disabled="pending" @click="emit('close')">取消</button>
      <button :disabled="pending" @click="download(pack)">导出文件</button>
      <button v-if="editable" :disabled="pending" @click="emit('edit')">继续编辑</button>
      <button class="primary" :disabled="pending || !!blocked || !data" @click="publish">{{ pending ? "正在发布…" : themeId ? "确认更新" : "安装并发布" }}</button>
    </div>
  </DialogPanel>
</template>
<style scoped>
dialog.publish-dialog { --preview-height: clamp(200px, 100dvh - 26rem, 48dvh); width: min(66rem,100% - 1.4rem) }
p, .actions { margin-top: 1rem }
</style>
