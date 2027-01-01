<script setup lang="ts">
import { computed, ref, watch } from "vue";
import { ApiError } from "@campusos/http-client";
import { DialogPanel, formatTime } from "@campusos/ui";
import { errorMessage, useClient } from "../../../shared/api";
import LoadNotice from "../../../shared/LoadNotice.vue";
import { commandForForm, useMutation, useResource } from "../../../shared/resources";

const api = useClient();
const { data, error, loading, reload } = useResource(signal => api.identityRegistrationSettings({ signal }));
const { pending, problem, run } = useMutation(err =>
  err instanceof ApiError && err.status === 409 ? "注册方式已变更，请刷新后重新选择。" : errorMessage(err));
const key = commandForForm();
const choices = [
  { mode: "email", label: "注册必须验证邮箱", detail: "默认方式。新成员收到验证码并完成验证后，邮箱会自动绑定到账号。" },
  { mode: "open", label: "允许免邮箱注册", detail: "仅需账号、昵称和密码。成员可以在注册后自行绑定找回邮箱。" },
  { mode: "closed", label: "暂停注册", detail: "关闭新成员注册和注册验证码申请，已有账号仍可登录。" },
];
const mail: Record<string, [string, string]> = {
  unconfigured: ["邮件网关未配置", "请先在服务器配置并启动邮件网关，再刷新状态。"],
  stopped: ["邮件投递任务已停用", "请在服务器启用后台投递任务，再刷新状态。"],
  unreachable: ["邮件网关暂不可用", "请检查网关运行状态、地址和凭据，恢复后再刷新。"],
  ready: ["邮件网关可连接", "可在「外部连接 → 验证邮件」查看投递记录。"],
};
const gateway = computed(() => mail[data.value?.mailStatus ?? ""] ?? ["邮件状态未知", "请稍后刷新。"]);
const mode = ref("");
const confirm = ref(false);
const message = ref("");
watch(data, value => { mode.value = value?.mode ?? ""; });
function refresh(notice = "") {
  confirm.value = false;
  problem.value = "";
  message.value = notice;
  void reload();
}
function save() {
  const current = data.value;
  if (pending.value || !current || current.locked || mode.value === current.mode) return;
  if (mode.value === "open" && !confirm.value) {
    confirm.value = true;
    return;
  }
  const change = { mode: mode.value, expectedRevision: current.revision };
  const payload = { ...change, commandId: key(change) };
  void run(signal => api.identityConfigureRegistration(payload, { signal }), () => refresh("已保存注册设置。"));
}
</script>

<template>
  <div class="page-title">
    <div><h1>注册设置</h1><p>管理社区成员的注册方式。已有账号和后台登录不受影响。</p></div>
    <button :disabled="loading || pending" @click="refresh()">刷新状态</button>
  </div>
  <p v-if="message" role="status" class="success">{{ message }}</p>
  <LoadNotice :loading="loading" :error="error" @retry="refresh()" />
  <div v-if="data" class="policy">
    <section class="card status">
      <div>
        <h2>当前状态</h2>
        <p class="tag" :class="{ active: data.open }">{{ data.open ? "注册已开放" : data.mode === "closed" ? "已暂停注册" : "暂时无法注册" }}</p>
      </div>
      <div>
        <strong>{{ gateway[0] }}</strong>
        <p class="muted">{{ gateway[1] }}</p>
        <details v-if="data.mailStatus !== 'ready'">
          <summary>如何启用邮件服务</summary>
          <p>在服务器上配置 CAMPUSOS_MAIL_RELAY 和对应的网关凭据、队列密钥，并将 CAMPUSOS_LOCAL_WORKERS 设为 on。</p>
          <p>启动邮件网关，重启站点服务加载配置。开发站修改 management.env 后运行 docker-dev 的 up 命令。</p>
        </details>
      </div>
    </section>
    <form class="card" @submit.prevent="save" @change="message=''; problem=''">
      <fieldset :disabled="pending || data.locked">
        <legend>注册方式</legend>
        <label v-for="item of choices" :key="item.mode" class="option" :class="{ selected: mode === item.mode }">
          <input v-model="mode" type="radio" name="registration-mode" :value="item.mode" :aria-label="item.label"
            :aria-describedby="'explain-' + item.mode" />
          <span>{{ item.label }}<small :id="'explain-' + item.mode">{{ item.detail }}</small></span>
        </label>
      </fieldset>
      <p v-if="mode === 'email' && data.mailStatus !== 'ready'" class="warning">
        邮件服务就绪前，登录页会提示暂时无法注册。服务恢复后自动开放邮箱验证注册。
      </p>
      <p v-if="data.locked" class="muted">
        服务器已固定注册方式。如需在此修改，请由运维将 CAMPUSOS_REGISTRATION 设为 managed 并重启服务。
      </p>
      <template v-else>
        <p v-if="data.mode === 'email' && mode !== data.mode" class="muted">更改后，尚未使用的注册验证码将失效。</p>
        <p v-if="problem && !confirm" role="alert">{{ problem }}</p>
        <div class="actions">
          <small>上次更新 {{ formatTime(data.changedAt) }}</small>
          <button class="primary" :disabled="pending || mode === data.mode">{{ pending ? "保存中…" : "保存设置" }}</button>
        </div>
      </template>
    </form>
    <DialogPanel v-if="confirm" title="允许免邮箱注册？" :busy="pending" @close="confirm=false">
      <p>保存后，任何访客都可以跳过邮箱验证创建账号，即使邮件服务不可用。</p>
      <p v-if="problem" role="alert">{{ problem }}</p>
      <div class="actions">
        <button :disabled="pending" @click="confirm=false; mode=data.mode">取消</button>
        <button class="danger" :disabled="pending" @click="save">确认免邮箱注册</button>
      </div>
    </DialogPanel>
  </div>
</template>

<style scoped>
.policy { display: grid; grid-template-columns: minmax(0, 1fr); gap: 1.2rem }
.card { padding: clamp(1rem, 2vw, 1.6rem) }
.status { display: flex; align-items: center; flex-wrap: wrap; gap: 1rem 3rem }
.status > div:last-child { flex: 1 1 18rem; min-width: 0 }
details { margin-top: .5rem; font-size: .91rem }
summary { color: var(--brand); cursor: pointer; width: fit-content; font-weight: 600 }
.status p { margin: .35rem 0 0 }
.status .tag { display: inline-block }
fieldset { padding: 0; border: 0; margin: 0; min-width: 0 }
legend, h2 { font-size: 1.1rem; font-weight: 650; padding: 0 }
.option { display: flex; align-items: flex-start; gap: .8rem; margin-top: .8rem; padding: .9rem 1rem; border: 1px solid var(--border); border-radius: var(--control-radius) }
.option:has(:enabled) { cursor: pointer }
.option.selected { border-color: var(--accent); background: var(--wash) }
.option input { width: 18px; min-height: 18px; margin: .18rem 0 0; flex: none; accent-color: var(--accent) }
.option small { margin: .25rem 0 0; font-weight: 400; font-size: .91rem }
.actions small { margin: 0 auto 0 0 }
dialog .actions { margin-top: 1.25rem }
</style>
