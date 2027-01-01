import { describe, expect, it } from "vitest";
import { ApiError } from "@campusos/http-client";
import { canSearchText, currentMode, makeSelection, explain } from "../src/features/knowledge/model/documents";

describe("private document search", () => {
  const choice = { id: "doc", documentRevision: 4, revision: 6, mode: "title" };

  it("only offers full text for supported files", () => {
    expect(canSearchText({ mediaType: "text/plain", size: 262144 })).toBe(true);
    expect(canSearchText({ mediaType: "text/plain", size: 262145 })).toBe(false);
    expect(canSearchText({ mediaType: "application/pdf", size: 1 })).toBe(false);
  });
  it("does not renew selection after a change", () => {
    expect(currentMode(choice, 4)).toBe("title");
    expect(currentMode(choice, 5)).toBe("off");
    expect(currentMode({ ...choice, mode: "unknown" }, 4)).toBe("off");
  });
  it("withdraws the old revision and retries the same intent only", () => {
    const choose = makeSelection();
    const removal = choose(choice, 7, "off");
    expect(removal).toEqual({ commandId: expect.any(String), mode: "off", expectedRevision: 6, documentRevision: 4 });
    expect(choose(choice, 7, "off")).toEqual(removal);
    const changed = choose(choice, 7, "text");
    expect(changed.documentRevision).toBe(7);
    expect(changed.commandId).not.toBe(removal.commandId);
    expect(choose({ ...choice, id: "other" }, 7, "text").commandId).not.toBe(changed.commandId);
  });
  it("offers recovery for capacity and file eligibility", () => {
    expect(explain(new ApiError(409, "document_index_full"))).toContain("32");
    expect(explain(new ApiError(409, "text_index_unavailable"))).toContain("标题");
  });
});
