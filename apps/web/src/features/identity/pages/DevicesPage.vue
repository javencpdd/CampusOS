<script setup lang="ts">
import { computed, ref, shallowRef } from "vue";
import type { IdentityDevicesResult } from "@campusos/api-client/web";
import { commandId } from "@campusos/http-client";
import { DialogPanel, formatTime, useRequest } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { deviceError, permissions, type Device } from "../model/devices";
import DeviceEditor from "../components/DeviceEditor.vue";

const props = defineProps<{ generation: number; member: string }>();
const emit = defineEmits<{ expired: [generation: number] }>();
const api = useClient();
const expire = () => emit("expired", props.generation);
const read = useRequest(expire);
const { error, loading, run } = useRequest(expire, undefined, deviceError);
const data = shallowRef<IdentityDevicesResult>();
const active = computed(() => data.value?.items.filter(x => x.active).length ?? 0);
const editor = ref<{ current?: Device }>();
const removal = ref<Device | "all">();
const notice = ref("");
function reload() {
  editor.value = undefined;
  removal.value = undefined;
  data.value = undefined;
  void read.run(signal => api.identityDevices({ signal }), value => { data.value = value; });
}
function confirm(device: Device | "all") {
  error.value = notice.value = "";
  removal.value = device;
}
function revoke() {
  const target = removal.value;
  if (!target || loading.value) return;
  void run(async signal => {
    if (target === "all") await api.identityRevokeDevices({ commandId: commandId() }, { signal });
    else await api.identityRemoveDevice({ id: target.id }, { signal });
  }, () => {
    notice.value = target === "all" ? "已撤销所有设备。" : "设备已撤销。";
    reload();
  });
}
reload();
</script>
<template>
  <section class="devices">
    <RouterLink to="/account/recovery">返回账号安全</RouterLink>
    <header>
      <div>
        <h1>已授权设备</h1>
        <p class="muted">每台设备使用独立密钥。同名设备请核对编号末六位。</p>
      </div>
      <button v-if="data?.enabled" class="primary" :disabled="active >= 10" @click="notice=''; editor={}">添加设备</button>
    </header>
    <p v-if="notice" role="status">{{ notice }}</p>
    <p v-if="read.loading.value" role="status">正在读取设备…</p>
    <div v-else-if="read.error.value" class="panel status">
      <p role="alert">{{ read.error.value }}</p>
      <button class="secondary" @click="reload">重试</button>
    </div>
    <template v-else-if="data">
      <p v-if="!data.enabled" class="off">本站已关闭个人 API。之前签发的密钥已失效。</p>
      <div class="bar">
        <strong>有效设备 {{ active }} / 10</strong>
        <button class="secondary" @click="notice=''; reload()">刷新</button>
      </div>
      <p v-if="!data.items.length" class="panel status">还没有授权记录。使用论坛网页版无需密钥。</p>
      <article v-for="item in data.items" :key="item.id" class="panel">
        <div class="bar">
          <h2>{{ item.label }} <small>···{{ item.suffix }}</small></h2>
          <strong :class="{ muted: !item.active }">{{ item.active ? "使用中" : item.revokedAt ? "已撤销" : "已失效" }}</strong>
        </div>
        <ul><li v-for="label in permissions(item)" :key="label">{{ label }}</li></ul>
        <div class="times muted">
          <span>创建于 {{ formatTime(item.createdAt) }}</span>
          <span>到期于 {{ formatTime(item.expiresAt) }}</span>
          <span v-if="item.rotatedAt">轮换于 {{ formatTime(item.rotatedAt) }}</span>
          <span v-if="item.revokedAt">撤销于 {{ formatTime(item.revokedAt) }}</span>
          <span>{{ item.lastUsedAt ? "上次使用于 " + formatTime(item.lastUsedAt) : "尚未使用" }}</span>
        </div>
        <div v-if="!item.revokedAt" class="actions">
          <button v-if="item.active" class="secondary" @click="notice=''; editor={ current: item }">轮换密钥</button>
          <button class="secondary danger" @click="confirm(item)">撤销设备</button>
        </div>
      </article>
      <div v-if="data.items.some(x => !x.revokedAt)" class="bar">
        <span class="muted">设备遗失或密钥可能泄露时，请立即撤销。</span>
        <button class="secondary danger" @click="confirm('all')">撤销所有设备</button>
      </div>
    </template>
    <details><summary>无法登录设备时如何处理</summary>
      <p>可以在这里撤销设备，也可向站点所有者提供成员编号，请其紧急撤销全部设备。请保管好密码和密钥。</p>
      <p>成员编号 <code>{{ member }}</code></p>
    </details>
    <DeviceEditor v-if="editor" :current="editor.current" @expired="expire" @close="reload" />
    <DialogPanel v-if="removal" title="确认撤销" :busy="loading" @close="removal=undefined">
      <p v-if="removal === 'all'">所有设备的密钥和全部子授权将立即失效，涉及 {{ active }} 台有效设备。</p>
      <template v-else>
        <p><strong>{{ removal.label }} ···{{ removal.suffix }}</strong> 的密钥和全部子授权将立即失效。</p>
        <p class="muted">当前授权　{{ permissions(removal).join("、") }}</p>
      </template>
      <p>重新使用时须签发新密钥。</p>
      <p v-if="error" class="notice" role="alert">{{ error }}</p>
      <div class="actions">
        <button class="secondary" :disabled="loading" @click="removal=undefined">取消</button>
        <button class="secondary danger" :disabled="loading" @click="revoke">确认撤销</button>
      </div>
    </DialogPanel>
  </section>
</template>
<style scoped>
.devices { width: min(100%, 51rem); margin-inline: auto; display: grid; gap: 1rem; overflow-wrap: anywhere; grid-template-columns: minmax(0, 1fr) }
header, .bar, .actions, .times, ul { display: flex; align-items: center; flex-wrap: wrap; gap: .65rem 1rem }
header, .bar { justify-content: space-between }
header p { margin-top: .45rem }
article { padding: clamp(1rem, 3vw, 1.5rem) }
summary { cursor: pointer; color: var(--brand); min-height: 44px }
h2 { font-size: 1.15rem }
small { color: var(--muted); font-weight: 400; white-space: nowrap }
.times, li { font-size: .91rem }
ul { margin-block: 1rem; padding: 0; list-style: none; gap: .45rem }
li, .off, [role=status] { padding: .4rem .7rem; background: var(--pale); color: var(--brand); border-radius: var(--control-radius) }
.off { padding: 1rem }
.actions { margin-top: 1.2rem; justify-content: flex-end }
.danger { color: var(--danger) }
</style>
