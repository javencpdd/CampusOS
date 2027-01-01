import { expect, it } from "vitest";
import { passwordError } from "@campusos/session";
import { verificationCode, recoveryError } from "../src/features/identity/model/recovery";

it("保留验证码大小写和完整长度，支持粘贴时带换行", () => {
  const code = "aA-_" + "x".repeat(39);
  expect(verificationCode(code + "\n")).toBe(code);
  for (const invalid of [code + "x", code.slice(1), code.replace("A", " "), ""]) expect(verificationCode(invalid)).toBe("");
});

it("沿用注册的密码长度与确认规则，不回显服务错误", () => {
  const valid = "密".repeat(24);
  expect(passwordError(valid, valid)).toBe("");
  expect(passwordError(valid + "密", "")).toContain("72");
  expect(passwordError(valid, "other")).toContain("不一致");
  expect(recoveryError(new Error("private detail"))).not.toContain("private");
});
