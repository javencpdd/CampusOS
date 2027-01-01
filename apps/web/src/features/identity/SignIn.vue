<script setup lang="ts">
import { computed, defineAsyncComponent, nextTick, onMounted, onUnmounted, ref } from "vue";
import type { IdentitySignInInput, IdentitySignUpInput } from "@campusos/api-client/web";
import { useClient } from "../../shared/api";
import { HeroArt } from "@campusos/ui-web/shell";
import { useAppearance } from "../appearance";
const { pack, layout } = useAppearance();
import { registrationError } from "./registration";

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
const joining = ref(false);
const error = ref("");
const edited = ref(false);
const input = ref<HTMLInputElement>();
const availability = ref<"checking" | "open" | "closed" | "failed">("checking");
const client = useClient();
const pendingCheck = new AbortController();
const reason = computed(() => error.value || (!edited.value && props.reason));

async function checkRegistration() {
  availability.value = "checking";
  try {
    const result = await client.identityRegistration({ signal: pendingCheck.signal });
    recovery.value = result.recovery;
    availability.value = result.open ? "open" : "closed";
  } catch {
    if (!pendingCheck.signal.aborted) availability.value = "failed";
  }
}
onMounted(checkRegistration);
onUnmounted(() => pendingCheck.abort());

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
function switchForm() {
  edit();
  joining.value = !joining.value;
  password.value = confirmation.value = "";
  void nextTick(() => input.value?.focus());
}
function submit() {
  if (props.pending) return;
  const values = { login: login.value.trim(), password: password.value };
  const signup = { ...values, displayName: displayName.value.trim() };
  if (joining.value) {
    error.value = registrationError(signup, confirmation.value);
    if (error.value) return;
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
    <form class="login" :class="{ signup: joining }" :aria-busy="pending" @input="edit" @submit.prevent="submit">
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
      <button class="primary" type="submit" :disabled="pending || !login.trim() || !password">
        {{ pending ? (joining ? "正在注册…" : "登录中…") : joining ? "注册并登录" : "登录" }}
      </button>
      <p v-if="availability === 'open'" class="choice">
        {{ joining ? "已有账号？" : "还没有账号？" }}
        <button type="button" :disabled="pending" @click="switchForm">{{ joining ? "返回登录" : "注册账号" }}</button>
      </p>
      <p v-else-if="availability === 'failed'" class="choice">
        <button type="button" :disabled="pending" @click="checkRegistration">重新检查注册是否开放</button>
      </p>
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
.login .muted { margin-bottom: 28px; }
.login .primary { width: 100%; margin-top: 26px; min-height: 48px; }
.choice { text-align: center; color: var(--muted); margin-top: 14px; }
.choice button { background: transparent; color: var(--brand); font-weight: 650; padding: 8px 3px; }
.choice button:hover { text-decoration: underline; }
.password-label { display: flex; align-items: center; justify-content: space-between; gap: .3rem; flex-wrap: wrap }
.password-label button { background: transparent; color: var(--brand); font-size: .9rem; font-weight: 600; padding: 4px 0 }
.done { margin-top: 1rem; color: var(--brand) }
.signup { padding-block: 34px; }
.signup .field, .signup .primary { margin-top: 14px; }
.signup .muted { margin-bottom: 14px; }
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
</style>
