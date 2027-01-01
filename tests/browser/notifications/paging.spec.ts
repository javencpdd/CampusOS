import { strict as assert } from "node:assert";
import { randomUUID } from "node:crypto";
import { test } from "node:test";
import { checkWidth, launch, login, site } from "../helpers.ts";

test("讨论和收件箱翻页、回复定位失败及失效会话", async () => {
  const browser = await launch();
  try {
    const post = site.root + "/threads/" + site.shared;
    const author = await browser.newPage({ viewport: { width: 390, height: 850 } });
    const reader = await browser.newPage();
    author.setDefaultTimeout(8_000);
    await reader.goto(post);
    await login(reader, site.reader);
    for (let i = 1; i <= 21; i++) {
      const result = await reader.request.post(site.root + "/api/threads/" + site.shared + "/replies", {
        data: { commandId: randomUUID(), threadRevision: 1, body: "换书报名 " + i },
      });
      assert.equal(result.status(), 201);
    }
    await author.goto(post);
    await login(author, site.author);
    const button = (name: string) => author.getByRole("button", { name, exact: true });
    await button("更早回复").waitFor();
    assert.equal(await author.getByRole("article", { name: "回复" }).count(), 20);
    await button("更早回复").click();
    await author.getByText("换书报名 1", { exact: true }).waitFor();
    await checkWidth(author);
    await button("最新回复").click();
    await author.getByText("换书报名 21", { exact: true }).waitFor();
    await author.goto(post + "?replyId=" + randomUUID());
    await author.getByText(/内容已不可用/).waitFor();
    await author.getByRole("link", { name: "查看全部回复" }).click();
    await button("更早回复").waitFor();
    for (let attempt = 0; attempt < 40; attempt++) {
      const response = await author.request.get(site.root + "/api/notifications");
      if ((await response.json()).nextCursor) break;
      await new Promise(resolve => setTimeout(resolve, 150));
    }
    await author.goto(site.root + "/notifications");
    await button("更早通知").waitFor();
    assert.equal(await author.getByRole("article").count(), 20);
    await button("更早通知").click();
    await button("最新通知").waitFor();
    assert.equal(await author.getByRole("article").count(), 1);
    await button("标为已读").click();
    await author.getByText("已标为已读").waitFor();
    await checkWidth(author);
    assert.equal((await author.request.delete(site.root + "/api/session")).status(), 204);
    await button("刷新通知").click();
    await author.getByText("登录已过期，请重新登录。").waitFor();
    assert.equal(await author.getByRole("article").count(), 0);
  } finally {
    await browser.close();
  }
});
