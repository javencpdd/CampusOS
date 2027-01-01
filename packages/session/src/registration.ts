import type { IdentitySignUpInput } from "@campusos/api-client/web";

export function registrationError(values: IdentitySignUpInput, confirmation: string) {
  if (!/^[a-z0-9][a-z0-9_.@+-]{2,119}$/i.test(values.login.trim())) {
    return "账号须为 3 至 120 位，以英文字母或数字开头，可以使用 _ . @ + -。";
  }
  const name = values.displayName.trim();
  if (!name || Array.from(name).length > 80) return "请填写 1 至 80 个字符的昵称。";
  return passwordError(values.password, confirmation);
}

export function passwordError(password: string, confirmation: string) {
  if (!password.trim() || Array.from(password).length < 12) return "密码至少需要 12 个字符。";
  if (new TextEncoder().encode(password).length > 72) return "密码超过 72 字节，请缩短后再试。";
  if (password !== confirmation) return "两次输入的密码不一致。";
  return "";
}
