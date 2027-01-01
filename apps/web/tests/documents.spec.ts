import { describe, expect, it, vi } from "vitest";
import { commands, describe as describeDocument, initialTitle } from "../src/features/documents/model/documents";
import { ApiError } from "@campusos/http-client";

describe("document commands", () => {
  it("uses the original name without its final extension and counts Unicode characters", () => {
    expect(initialTitle("课程.2026.pdf")).toBe("课程.2026");
    expect(initialTitle("🐦".repeat(101) + ".txt")).toBe("🐦".repeat(100));
  });

  it("only forwards storage ID and revision, retaining the same key until the intent changes", async () => {
    const api = {
      documentsCreate: vi.fn(), documentsRename: vi.fn(), documentsReplace: vi.fn(),
      documentsSelect: vi.fn(), documentsRemove: vi.fn(), documentsPurge: vi.fn(), documentsTrash: vi.fn(),
    };
    const issue = commands(api);
    const signal = new AbortController().signal;
    const file = { id: "asset", revision: 2, name: "private.txt", references: 13 };
    const create = { type: "create", title: "  复习  ", file } as const;
    await issue(create, signal);
    await issue(create, signal);
    await issue({ ...create, title: "复习二" }, signal);
    const calls = api.documentsCreate.mock.calls;
    expect(calls[0][0]).toEqual({ commandId: expect.any(String), title: "复习", file: { id: "asset", revision: 2 } });
    expect(calls[0]).toEqual(calls[1]);
    expect(calls[2][0].commandId).not.toBe(calls[0][0].commandId);
    expect(calls[0][1].signal).toBe(signal);
  });

  it("separates duplicate references from a stale head", () => {
    expect(describeDocument(new ApiError(409, "document_duplicate_file"))).toContain("版本记录");
    expect(describeDocument(new ApiError(409, "conflict"))).toContain("刷新");
  });
});
