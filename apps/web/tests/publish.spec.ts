import { describe, expect, it, vi } from "vitest";
import { createDraft } from "../src/features/community/model/draft";
import { publisher } from "../src/features/community/model/publish";
import { listReader } from "../src/features/community/model/list";
import type { Page } from "../src/features/community/api";
import { ApiError } from "@campusos/http-client";

describe("community writes and pagination", () => {
  it("keeps a draft only for the active account and retries with one ID", () => {
    const draft = createDraft();
    draft.select("a");
    draft.data.title = " 标题 ";
    const first = draft.prepare();
    draft.select("a");
    expect(draft.prepare()).toEqual(first);
    draft.data.body = "changed";
    expect(draft.prepare().commandId).not.toBe(first.commandId);
    draft.select("b");
    expect(draft.data.title).toBe("");
    expect(draft.data.attempted).toBeUndefined();
    draft.data.title = "other";
    draft.select("");
    expect(draft.data.title).toBe("");
  });

  it("ignores double submit and a result arriving after a session change", async () => {
    const draft = createDraft();
    let done!: (value: { id: string; revision: number }) => void;
    const promise = new Promise<{ id: string; revision: number }>(ok => { done = ok; });
    const send = vi.fn(() => promise);
    const open = vi.fn();
    const writer = publisher(draft, send, open, vi.fn());
    const pending = writer.submit();
    await writer.submit();
    expect(send).toHaveBeenCalledTimes(1);
    writer.close();
    draft.select("next");
    draft.data.body = "新的草稿";
    done({ id: "receipt", revision: 1 });
    await pending;
    expect(open).not.toHaveBeenCalled();
    expect(draft.data.body).toBe("新的草稿");
  });

  it("retains content during ambiguous failure, clears on verified success", async () => {
    const draft = createDraft();
    const send = vi.fn().mockRejectedValueOnce(new ApiError(0, "timeout"))
      .mockResolvedValueOnce({ id: "receipt", revision: 1 });
    draft.data.title = "活动";
    const open = vi.fn();
    const writer = publisher(draft, send, open, vi.fn());
    await writer.submit();
    expect(draft.data.title).toBe("活动");
    await writer.submit();
    expect(send.mock.calls[0][0]).toEqual(send.mock.calls[1][0]);
    expect(open).toHaveBeenCalledWith("receipt");
    expect(draft.data.title).toBe("");
  });

  it("ignores an old board response even when transport ignores cancellation", async () => {
    let done!: (page: Page) => void;
    const promise = new Promise<Page>(ok => { done = ok; });
    const reader = listReader({
      boards: async () => [], page: vi.fn().mockReturnValueOnce(promise).mockResolvedValueOnce({ items: [] }),
    }, vi.fn());
    const old = reader.load({ scope: "mine" });
    await reader.load({});
    done({ items: [], nextCursor: "old" });
    await old;
    expect(reader.state.value).toEqual({ phase: "ready", boards: [], page: { items: [] } });
  });
});
