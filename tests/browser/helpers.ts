import { strict as assert } from "node:assert";
import { mkdir } from "node:fs/promises";
import { join } from "node:path";
import { chromium, type Browser, type Page } from "playwright-core";

export interface Person { login: string; password: string; name: string }
export const site = JSON.parse(process.env.CAMPUSOS_BROWSER_DATA ?? "{}") as {
  packages: string[];
  preview: Array<{ state: string; ageBand: string; countBand: string; rule: number; hint: string }>;
  mailbox: string;
  root: string; author: Person; reader: Person; admin: Person; board: string; shared: string; private: string;
};
delete process.env.CAMPUSOS_BROWSER_DATA;
assert.match(site.root, /^http:\/\/127\.0\.0\.1:\d+$/);

export function launch(): Promise<Browser> {
  return chromium.launch({ headless: process.env.CAMPUSOS_HEADED !== "1", executablePath: process.env.CAMPUSOS_BROWSER || undefined });
}

export async function screenshot(page: Page, name: string, fullPage = true) {
  const directory = process.env.CAMPUSOS_SCREENSHOTS;
  if (!directory) return;
  await mkdir(directory, { recursive: true });
  await page.screenshot({ path: join(directory, name + ".png"), fullPage });
}

export async function checkWidth(page: Page) {
  const { clientWidth, scrollWidth } = await page.evaluate(() => ({
    clientWidth: document.documentElement.clientWidth,
    scrollWidth: document.documentElement.scrollWidth,
  }));
  assert.equal(scrollWidth, clientWidth, "horizontal overflow");
}

export async function login(page: Page, person: Person) {
  await page.getByLabel("账号", { exact: true }).fill(person.login);
  await page.getByLabel("密码", { exact: true }).fill(person.password);
  await page.getByLabel("密码", { exact: true }).press("Enter");
  await page.getByRole("button", { name: "退出登录" }).waitFor();
}

export async function logout(page: Page) {
  await page.getByRole("button", { name: "退出登录" }).click();
  await page.getByRole("button", { name: "登录", exact: true }).waitFor({ state: "visible" });
}
