import { computed, shallowRef } from "vue";
import { ApiError } from "@campusos/http-client";
import type { IdentityGetSessionResult, IdentitySignInInput, IdentitySignUpInput } from "@campusos/api-client/web";
import type { createAPI } from "@campusos/api-client/web";

type Session = IdentityGetSessionResult;
type API = ReturnType<typeof createAPI>;
type Actions = Pick<API, "identitySignIn" | "identityGetSession" | "identitySignOut"> & Partial<Pick<API, "identitySignUp">>;
type Audience = "user" | "admin";
type State =
  | { phase: "checking" | "signing-in" | "signing-out" }
  | { phase: "guest"; reason: string }
  | { phase: "unavailable"; retry: "restore" | "logout"; requestId: string }
  | { phase: "active"; session: Session; generation: number };

export function createSession(audience: Audience, actions: Actions, notify: () => void) {
  const state = shallowRef<State>({ phase: "checking" });
  const account = computed(() => state.value.phase === "active" ? state.value.session.account : null);
  let generation = 0;
  let pending: AbortController | undefined;
  let expires: ReturnType<typeof setTimeout> | undefined;
  let closed = false;

  function reset(next: State) {
    generation++;
    clearTimeout(expires);
    pending?.abort();
    pending = undefined;
    state.value = next;
    return generation;
  }

  function activate(session: Session, own: number) {
    if (closed || generation !== own) return;
    const lifetime = Date.parse(session.expiresAt) - Date.now();
    if (!Number.isFinite(lifetime) || lifetime <= 0 || session.account.kind !== audience) {
      reset({ phase: "guest", reason: "登录已过期，请重新登录。" });
      return;
    }
    state.value = { phase: "active", session, generation: own };
    expires = setTimeout(() => expire(own), lifetime);
  }

  function expire(own: number) {
    if (!closed && own === generation) {
      reset({ phase: "guest", reason: "登录已过期，请重新登录。" });
    }
  }

  function failure(err: unknown, retry: "restore" | "logout") {
    reset({ phase: "unavailable", retry, requestId: err instanceof ApiError ? err.requestId : "" });
  }

  async function restore() {
    if (closed || mutating() || (state.value.phase === "unavailable" && state.value.retry === "logout")) return;
    const own = reset({ phase: "checking" });
    pending = new AbortController();
    try {
      activate(await actions.identityGetSession({ signal: pending.signal }), own);
    } catch (err) {
      if (generation !== own || closed) return;
      if (err instanceof ApiError && err.status === 401) {
        reset({ phase: "guest", reason: "" });
      } else failure(err, "restore");
    }
  }

  async function signIn(input: IdentitySignInInput | IdentitySignUpInput) {
    if (closed || state.value.phase !== "guest") return;
    const own = reset({ phase: "signing-in" });
    try {
      if ("displayName" in input && (!actions.identitySignUp || audience !== "user")) {
        throw new ApiError(403, "registration_unavailable");
      }
      const session = "displayName" in input ? await actions.identitySignUp!(input) : await actions.identitySignIn(input);
      if (own !== generation || closed) return;
      activate(session, own);
      notify();
    } catch (err) {
      if (generation !== own || closed) return;
      const status = err instanceof ApiError ? err.status : 0;
      const verifyingEmail = "address" in input && !!input.address;
      const reason = status === 401 ? "账号或密码不正确，请重试。"
        : status === 429 ? "请求较多，请稍后重试。"
        : status === 409 ? (verifyingEmail ? "账号或邮箱已被使用，请登录或更换后重试。" : "这个账号已经注册，请登录或更换账号。")
        : status === 403 ? "当前不允许此操作。"
        : status === 400 && verifyingEmail ? "请核对账号信息和邮箱验证码。验证码过期时请重新发送。"
        : status === 400 || status === 413 ? "请检查填写的内容和长度。"
        : "displayName" in input ? "注册结果尚未确认，请先尝试用新账号登录。"
        : "暂时无法登录，请检查连接后重试。";
      reset({ phase: "guest", reason });
    }
  }

  async function logout() {
    if (closed || mutating()) return;
    const own = reset({ phase: "signing-out" });
    try {
      await actions.identitySignOut();
      if (own !== generation || closed) return;
      reset({ phase: "guest", reason: "" });
      notify();
    } catch (err) {
      if (own === generation && !closed) failure(err, "logout");
    }
  }

  function mutating() {
    return state.value.phase === "signing-in" || state.value.phase === "signing-out";
  }

  function suspend() {
    if (!mutating() && state.value.phase !== "unavailable") reset({ phase: "checking" });
  }

  function close() {
    closed = true;
    reset({ phase: "checking" });
  }

  return { state, account, signIn, logout, restore, suspend, expire, close };
}

// The module never stores an account. Each mounted app owns its requests,
// expiry timer and cross-tab channel, including the fallback storage key.
export function observeSession(audience: Audience, actions: Actions, onRemoteChange: () => void) {
  const storageKey = "campusos-" + audience + "-session-change";
  const channel = typeof BroadcastChannel !== "undefined" ? new BroadcastChannel("campusos-" + audience + "-session") : null;
  const session = createSession(audience, actions, () => {
    channel?.postMessage("changed");
    if (!channel) {
      try { localStorage.setItem(storageKey, String(Date.now())); } catch { /* Private mode */ }
    }
  });
  function changed() {
    if (document.visibilityState === "hidden") session.suspend();
    else void session.restore();
  }
  function remoteChange() {
    onRemoteChange();
    changed();
  }
  function storage(event: StorageEvent) {
    if (event.key === storageKey) remoteChange();
  }
  function show(event: PageTransitionEvent) {
    if (event.persisted) changed();
  }
  if (channel) channel.onmessage = remoteChange;
  window.addEventListener("storage", storage);
  window.addEventListener("pagehide", session.suspend);
  window.addEventListener("pageshow", show);
  document.addEventListener("visibilitychange", changed);
  const dispose = () => {
    window.removeEventListener("storage", storage);
    window.removeEventListener("pagehide", session.suspend);
    window.removeEventListener("pageshow", show);
    document.removeEventListener("visibilitychange", changed);
    channel?.close();
    session.close();
  };
  return { ...session, dispose };
}

export { passwordError, registrationError } from "./registration";
