import { expect, it } from "vitest";
import { registrationError } from "../src/features/identity/registration";

it("applies the same Unicode and byte bounds as account validation", () => {
  const input = { login: " user123 ", displayName: "同学", password: "密".repeat(24) };
  expect(registrationError(input, input.password)).toBe("");
  expect(registrationError({ ...input, password: input.password + "密" }, "")).toMatch(/72/);
  expect(registrationError({ ...input, login: "!" }, "")).toMatch(/账号/);
  expect(registrationError({ ...input, displayName: "\t" }, "")).toMatch(/昵称/);
  expect(registrationError(input, "other")).toMatch(/不一致/);
});
