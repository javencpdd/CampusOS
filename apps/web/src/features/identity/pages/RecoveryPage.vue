<script setup lang="ts">
import { nextTick, ref, shallowRef } from "vue";
import type { IdentityRecoveryStatusResult } from "@campusos/api-client/web";
import { useRequest } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { recoveryError, verificationCode } from "../model/recovery";

const props = defineProps<{ generation: number }>();
const emit = defineEmits<{ expired: [generation: number] }>();
const api = useClient();
const expire = () => emit("expired", props.generation);
const read = useRequest(expire);
const { run, loading, error } = useRequest(expire, () => {}, recoveryError);
const current = shallowRef<IdentityRecoveryStatusResult>();
const step = ref<"start" | "confirm" | "remove">("start");
const address = ref("");
const password = ref("");
const code = ref("");
const message = ref("");
const firstInput = ref<HTMLInputElement>();

function refresh() {
  current.value = undefined;
  void read.run(signal => api.identityRecoveryStatus({ signal }), value => { current.value = value; });
}
function change(next: typeof step.value, hint = "") {
  step.value = next;
  code.value = password.value = error.value = "";
  message.value = hint;
  void nextTick(() => firstInput.value?.focus());
}
function finish(hint: string) {
  address.value = "";
  change("start", hint);
  refresh();
}
function submit() {
  if (loading.value || !current.value) return;
  const email = address.value.trim();
  if (step.value === "confirm") {
    const token = verificationCode(code.value);
    if (!token || !email) return;
    void run(signal => api.identityConfirmAddress({ address: email, code: token }, { signal }),
      () => finish("找回邮箱已验证。"));
    return;
  }
  const proof = password.value;
  password.value = "";
  if (!proof) return;
  if (step.value === "remove") {
    void run(signal => api.identityRemoveAddress({ password: proof }, { signal }),
      () => finish("已移除找回邮箱，原验证码已失效。"));
    return;
  }
  void run(signal => api.identityVerifyAddress({ address: email, password: proof }, { signal }),
    () => change("confirm", "验证邮件已排队，请查收后粘贴完整验证码。"));
}
refresh();
</script>

<template>
  <section class="security">
    <RouterLink to="/">返回社区</RouterLink>
    <h1>账号安全</h1>
    <RouterLink class="secondary devices" to="/account/devices">已授权设备</RouterLink>
    <p class="muted">忘记密码时，可用已验证的邮箱找回普通账号。</p>
    <p v-if="read.loading.value" role="status">正在读取…</p>
    <div v-else-if="read.error.value" class="panel status">
      <p role="alert">{{ read.error.value }}</p>
      <button class="secondary" @click="refresh">重试</button>
    </div>
    <article v-else-if="current" class="panel">
      <header>
        <div class="shield" aria-hidden="true">
          <svg viewBox="0 0 24 24" width="26" height="26" fill="none" stroke="currentColor" stroke-width="1.7" stroke-linejoin="round">
            <path d="M4 5 12 2l8 3v6q0 7-8 11-8-4-8-11zM8 11l3 3 5-6" />
          </svg>
        </div>
        <div>
          <h2>找回邮箱</h2>
          <p>{{ current.maskedAddress || "尚未绑定" }}</p>
        </div>
        <button v-if="current.maskedAddress && step==='start'" class="remove" :disabled="loading" @click="change('remove')">移除邮箱</button>
      </header>
      <div class="content">
        <p v-if="message" class="success" role="status">{{ message }}</p>
        <p v-if="!current.available && step!=='remove'" class="muted">本站尚未启用邮件服务，暂时无法绑定或更换找回邮箱。你仍可使用账号和密码登录。</p>
        <form v-else @submit.prevent="submit" @input="error=''">
          <template v-if="step==='remove'">
            <h3>确认移除邮箱</h3>
            <p class="muted">移除后无法通过该邮箱找回账号，已发送的验证码将立即失效。</p>
          </template>
          <template v-else>
            <h3>{{ step==='confirm' ? "验证邮箱" : current.maskedAddress ? "更换找回邮箱" : "绑定找回邮箱" }}</h3>
            <p v-if="current.maskedAddress" class="muted">新邮箱验证成功前，原绑定仍有效。</p>
            <div class="field">
              <label for="contact-address">邮箱地址</label>
              <input id="contact-address" v-model="address" type="email" autocomplete="email" :disabled="loading" required
                maxlength="254" autocapitalize="none" spellcheck="false" placeholder="输入本人可用的邮箱" />
            </div>
          </template>
          <div v-if="step==='confirm'" class="field">
            <label for="verify-code">邮件验证码</label>
            <input id="verify-code" ref="firstInput" v-model="code" type="password" maxlength="96" :disabled="loading" required
              autocomplete="one-time-code" placeholder="粘贴完整验证码" aria-describedby="lifetime" />
            <small id="lifetime" class="muted">请在 15 分钟内完成验证，请勿转发。</small>
          </div>
          <div v-else class="field">
            <label for="current-password">当前密码</label>
            <input id="current-password" ref="firstInput" v-model="password" type="password" autocomplete="current-password"
              :disabled="loading" required placeholder="输入当前账号密码" />
          </div>
          <p v-if="error" class="notice" role="alert">{{ error }}</p>
          <div class="actions">
            <button class="primary" :class="{ danger: step==='remove' }" :disabled="loading || (step==='confirm' ? !verificationCode(code) : !password)">
              {{ loading ? "正在提交…" : step==="confirm" ? "确认验证" : step==="remove" ? "确认移除" : "发送验证邮件" }}
            </button>
            <button type="button" class="secondary" :disabled="loading" @click="change(step==='start' ? 'confirm' : 'start')">
              {{ step==="start" ? "已有验证码" : "返回" }}
            </button>
          </div>
        </form>
      </div>
    </article>
  </section>
</template>

<style scoped>
.devices { margin: .75rem 0 1.125rem }
.security { width: min(100%, 640px); margin: auto }
h1 { margin: 1rem 0 .35rem }
article { margin-top: 1.65rem; overflow: hidden }
header { background: var(--pale); color: var(--brand); display: flex; align-items: center; flex-wrap: wrap; gap: 1rem; padding: 1.45rem 1.8rem }
header > div:not(.shield) { min-width: 0; flex: 1 1 10rem }
.shield { display: grid; place-items: center; background: var(--paper); border-radius: var(--panel-radius); width: 50px; height: 50px }
header p { font-size: .95rem; margin-top: .2rem }
h2, h3 { font-size: 1.18rem }
.remove { padding: .5rem; margin-left: auto; background: transparent; color: var(--danger); font-weight: 600 }
.content { padding: clamp(1rem, 4vw, 2rem) }
.success { margin-bottom: 1rem; background: var(--pale); color: var(--brand); border-radius: .6rem; padding: .8rem 1rem }
form .muted { margin-top: .35rem; font-size: .92rem }
.actions { display: flex; gap: .75rem; margin-top: 1.5rem; flex-wrap: wrap }
button.danger { background: var(--danger) }
@media(max-width: 480px) {
  header { padding: 1rem; gap: .75rem }
  .actions button { flex: 1 }
}
</style>
