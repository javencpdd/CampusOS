import { describe, expect, it, vi } from "vitest";
import { ApiError } from "@campusos/http-client";
import { threadReader } from "../src/features/community/model/thread";
import type { Thread } from "../src/features/community/api";

const example: Thread = {
  kind: "post",
  id: "A", title: "A", body: "private", revision: 1, mine: true, visibility: "owner",
  board: { id: "board", name: "测试" }, createdAt: "", updatedAt: "",
};

describe("thread request ordering", () => {
  it("does not republish a stale result even when the transport ignores abort", async () => {
    let resolve!: (thread: Thread) => void;
    const old = new Promise<Thread>(r => { resolve = r; });
    const reader = threadReader(async id => id === "A" ? old : { ...example, id, body: "new" }, vi.fn());
    const first = reader.load("A");
    await reader.load("B");
    resolve(example);
    await first;
    expect(reader.state.value).toMatchObject({ phase: "ready", thread: { id: "B", body: "new" } });
    reader.clear();
    expect(reader.state.value).toEqual({ phase: "loading" });
  });

  it("ignores late authentication errors from an earlier generation", async () => {
    let reject!: (e: Error) => void;
    const old = new Promise<Thread>((_, failed) => { reject = failed; });
    const expire = vi.fn();
    const reader = threadReader(async () => old, expire);
    const request = reader.load("A");
    reader.clear();
    reject(new ApiError(401, "expired"));
    await request;
    expect(expire).not.toHaveBeenCalled();
  });

  it("does not show a response for a different resource", async () => {
    const reader = threadReader(async () => example, vi.fn());
    await reader.load("B");
    expect(reader.state.value).toEqual({ phase: "error", requestId: "" });
  });
});
