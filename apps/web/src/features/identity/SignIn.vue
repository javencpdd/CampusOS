<script setup lang="ts">
import { computed, defineAsyncComponent, nextTick, onMounted, onUnmounted, ref, watch } from "vue";
import type { IdentitySignInInput, IdentitySignUpInput } from "@campusos/api-client/web";
import { ApiError } from "@campusos/http-client";
import { useRequest } from "@campusos/ui";
import { HeroArt } from "@campusos/ui-web/shell";
import { useClient } from "../../shared/api";
import { useAppearance } from "../appearance";
import { verificationCode } from "./model/recovery";
import { registrationError } from "./registration";

const { pack, layout } = useAppearance();
const ResetDialog = defineAsyncComponent(() => import("./components/ResetDialog.vue"));
const recovery = ref(false);
const recovering = ref(false);
const resetDone = ref(false);
const props = defineProps<{ pending: boolean; reason: string }>();
const emit = defineEmits<{ signIn: [input: IdentitySignInInput | IdentitySignUpInput] }>();
const login = ref("");
const password = ref("");
const displayName = ref("");
const confirmation = ref("");
const address = ref("");
const code = ref("");
const mailQueued = ref(false);
const emailRequired = ref(false);
const joining = ref(false);
const error = ref("");
const edited = ref(false);
const input = ref<HTMLInputElement>();
const emailInput = ref<HTMLInputElement>();
const availability = ref<"checking" | "open" | "closed" | "failed">("checking");
const client = useClient();
let pendingCheck: AbortController | undefined;
const reason = computed(() => error.value || (!edited.value && props.reason));
const verifyingEmail = computed(() => joining.value && emailRequired.value && availability.value === "open");
const { run: requestCode, loading: sendingCode, error: codeError, cancel: cancelCode } = useRequest(
  () => {}, status => { if (status === 403) void checkRegistration(); }, err => {
    const status = err instanceof ApiError ? err.status : 0;
    if (status === 400) return "请核对邮箱地址。";
    if (status === 429) return "验证码请求过于频繁，请稍后重试。";
    if (status === 403 || status === 503) return "本站暂时无法发送注册邮件，请稍后重试。";
    return "暂时无法确认发送结果，请稍后重试。";
  },
);

async function checkRegistration() {
  pendingCheck?.abort();
  const check = pendingCheck = new AbortController();
  if (!joining.value) availability.value = "checking";
  try {
    const result = await client.identityRegistration({ signal: check.signal });
    if (check.signal.aborted) return;
    if (joining.value && (!result.open || result.emailRequired !== emailRequired.value)) switchForm();
    recovery.value = result.recovery;
    emailRequired.value = result.emailRequired;
    availability.value = result.open ? "open" : "closed";
  } catch {
    if (check.signal.aborted) return;
    if (joining.value) switchForm();
    availability.value = "failed";
  }
}
onMounted(checkRegistration);
onUnmounted(() => pendingCheck?.abort());
// An owner can change registration while a visitor has the form open.
watch(() => props.pending, pending => {
  if (!pending && joining.value) void checkRegistration();
});
async function toggleRegistration() {
  if (!joining.value) await checkRegistration();
  if (!props.pending && availability.value === "open") switchForm();
}

function resetComplete() {
  recovering.value = false;
  password.value = "";
  resetDone.value = true;
  edited.value = true;
  error.value = "";
  void nextTick(() => input.value?.focus());
}
function edit() {
  resetDone.value = false;
  error.value = "";
  edited.value = true;
}
function clearEmailCode() {
  cancelCode();
  code.value = "";
  mailQueued.value = false;
}
function sendCode() {
  if (!verifyingEmail.value || props.pending || sendingCode.value || !emailInput.value?.reportValidity()) return;
  mailQueued.value = false;
  const destination = address.value.trim();
  void requestCode(signal => client.identityRequestRegistrationCode({ address: destination }, { signal }), () => {
    code.value = "";
    mailQueued.value = true;
  });
}
function switchForm() {
  edit();
  clearEmailCode();
  address.value = "";
  joining.value = !joining.value;
  password.value = confirmation.value = "";
  void nextTick(() => input.value?.focus());
}
function submit() {
  if (props.pending || sendingCode.value || (joining.value && availability.value !== "open")) return;
  const values = { login: login.value.trim(), password: password.value };
  const signup: IdentitySignUpInput = { ...values, displayName: displayName.value.trim() };
  if (joining.value) {
    error.value = registrationError(signup, confirmation.value);
    if (error.value) return;
    if (verifyingEmail.value) {
      const token = verificationCode(code.value);
      if (!token) {
        error.value = "请粘贴邮件中的完整验证码。";
        return;
      }
      signup.address = address.value.trim();
      signup.code = token;
    }
  }
  edited.value = false;
  emit("signIn", joining.value ? signup : values);
  password.value = confirmation.value = "";
}
</script>

<template>
  <div class="sign-in">
    <div class="welcome">
      <p class="eyebrow">CAMPUS COMMUNITY</p>
      <h1>校园社区</h1>
      <p>分享日常，遇见同校的朋友。</p>
      <HeroArt :scene="layout.hero" :artwork="pack?.artwork" />
    </div>
    <form class="login" :class="{ signup: joining }" :aria-busy="pending || sendingCode" @input="edit" @submit.prevent="submit">
      <h2>{{ joining ? "创建社区账号" : "登录 CampusOS" }}</h2>
      <p class="muted">{{ joining ? "注册后将自动进入校园社区。" : "使用你的校园社区账号继续访问。" }}</p>
      <div class="field">
        <label for="login">账号</label>
        <input id="login" ref="input" v-model="login" name="username" required maxlength="120"
          autocomplete="username" autocapitalize="none" spellcheck="false" :disabled="pending"
          :placeholder="joining ? '至少 3 位英文字母或数字' : '输入账号'" />
      </div>
      <div v-if="joining" class="field">
        <label for="display-name">昵称</label>
        <input id="display-name" v-model="displayName" autocomplete="nickname" required
          placeholder="你希望同学如何称呼你" :disabled="pending" />
      </div>
      <template v-if="verifyingEmail">
        <div class="field">
          <label for="registration-email">邮箱地址</label>
          <div class="verify-address">
            <input id="registration-email" ref="emailInput" v-model="address" type="email" name="email" autocomplete="email" placeholder="name@example.com"
              maxlength="254" autocapitalize="none" spellcheck="false" :disabled="pending" required
              aria-describedby="registration-email-tip" @input="clearEmailCode" />
            <button type="button" class="secondary" :disabled="pending || sendingCode || !address.trim()" @click="sendCode">
              {{ sendingCode ? "正在发送…" : "发送验证码" }}
            </button>
          </div>
          <small id="registration-email-tip" class="muted">验证通过后，此邮箱可用于找回账号。</small>
        </div>
        <div class="field">
          <label for="registration-code">邮箱验证码</label>
          <input id="registration-code" v-model="code" type="password" maxlength="96" autocomplete="one-time-code"
            :disabled="pending || sendingCode" required placeholder="粘贴完整验证码" aria-describedby="registration-code-tip" />
          <small id="registration-code-tip" class="muted">请在 15 分钟内完成验证，请勿转发。</small>
        </div>
        <p v-if="mailQueued" class="done" role="status">注册验证邮件已排队，请查收邮箱。</p>
        <p v-if="codeError" class="notice" role="alert">{{ codeError }}</p>
      </template>
      <div class="field">
        <div class="password-label">
          <label for="password">密码</label>
          <button v-if="recovery && !joining" type="button" :disabled="pending" @click="password=''; recovering=true">忘记密码</button>
        </div>
        <input id="password" v-model="password" name="password" type="password" required
          :autocomplete="joining ? 'new-password' : 'current-password'" :disabled="pending"
          :placeholder="joining ? '至少 12 个字符，最多 72 字节' : '输入密码'" />
      </div>
      <div v-if="joining" class="field">
        <label for="repeat">确认密码</label>
        <input id="repeat" v-model="confirmation" type="password" autocomplete="new-password"
          placeholder="请再次输入密码" required :disabled="pending" />
      </div>
      <p v-if="resetDone" class="done" role="status">密码已更新，旧登录已失效。请用新密码登录。</p>
      <p v-if="reason" class="notice" role="alert">{{ reason }}</p>
      <button class="primary" type="submit" :disabled="pending || sendingCode || !login.trim() || !password">
        {{ pending ? (joining ? "正在注册…" : "登录中…") : joining ? "注册并登录" : "登录" }}
      </button>
      <p v-if="availability === 'open'" class="choice">
        {{ joining ? "已有账号？" : "还没有账号？" }}
        <button type="button" :disabled="pending" @click="toggleRegistration">{{ joining ? "返回登录" : "注册账号" }}</button>
      </p>
      <div v-else-if="availability === 'closed' || availability === 'failed'" class="registration-status" role="status">
        <div class="status-head">
          <strong>{{ availability === "failed" ? "暂时无法确认注册状态" : emailRequired ? "暂时无法注册" : "本站已暂停注册" }}</strong>
          <button type="button" :disabled="pending" @click="checkRegistration">重新检查</button>
        </div>
        <p v-if="availability === 'closed' && emailRequired">注册需要验证邮箱，邮件服务暂不可用。</p>
        <p v-else>已有账号可正常登录。</p>
      </div>
      <p v-else class="choice" role="status">正在检查注册状态…</p>
    </form>
    <ResetDialog v-if="recovering" :login="login" @close="recovering=false" @saved="resetComplete" />
  </div>
</template>

<style scoped>
.sign-in {
  display: grid;
  grid-template-columns: 1.05fr 1fr;
  overflow: hidden;
  background: var(--paper);
  box-shadow: var(--shadow);
  width: min(100%, 950px);
  border: 1px solid var(--line);
  border-radius: var(--panel-radius);
}
.welcome {
  position: relative;
  isolation: isolate;
  overflow: hidden;
  background: var(--hero);
  min-height: 510px;
  padding: clamp(32px, 5vw, 60px);
  color: var(--ink);
}
.welcome h1 { font-size: clamp(32px, 3.5vw, 46px); margin: 15px 0 8px; font-weight: 720; }
.eyebrow { font-size: 12px; font-weight: 700; letter-spacing: .17em; }
.welcome :is(svg,img) { position: absolute; z-index: -1; inset: auto 0 0; width: 100%; max-height: 62%; object-fit: cover; }
.login { align-self: center; padding: clamp(35px, 5vw, 62px); }
.login h2 { font-size: 27px; margin: 0 0 8px; letter-spacing: -.03em; }
.login > p { font-size: 15px; }
.login > .muted { margin-bottom: 28px; }
.login .primary { width: 100%; margin-top: 26px; min-height: 48px; }
.choice { text-align: center; color: var(--muted); margin-top: 14px; }
.choice button { background: transparent; color: var(--brand); font-weight: 650; padding: 8px 3px; }
.choice button:hover, .status-head button:hover { text-decoration: underline; }
.registration-status { margin-top: 20px; padding: 12px 16px; border-radius: var(--control-radius); background: var(--pale); font-size: 14px; }
.registration-status p { margin-top: 4px; line-height: 1.65; }
.status-head { display: flex; justify-content: space-between; align-items: center; flex-wrap: wrap; gap: .25rem; }
.status-head strong { font-size: 15px; }
.status-head button { background: transparent; color: var(--brand); font-weight: 650; padding: 4px 0; }
.password-label { display: flex; align-items: center; justify-content: space-between; gap: .3rem; flex-wrap: wrap }
.password-label button { background: transparent; color: var(--brand); font-size: .9rem; font-weight: 600; padding: 4px 0 }
.verify-address { display: grid; grid-template-columns: minmax(0, 1fr) auto; gap: .5rem }
.verify-address input { min-width: 0 }
.verify-address button { white-space: nowrap }
.done { margin-top: 1rem; color: var(--brand) }
.signup { padding-block: 34px; }
.signup .field, .signup .primary { margin-top: 14px; }
.signup > .muted { margin-bottom: 14px; }
@media (max-width: 760px) {
  .sign-in { grid-template-columns: 1fr; max-width: 470px; border-radius: var(--panel-radius); }
  .welcome { min-height: 136px; padding: 30px; }
  .welcome h1 { font-size: 25px; margin-top: 9px; }
  .welcome p:last-of-type { display: none; }
  .welcome :is(svg,img) { width: 58%; left: auto; mask-image: linear-gradient(90deg, transparent, #000 24%); }
  .eyebrow { font-size: 10px; letter-spacing: .07em; }
  .login { padding: 28px; }
  .login h2 { font-size: 23px; }
}
@media (max-width: 425px) {
  .verify-address { grid-template-columns: minmax(0, 1fr); }
}
</style>
