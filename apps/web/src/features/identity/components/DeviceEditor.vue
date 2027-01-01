<script setup lang="ts">
import { computed, onBeforeUnmount, onMounted, ref, watch } from "vue";
import { commandId } from "@campusos/http-client";
import { DialogPanel, formatTime, useRequest } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { capabilities, constrain, deviceError, emptyResources, explainSelection, permissions, templates, visibleScopes, type Device } from "../model/devices";
import ResourceSelector from "./ResourceSelector.vue";

const props = defineProps<{ current?: Device }>();
const emit = defineEmits<{ close: []; expired: [] }>();
const api = useClient();
const { loading, error, run, cancel } = useRequest(() => emit("expired"), undefined, deviceError);
const scopes = ref<string[]>([]);
const visible = computed(() => visibleScopes(scopes.value));
const chosen = ref(emptyResources());
const label = ref("");
const password = ref("");
const days = ref(30);
const key = ref("");
const suffix = ref("");
const summary = computed(() => permissions(props.current ?? { scopes: scopes.value, resources: constrain(scopes.value, chosen.value) }));
function applyTemplate(event: Event) {
  const select = event.target as HTMLSelectElement;
  const entry = templates[select.selectedIndex - 1];
  if (!entry) return;
  chosen.value = emptyResources();
  scopes.value = [...entry.scopes];
  select.selectedIndex = 0;
}
const copyStatus = ref("");
const title = computed(() => key.value ? "保存个人密钥" : props.current ? "轮换密钥" : "添加设备");
let timeout: number | undefined;
watch(scopes, value => { chosen.value = constrain(value, chosen.value); });
function clear() {
  cancel();
  window.clearTimeout(timeout);
  password.value = key.value = suffix.value = copyStatus.value = "";
}
function close() {
  clear();
  emit("close");
}
onMounted(() => window.addEventListener("pagehide", close));
onBeforeUnmount(() => { window.removeEventListener("pagehide", close); clear(); });
async function copy() {
  try {
    await navigator.clipboard.writeText(key.value);
    copyStatus.value = "已复制。粘贴后请清空剪贴板。";
  } catch {
    copyStatus.value = "浏览器未允许复制，请手动选择密钥。";
  }
}
function submit() {
  if (loading.value || key.value) return;
  const target = props.current;
  const resources = constrain(scopes.value, chosen.value);
  if (!target) {
    error.value = explainSelection(scopes.value, resources);
    if (error.value) return;
  }
  const proof = { commandId: commandId(), password: password.value };
  password.value = "";
  void run(signal => target
    ? api.identityRotateDevice({ id: target.id }, { ...proof, expectedRevision: target.revision }, { signal })
    : api.identityIssueDevice({ ...proof, label: label.value.trim(), days: days.value, scopes: scopes.value, resources }, { signal }),
    result => {
      suffix.value = result.id.slice(-6);
      key.value = result.key;
      timeout = window.setTimeout(close, 120_000);
    });
}
</script>
<template>
  <DialogPanel :key="title" :title="title" :busy="loading" @close="close">
    <div v-if="key" class="secret">
      <strong>设备 {{ current?.label ?? label.trim() }} ···{{ suffix }}</strong>
      <p>密钥只显示这一次，2 分钟后自动关闭。请保存到可信的设备，勿将密钥提供给插件。</p>
      <textarea aria-label="个人密钥" :value="key" readonly rows="4" autocomplete="off" spellcheck="false" autocapitalize="off" />
      <p v-if="copyStatus" role="status">{{ copyStatus }}</p>
      <div class="actions">
        <button class="secondary" @click="copy">复制密钥</button>
        <button class="primary" @click="close">已保存，关闭</button>
      </div>
    </div>
    <form v-else :inert="loading" @submit.prevent="submit" @input="error=''">
      <p v-if="current">轮换后，{{ current.label }} ···{{ current.suffix }} 的原密钥及全部子授权立即失效。新密钥沿用原权限，仍在 {{ formatTime(current.expiresAt) }} 到期。</p>
      <template v-else>
        <div class="names">
          <label>设备名称<input v-model="label" maxlength="60" required placeholder="例如，笔记本电脑" autocomplete="off" /></label>
          <label>有效天数<input v-model.number="days" type="number" min="1" max="90" required /></label>
        </div>
        <fieldset>
          <legend>设备权限</legend>
          <label>按用途选择权限
            <select @change="applyTemplate" aria-describedby="template-note">
              <option value="">手动勾选或选择常见用途</option>
              <option v-for="item in templates" :key="item.name">{{ item.name }}</option>
            </select>
          </label>
          <p id="template-note" class="muted">选择用途会重置下方勾选。仍需指定资源，新建权限另选。</p>
          <div class="checks">
            <label v-for="(name, scope) in capabilities" :key="scope">
              <input v-model="scopes" type="checkbox" :value="scope" />{{ name }}
            </label>
          </div>
        </fieldset>
        <ResourceSelector v-if="visible.posts" v-model="chosen.boards" kind="boards" @expired="emit('expired')" />
        <label v-if="visible.writePosts"><input v-model="chosen.createPosts" type="checkbox" />允许在选定的版块新建普通帖</label>
        <template v-if="visible.files">
          <p class="muted">文档范围只覆盖当前版本，直接访问原件需要单独选择。</p>
          <ResourceSelector v-model="chosen.documents" kind="documents" @expired="emit('expired')" />
          <ResourceSelector v-model="chosen.files" kind="files" @expired="emit('expired')" />
          <div v-if="visible.writeFiles" class="checks">
            <label><input v-model="chosen.createDocuments" type="checkbox" />允许新建文档</label>
            <label><input v-model="chosen.createFiles" type="checkbox" />允许新增独立原件</label>
          </div>
        </template>
      </template>
      <div v-if="summary.length" class="summary">
        <strong>{{ current ? "继续保留的权限" : "本次授权" }}</strong>
        <p>{{ summary.join("、") }}</p>
      </div>
      <label>当前密码<input v-model="password" type="password" autocomplete="current-password" required /></label>
      <p v-if="error" class="notice" role="alert">{{ error }}</p>
      <div class="actions">
        <button class="secondary" type="button" :disabled="loading" @click="close">取消</button>
        <button class="primary" :disabled="loading">{{ loading ? "正在验证…" : current ? "确认轮换" : "签发密钥" }}</button>
      </div>
    </form>
  </DialogPanel>
</template>
<style scoped>
.secret, form { display: grid; gap: 1rem; min-width: 0; grid-template-columns: minmax(0, 1fr); overflow-wrap: anywhere }
.summary { background: var(--pale); color: var(--brand); padding: .8rem 1rem; border-radius: var(--control-radius) }
.summary p { margin-block: .25rem 0 }
select { width: 100%; min-width: 0 }
#template-note { margin: .5rem 0; font-size: .91rem }
.secret textarea { font-family: ui-monospace, monospace; word-break: break-all; min-height: 8rem }
.names, .checks { display: grid; gap: .25rem 1rem; grid-template-columns: repeat(auto-fit,minmax(min(100%,14rem),1fr)) }
form :deep(fieldset) { margin: 0; border: 1px solid var(--line); border-radius: var(--control-radius); min-width: 0; padding: .4rem .85rem }
form :deep(legend) { font-weight: 650; padding-inline: .32rem }
form :deep(label) { display: grid; gap: .45rem; min-width: 0 }
form :deep(label:has(input[type=checkbox])) { display: flex; align-items: center; min-height: 44px; cursor: pointer; line-height: 1.5 }
form :deep(input[type=checkbox]) { flex: none; width: 1.12rem; height: 1.12rem; min-height: 0; accent-color: var(--brand) }
.actions { display: flex; flex-wrap: wrap; gap: .6rem; justify-content: flex-end }
</style>
