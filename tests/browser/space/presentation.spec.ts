import { strict as assert } from "node:assert";
import { randomUUID } from "node:crypto";
import { readFile } from "node:fs/promises";
import { test } from "node:test";
import { checkWidth, launch, login, screenshot, site } from "../helpers.ts";

test("独立空间模板、访客预览、区域隐私、重置与停用回退", async () => {
  const browser = await launch();
  try {
    const owner = await browser.newPage({ viewport:{width:1440,height:970} });
    const reader = await browser.newPage({ viewport:{width:1280,height:900}, colorScheme:"light" });
    const page = await browser.newPage({ viewport:{width:1440,height:1000}, colorScheme:"light" });
    const errors: string[] = [];
    for (const p of [owner,page,reader]) {
      p.on("pageerror",e=>errors.push(e.message));
      p.setDefaultTimeout(8_000);
    }
    await owner.goto(site.root+"/admin/");
    await login(owner,site.admin);
    const base=site.root+"/api/admin/appearance";
    async function install(path:string) {
      const pack=JSON.parse(await readFile(new URL("../../../resources/themes/"+path+".json",import.meta.url),"utf8"));
      const result=await owner.request.post(base+"/packs",{data:{pack,commandId:randomUUID(),baseRevision:0}});
      assert.equal(result.status(),200);
      return (await result.json()).id as string;
    }
    const journal=await install("personal-space/space-journal");
    const card=await install("personal-space/space-postcard");
    const web=await install("web/study-night");
    const initial=await (await owner.request.get(base)).json();
    const choose=await owner.request.put(base+"/default",{data:{
      commandId:randomUUID(),themeId:journal,target:"personal-space",expectedRevision:initial.revision,
    }});
    assert.equal(choose.status(),200);
    const button=(name:string)=>page.getByRole("button",{name,exact:true});
    const select=(name:string)=>page.getByRole("combobox",{name,exact:true});
    const view=page.getByRole("region",{name:"当前个人资料"});
    let writes=0;
    page.on("request",r=>{ if (r.method()==="PUT" && r.url()===site.root+"/api/space") writes++; });
    await page.goto(site.root);
    await login(page,site.author);
    await page.getByRole("link",{name:"装扮主页"}).click();
    await view.locator("[data-pack=space-journal]").waitFor();
    assert.equal(await select("空间风格").locator("option").count(),3);
    await select("空间风格").selectOption(card);
    await view.locator("[data-pack=space-postcard]").waitFor();
    await select("主页封面").selectOption("orbit");
    await button("选用紫藤").click();
    await page.getByLabel("主页留言").fill("只留给自己的文字");
    await page.getByLabel("兴趣爱好").fill("电影、骑行、春日写生");
    await page.getByLabel("展示留言").uncheck();
    await button("上移简介").click();
    await button("基本资料").click();
    await page.getByLabel("个人简介",{exact:true}).fill("一起去操场散步");
    await page.getByLabel("个人主题",{exact:true}).selectOption(web);
    await button("访客预览").click();
    await page.getByText(/不会自动公开/).waitFor();
    assert.equal(writes,0);
    assert.equal(await view.getByText("只留给自己的文字").count(),0);
    await view.getByText("一起去操场散步").waitFor();
    assert.equal(await page.locator("html").getAttribute("data-pack"),null);
    await button("返回设置").click();
    await page.getByLabel("向校园成员展示主页").check();
    await button("保存主页").click();
    await page.locator("html[data-pack=study-night][data-mode=dark]").waitFor();
    await view.locator("[data-pack=space-postcard][data-mode=light]").waitFor();
    const path=await page.getByRole("link",{name:"打开成员主页"}).getAttribute("href");
    const visit=site.root+path;
    await reader.goto(visit);
    await login(reader,site.reader);
    const member=reader.getByRole("region",{name:"成员资料"});
    const scoped=member.locator("[data-pack=space-postcard]");
    await scoped.locator("[data-card=postcard]").waitFor();
    assert.equal(await scoped.evaluate(e=>getComputedStyle(e).getPropertyValue("--brand").trim()),"#54376d");
    assert.equal(await reader.locator("html").getAttribute("data-pack"),null);
    assert.equal(await member.getByText("只留给自己的文字").count(),0);
    assert.deepEqual(await member.locator("[data-region]").evaluateAll(ns=>ns.map(n=>n.getAttribute("data-region"))),["bio","interests"]);
    const raw=await (await reader.request.get(site.root+"/api"+path)).text();
    assert.doesNotMatch(raw,/只留给自己的文字|themeId/);
    assert.ok(!raw.includes(web));
    await screenshot(reader,"member-postcard-1280");
    await checkWidth(reader);
    await button("主页装扮").click();
    await screenshot(page,"space-decoration");
    await page.setViewportSize({width:320,height:840});
    await button("查看效果").click();
    await checkWidth(page);
    await screenshot(page,"space-visitor-320");
    await button("返回设置").click();
    await checkWidth(page);
    const disable=await owner.request.post(base+"/changes",{data:{commandId:randomUUID(),themeId:card,expectedRevision:1,action:"disable"}});
    assert.equal(disable.status(),200);
    await reader.reload();
    await member.locator("[data-pack=space-journal]").waitFor();
    await page.reload();
    await button("主页装扮").click();
    await page.getByText(/此风格暂不可用/).waitFor();
    await button("重置装扮").click();
    assert.equal(await page.getByLabel("展示留言").isChecked(),false);
    assert.equal(await page.getByLabel("主页留言").inputValue(),"只留给自己的文字");
    await button("保存主页").click();
    await page.getByText("已保存个人主页").waitFor();
    await reader.reload();
    await member.locator("[data-card=journal]").waitFor();
    await screenshot(reader,"member-journal-1280");
    assert.equal(writes,2);
    assert.deepEqual(errors,[]);
  } finally { await browser.close(); }
});
