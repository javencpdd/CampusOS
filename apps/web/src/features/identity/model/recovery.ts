import { ApiError } from "@campusos/http-client";

export function verificationCode(text: string) {
  const code = text.trim();
  return /^[a-zA-Z0-9_-]{43}$/.test(code) ? code : "";
}
export function recoveryError(error: unknown) {
  const status = error instanceof ApiError ? error.status : 0;
  if (status === 400) return "邮箱或验证码不正确，或凭证已过期。请核对后重试。";
  if (status === 403) return "请核实当前密码，或刷新确认邮件服务是否可用。";
  if (status === 409) return "该邮箱已绑定其他账号，请使用其他地址。";
  if (status === 429) return "操作过于频繁。请至少等一分钟后再试。";
  return "暂时无法确认结果。请检查邮件或重新登录后核对。";
}
