<script setup lang="ts">
import { ref, watch } from "vue";
import { DialogPanel, formatBytes, formatTime } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { commandForForm, useMutation, useResource } from "../../../shared/resources";
import LoadNotice from "../../../shared/LoadNotice.vue";
import { limits, settings } from "../model/personal";
import RevokePersonal from "../components/RevokePersonal.vue";

const api = useClient();
const { data, error, loading, reload } = useResource(signal => api.identityPersonalAccess({ signal }));
const { pending, problem, run } = useMutation();
const key = commandForForm();
const form = ref<ReturnType<typeof settings>>();
const emergency = ref(false);
const confirm = ref(false);
const message = ref("");
watch(data, d => { form.value = d && settings(d); });
function refresh(notice = "") {
  emergency.value = confirm.value = false;
  problem.value = "";
  message.value = notice;
  void reload();
}
function save() {
  if (pending.value || !form.value) return;
  if (data.value?.enabled && !form.value.enabled && !confirm.value) {
    confirm.value = true;
    return;
  }
  const payload = { ...form.value, commandId: key(form.value) };
  void run(signal => api.identityConfigurePersonal(payload, { signal }), () => refresh("已更新个人 API 策略。"));
}
</script>
<template>
  <div class="page-title">
    <div><h1>个人 API</h1><p>成员自行授权设备，站点控制开放范围与用量上限。</p></div>
    <button :disabled="loading || pending" @click="refresh()">刷新</button>
  </div>
  <p v-if="message" role="status" class="success">{{ message }}</p>
  <LoadNotice :loading="loading" :error="error" @retry="refresh" />
  <div v-if="data && form" class="access">
    <section class="card">
      <div class="row"><h2>{{ data.enabled ? "已开放" : "已关闭" }}</h2><small>今日统计按 UTC 结算</small></div>
      <dl>
        <div><dt>有效设备</dt><dd>{{ data.activeDevices }}</dd></div>
        <div><dt>今日请求</dt><dd>{{ data.requestsToday }}</dd></div>
        <div><dt>权限或配额拒绝</dt><dd>{{ data.rejectedToday }}</dd></div>
        <div><dt>已分配下载量</dt><dd>{{ formatBytes(data.downloadBytesToday) }}</dd></div>
      </dl>
    </section>
    <section class="card">
      <div class="row"><h2>访问策略</h2><small>上次修改 {{ formatTime(data.changedAt) }}</small></div>
      <form @submit.prevent="save">
        <label class="check"><input v-model="form.enabled" type="checkbox" />开放个人 API</label>
        <p class="muted">每位成员及其单台设备都受以下限制。多个插件共用额度。紧急撤销始终可用。</p>
        <div class="grid">
          <label v-for="[field, title, max] of limits" :key="field">
            {{ title }}
            <input v-model.number="form[field]" type="number" min="1" :max="max" required />
            <small v-if="field === 'dailyBytes'">{{ formatBytes(form.dailyBytes) }}，最大 10 GiB</small>
            <small v-else>1 至 {{ max }}</small>
          </label>
        </div>
        <p v-if="problem && !confirm" role="alert">{{ problem }}</p>
        <div class="actions"><button :disabled="pending" class="primary">保存策略</button></div>
      </form>
    </section>
    <section class="card row">
      <div><h2>风险处置</h2><p class="muted">凭证可能泄露时，按成员编号作废其全部授权。</p></div>
      <button :disabled="pending" @click="emergency=true">紧急撤销</button>
    </section>
    <RevokePersonal v-if="emergency" @close="emergency=false" @saved="refresh('已撤销该成员的全部设备。')" />
    <DialogPanel v-if="confirm" title="关闭个人 API" :busy="pending" @close="confirm=false">
      <p>全站现有的 {{ data.activeDevices }} 台有效设备及其子授权将立即失效。即使重新开放，成员也需要在网页上重新签发密钥。</p>
      <p v-if="problem" role="alert">{{ problem }}</p>
      <div class="actions">
        <button :disabled="pending" @click="confirm=false; form.enabled=true">取消</button>
        <button class="danger" :disabled="pending" @click="save">确认关闭</button>
      </div>
    </DialogPanel>
  </div>
</template>
<style scoped>
.access { display: grid; gap: 1.2rem; grid-template-columns: minmax(0, 1fr) }
section { padding: clamp(1rem, 2vw, 1.6rem) }
h2 { font-size: 1.1rem; margin: 0 }
.row { display: flex; flex-wrap: wrap; align-items: center; justify-content: space-between; gap: .8rem }
form, dialog .actions { margin-top: 1rem }
.grid, dl { display: grid; gap: 1.2rem; grid-template-columns: repeat(auto-fit, minmax(min(100%, 12rem), 1fr)) }
.grid { margin-block: .5rem }
dl { margin-bottom: 0; grid-template-columns: repeat(auto-fit, minmax(min(100%, 9.5rem), 1fr)) }
dt { font-size: .92rem; color: var(--muted) }
dd { margin: .3rem 0 0; font-size: 1.55rem; font-weight: 650; font-variant-numeric: tabular-nums }
label small { font-weight: 400 }
</style>
