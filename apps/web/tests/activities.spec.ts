import { describe, expect, it } from "vitest";
import { createActivities } from "../src/features/activities/model/drafts";
import { token as aid, status } from "../src/features/mutualaid/model/request";
import { amount, toFen, token as market } from "../src/features/secondhand/model/listing";

describe("校园场景", () => {
  it("价格转换精确到分，不接受指数或隐式舍入", () => {
    for (const [text, fen, display] of [
      ["0", 0, "¥0.00"], [" 0.01 ", 1, "¥0.01"], ["12.3", 1230, "¥12.30"],
      ["7.19", 719, "¥7.19"], ["1000000.00", 100000000, "¥1000000.00"],
    ] as const) {
      expect(toFen(text)).toBe(fen);
      expect(amount(fen)).toBe(display);
    }
    for (const text of ["", "00", "-1", "1e3", "+3", ".2", "0.001", "2.345", "1000000.01", "1,000", "NaN"]) {
      expect(toFen(text)).toBeUndefined();
    }
  });

  it("独立草稿在更换账号时清除，重试沿用同一命令", () => {
    const forms = createActivities();
    forms.select("one");
    const form = forms.open(market, { price: "1.23" });
    form.draft.fields.title = "物品标题";
    const key = form.draft.command(form.draft.fields).commandId;
    expect(forms.open(aid, { category: "offer" }).draft.fields.title).toBe("");
    forms.select("one");
    const reopened = forms.open(market, { price: "" });
    expect(reopened.draft.fields.price).toEqual("1.23");
    expect(reopened.draft.command(reopened.draft.fields).commandId).toBe(key);
    reopened.forget();
    expect(forms.open(market, { price: "" }).draft.fields.title).toBe("");
    forms.select("two");
    expect(forms.open(aid, { category: "request" }).draft.fields.category).toBe("request");
  });

  it("互助卡片只显示当前成员获准看到的信息", () => {
    const value = { id: "1", category: "request", location: "中庭", state: "in_progress", revision: 2,
      threadRevision: 1, actions: [], joined: false, changedAt: "" };
    expect(status(value).note).toBe("");
    expect(status({ ...value, participant: "同学" }).note).toContain("同学");
    expect(status({ ...value, joined: true }).note).toContain("已参与");
    expect(status({ ...value, state: "resolved" }).archived).toBe(true);
  });
});
