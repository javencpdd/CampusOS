import { spawn } from "node:child_process";
import { once } from "node:events";
import { mkdtemp, rm } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { createInterface } from "node:readline";
import { chromium } from "playwright-core";

// Regular Playwright pages emulate permanent focus. For visibility timing use
// a fresh, dedicated Chrome process with no overrides and a disposable profile.
export async function measureProfile() {
  const directory = await mkdtemp(join(tmpdir(), "campusos-measure-"));
  const chrome = spawn(process.env.CAMPUSOS_BROWSER || chromium.executablePath(), [
    "--user-data-dir=" + directory, "--remote-debugging-port=0", "--remote-debugging-address=127.0.0.1",
    "--no-first-run", "--no-default-browser-check", "--disable-background-networking",
    "--disable-extensions", "--disable-sync", "--window-size=1366,880", "about:blank",
  ], { stdio: ["ignore", "ignore", "pipe"] });
  const done = once(chrome, "close").catch(() => {});
  const timer = setTimeout(() => chrome.kill(), 12_000);
  async function close() {
    clearTimeout(timer);
    chrome.kill();
    await done;
    await rm(directory, { recursive: true, force: true, maxRetries: 4 });
  }
  try {
    const logs = createInterface({ input: chrome.stderr });
    for await (const line of logs) {
      const endpoint = line.match(/DevTools listening on (ws:\/\/127\.0\.0\.1:\d+\/\S+)/);
      if (!endpoint) continue;
      const browser = await chromium.connectOverCDP(endpoint[1], { noDefaults: true, timeout: 8_000 });
      clearTimeout(timer);
      const context = browser.contexts()[0];
      return { context, close: async () => { await browser.close().finally(close); } };
    }
    throw new Error("Measurement browser unavailable");
  } catch (error) {
    await close();
    throw error;
  }
}
