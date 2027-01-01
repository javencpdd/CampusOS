import { strict as assert } from "node:assert";
import { randomUUID } from "node:crypto";
import { readFile, readdir } from "node:fs/promises";
import type { APIResponse, Browser, Page } from "playwright-core";
import { sizes, suites, type Style, type Target } from "../../visual/matrix.mts";
import { login, site } from "../helpers.ts";

async function read(response: APIResponse, status = 200) {
  assert.equal(response.status(), status, new URL(response.url()).pathname);
  try { return await response.json(); } finally { await response.dispose(); }
}

export async function styles(target: Target): Promise<Style[]> {
  const dir = new URL(`../../../resources/themes/${target}/`, import.meta.url);
  const ids = suites[target];
  assert.deepEqual((await readdir(dir)).sort(), ids.map(id => id + ".json").sort());
  return Promise.all(ids.map(async id => {
    const pack: Style = JSON.parse(await readFile(new URL(id + ".json", dir), "utf8"));
    assert.equal(pack.id, id);
    assert.equal(pack.target, target);
    return pack;
  }));
}

export async function prepare(browser: Browser, errors: string[]) {
  async function start(role: "admin" | "author" | "reader") {
    const { width, height } = sizes[0];
    const page = await browser.newPage({
      viewport: { width, height }, locale: "zh-CN", timezoneId: "Asia/Shanghai",
      colorScheme: "light", reducedMotion: "reduce",
    });
    page.setDefaultTimeout(8000);
    page.on("pageerror", e => errors.push(e.message));
    page.on("request", r => {
      const url = new URL(r.url());
      if (url.origin !== site.root && !["data:", "blob:"].includes(url.protocol)) errors.push("external resource " + url.origin);
    });
    await page.goto(site.root + (role === "admin" ? "/admin/boards" : "/"));
    await login(page, site[role]);
    return page;
  }
  const admin = await start("admin");
  const author = await start("author");
  for (const name of ["图书与阅读", "运动场", "社团活动", "学术交流"]) {
    await read(await admin.request.post(site.root + "/api/admin/boards", {
      data: { commandId: randomUUID(), name },
    }), 201);
  }
  for (const [title, body] of [
    ["校园气象站招募志愿者", "每周二、四中午在理学楼集合，欢迎对天气和数据记录感兴趣的同学参加。"],
    ["夜跑小队 · 周五从南门出发", "全程三公里，配速随意。第一次参加的同学也欢迎一起来。"],
    ["一起分享本月读过的书", "在评论里写下书名和推荐理由，周六下午图书馆一楼见。"],
    ["摄影社春季外拍，沿着湖畔去找光", "带上相机或手机，周日八点在钟楼下碰面。"],
  ]) {
    await read(await author.request.post(site.root + "/api/threads", {
      data: { commandId: randomUUID(), boardId: site.board, visibility: "members", title, body },
    }), 201);
  }
  const reader = await start("reader");
  const base = site.root + "/api/admin/appearance";
  async function choose(target: Target, themeId: string) {
    const { revision } = await read(await admin.request.get(base));
    await read(await admin.request.put(base + "/default", {
      data: { commandId: randomUUID(), target, themeId, expectedRevision: revision },
    }));
  }
  let revision = 0;
  async function activate(pack: Style): Promise<Page> {
    const { id } = await read(await admin.request.post(base + "/packs", {
      data: { commandId: randomUUID(), pack, baseRevision: 0 },
    }));
    if (pack.target === "personal-space") {
      const ref = await read(await author.request.put(site.root + "/api/space", {
        data: {
          commandId: randomUUID(), expectedRevision: revision, avatar: "keep", themeId: "", members: true,
          bio: "在图书馆读诗，在湖边拍照。这个学期想画一张校园植物地图。",
          presentation: { templateId: id, note: "欢迎来访，一起分享今天遇见的好风景。", interests: "摄影、散步、植物观察" },
        },
      }));
      revision = ref.revision;
      await reader.goto(site.root + "/people/" + ref.id);
      return reader;
    }
    await choose(pack.target, id);
    const page = pack.target === "admin" ? admin : reader;
    await page.goto(site.root + (page === admin ? "/admin/boards" : "/"));
    return page;
  }
  return { activate, resetWeb: () => choose("web", "") };
}
