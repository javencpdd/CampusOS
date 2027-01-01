import { describe, expect, it } from "vitest";
import { heading, target, type Notice } from "../src/features/notifications/model/notice";
import { commandFor } from "@campusos/http-client";

const reply: Notice = { id: "n", kind: "reply", title: "旧书交流", threadId: "t", replyId: "r", read: false, occurredAt: "2026-12-28T12:00:00Z" };

describe("notification routing", () => {
  it("uses only the returned parent and reply when opening a reply", () => {
    expect(target(reply)).toEqual({ name: "thread", params: { id: "t" }, query: { replyId: "r" } });
    expect(heading({ ...reply, kind: "like" })).toContain("回复");
    expect(heading({ ...reply, kind: "like", replyId: undefined })).toContain("帖子");
    expect(target({ ...reply, threadId: undefined })).toBeUndefined();
    expect(target({ ...reply, kind: "unexpected" })).toBeUndefined();
  });
  it("links each current aid update to its thread", () => {
    const item = { ...reply, kind: "aid", replyId: undefined, state: "open" };
    expect(heading(item)).toContain("解除");
    expect(heading({ ...item, state: "in_progress" })).toContain("受理");
    expect(heading({ ...item, state: "resolved" })).toContain("已完成");
    expect(target(item)).toEqual({ name: "thread", params: { id: "t" }, query: { replyId: undefined } });
    expect(target({ ...item, title: undefined })).toBeUndefined();
  });
  it("opens the actor's own records for case results", () => {
    expect(target({ ...reply, kind: "decision" })).toEqual({ name: "my-cases", query: { view: "actions" } });
    expect(target({ ...reply, kind: "report" })).toEqual({ name: "my-cases", query: { view: "reports" } });
  });
  it("distinguishes retry from a new reply with the same text", () => {
    const action = commandFor();
    const input = { threadRevision: 2, body: "再次感谢" };
    const first = action(input);
    expect(action({ ...input })).toEqual(first);
    expect(commandFor()(input).commandId).not.toBe(first.commandId);
  });
});
