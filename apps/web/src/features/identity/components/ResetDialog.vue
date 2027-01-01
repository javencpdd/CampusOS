<script setup lang="ts">
import { nextTick, ref } from "vue";
import { passwordError } from "@campusos/session";
import { DialogPanel, useRequest } from "@campusos/ui";
import { useClient } from "../../../shared/api";
import { recoveryError, verificationCode } from "../model/recovery";

const props = defineProps<{ login: string }>();
const emit = defineEmits<{ close: []; saved: [] }>();
const api = useClient();
const account = ref(props.login);
const code = ref("");
const first = ref("");
const repeat = ref("");
const confirming = ref(false);
const sent = ref(false);
const problem = ref("");
const input = ref<HTMLInputElement>();
const { run, loading, error } = useRequest(() => {}, () => {}, recoveryError);

function change(next: boolean) {
  confirming.value = next;
  code.value = first.value = repeat.value = problem.value = error.value = "";
  void nextTick(() => input.value?.focus());
}
function submit() {
  if (loading.value) return;
  if (!confirming.value) {
    void run(signal => api.identityRecover({ login: account.value.trim() }, { signal }), () => {
      sent.value = true;
      change(true);
    });
    return;
  }
  problem.value = passwordError(first.value, repeat.value);
  if (problem.value) return;
  const params = { code: verificationCode(code.value), password: first.value };
  if (!params.code) return;
  void run(signal => api.identityResetPassword(params, { signal }), () => emit("saved"));
}
</script>

<template>
  <DialogPanel class="reset" :title="confirming ? '重置密码' : '找回普通账号'" :busy="loading" @close="emit('close')">
    <form @submit.prevent="submit" @input="problem=''; error=''">
      <template v-if="!confirming">
        <p class="muted">请填写你的社区账号。验证码仅发送到已验证的找回邮箱。</p>
        <div class="field">
          <label for="recover-login">社区账号</label>
          <input id="recover-login" ref="input" v-model="account" required maxlength="120" autocomplete="username"
            autocapitalize="none" spellcheck="false" :disabled="loading" />
        </div>
      </template>
      <template v-else>
        <p v-if="sent" role="status" class="tip">若该账号有可用的找回邮箱，请查收验证邮件。邮件可能稍有延迟。</p>
        <div class="field">
          <label for="reset-code">邮件验证码</label>
          <input id="reset-code" ref="input" v-model="code" required type="password" maxlength="96" autocomplete="one-time-code"
            aria-describedby="reset-tip" :disabled="loading" placeholder="粘贴完整验证码" />
          <small id="reset-tip" class="muted">15 分钟内有效，请勿转发。</small>
        </div>
        <div class="field">
          <label for="new-password">新密码</label>
          <input id="new-password" v-model="first" type="password" required autocomplete="new-password"
            placeholder="至少 12 个字符，最多 72 字节" :disabled="loading" />
        </div>
        <div class="field">
          <label for="repeat-password">确认新密码</label>
          <input id="repeat-password" v-model="repeat" type="password" required autocomplete="new-password" :disabled="loading" />
        </div>
        <p class="muted footnote">重置后，此账号在所有设备上均需重新登录。</p>
      </template>
      <p v-if="problem || error" class="notice" role="alert">{{ problem || error }}</p>
      <div class="actions">
        <button class="primary" :disabled="loading || (confirming ? !verificationCode(code) || !first || !repeat : !account.trim())">
          {{ loading ? "正在提交…" : confirming ? "确认重置" : "发送找回邮件" }}
        </button>
        <button class="back" type="button" :disabled="loading" @click="sent=false; change(!confirming)">
          {{ confirming ? "返回申请" : "已有验证码" }}
        </button>
      </div>
    </form>
  </DialogPanel>
</template>

<style scoped>
.reset { width: min(440px, 93vw) }
.tip { padding: .7rem; border-radius: var(--control-radius); background: var(--pale); color: var(--brand) }
.footnote { font-size: .9rem; margin-top: .8rem }
.actions { margin-top: 1.4rem; display: grid; gap: .5rem }
.back { background: transparent; color: var(--brand); font-weight: 600; min-height: 40px }
</style>
