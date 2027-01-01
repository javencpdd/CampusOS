<script setup lang="ts">
import { ref, shallowRef } from "vue";
import type { AppearanceManageResult, AppearancePublishInput } from "@campusos/api-client/admin";
import { useClient } from "../../../shared/api";
import { commandForForm, useMutation } from "../../../shared/resources";
import ThemeForm from "../components/ThemeForm.vue";

type Theme = AppearanceManageResult["themes"][number];
const api = useClient();
const { data } = defineProps<{ data: AppearanceManageResult }>();
const emit = defineEmits<{ saved: [text: string] }>();
const { problem, run, pending } = useMutation();
const brand = ref(data.brand);
const themeId = ref(data.themeId);
const modal = shallowRef<{ item?: Theme }>();
const confirm = ref("");
let command = commandForForm();
function reset() {
  problem.value = "";
  confirm.value = "";
  modal.value = undefined;
  command = commandForForm();
}
function done(text: string) {
  reset();
  emit("saved", text);
}
function saveSite() {
  if (pending.value || !brand.value.trim()) return;
  const body = { brand: brand.value.trim(), themeId: themeId.value, expectedRevision: data.revision };
  void run(signal => api.appearanceConfigure({ ...body, commandId: command(body) }, { signal }), () => done("站点外观已保存"));
}
function edit(item?: Theme) {
  reset();
  modal.value = { item };
}
function publish(value: Omit<AppearancePublishInput, "commandId">) {
  void run(signal => api.appearancePublish({ ...value, commandId: command(value) }, { signal }),
    () => done(value.enabled ? "已发布主题" : "已停用主题"));
}
function toggle(item: Theme) {
  publish({ name: item.name, accent: item.accent, corners: item.corners, enabled: !item.enabled, themeId: item.id, expectedRevision: item.revision });
}
</script>
<template>
  <h2>品牌与简易配色</h2>
  <p v-if="problem && !modal" role="alert" class="notice">{{ problem }}</p>
  <form class="card site" @submit.prevent="saveSite">
    <label>站点名称<input v-model="brand" :disabled="pending" required /></label>
    <label>默认主题
      <select v-model="themeId" :disabled="pending">
        <option value="">系统内置</option>
        <option v-for="theme in data.themes.filter(t => !t.removed && (!t.target || t.target === 'web'))" :key="theme.id" :value="theme.id" :disabled="!theme.enabled">
          {{ theme.name }}{{ theme.enabled ? "" : "（已停用）" }}
        </option>
      </select>
    </label>
    <button class="primary" :disabled="pending || !brand.trim() || Array.from(brand.trim()).length > 24 || data.themes.some(t => t.id===themeId && !t.enabled)">保存外观</button>
  </form>
  <section class="card themes">
    <header><h2>简易配色</h2><button :disabled="pending" @click="edit()">新建主题</button></header>
    <p class="muted">停用默认主题会暂时使用系统内置样式。重新启用后，原先的选择恢复生效。</p>
    <p v-if="!data.themes.some(t => !t.slug)" class="muted">暂无已发布主题</p>
    <article v-for="theme in data.themes.filter(t => !t.slug)" :key="theme.id">
      <div class="row">
        <div class="description">
          <span class="swatch" :style="{ backgroundColor: theme.accent, borderRadius: theme.corners === 'soft' ? '15px' : '4px' }"></span>
          <div><strong>{{ theme.name }}</strong>
            <div class="muted">版本 {{ theme.revision }} · {{ theme.enabled ? "已启用" : "已停用" }}{{ data.themeId===theme.id ? " · 站点默认" : "" }}</div>
          </div>
        </div>
        <div class="actions">
          <button :disabled="pending" @click="edit(theme)">编辑主题</button>
          <button v-if="theme.enabled" :disabled="pending" @click="confirm=theme.id">停用</button>
          <button v-else :disabled="pending" @click="toggle(theme)">重新启用</button>
        </div>
      </div>
      <div v-if="confirm===theme.id">
        <p>停用后，使用该主题的成员将在刷新页面后看到默认样式。</p>
        <div class="actions"><button :disabled="pending" @click="confirm=''">取消</button><button :disabled="pending" class="danger" @click="toggle(theme)">确认停用</button></div>
      </div>
    </article>
  </section>
  <ThemeForm v-if="modal" :item="modal.item" :pending="pending" :error="problem" @close="reset" @save="publish" />
</template>
<style scoped>
.site, .themes { padding: clamp(16px, 3vw, 25px); margin-top: 16px; min-width: 0 }
.site { grid-template-columns: 1fr 1fr auto; align-items: end }
label, .description { min-width: 0; overflow-wrap: anywhere }
header, .row, .description { display: flex; align-items: center; gap: 12px }
header, .row { justify-content: space-between; flex-wrap: wrap }
article { border-top: 1px solid var(--border); margin-top: 18px; padding-top: 16px }
.swatch { width: 48px; height: 48px; flex-shrink: 0 }
@container workspace (max-width: 730px) { .site { grid-template-columns: minmax(0,1fr) } }
</style>
