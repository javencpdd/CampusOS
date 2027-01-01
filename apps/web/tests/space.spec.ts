import { describe, expect, it } from "vitest";
import { changedLook, normalize, overLimit, palette, resetLook } from "../src/features/space/model/presentation";
import { avatarCandidate, prepare } from "../src/features/space/model/profile";

const profile = { id: "p", revision: 3, members: true, displayName: "林同学", themeId: "", bio: "", hasAvatar: true };
describe("profile visibility and file selection", () => {
  it("resets decoration independently of visibility and text", () => {
    const old = { note: "  晚风  ", hidden: ["bio","note"], interests:"编程", accent:"jade", order:["note","bio","interests"] };
    const reset = normalize(resetLook(old));
    expect(reset.note).toBe("晚风");
    expect(reset.interests).toBe("编程");
    expect(reset.hidden).toEqual(["bio","note"]);
    expect(reset.accent).toBeUndefined();
    expect(reset.order).toBeUndefined();
    expect(changedLook(old,reset)).toBe(true);
    expect(changedLook(old,{ ...old, hidden:["note","bio"], note:"晚风" })).toBe(false);
    expect(overLimit({ note:"人".repeat(161) })).toBe(true);
    expect(palette("__proto__")).toEqual({});
  });
  it("keeps the old avatar without sending private IDs", () => {
    const change = prepare(profile, { bio: "  天文社  ", members: false, themeId: "", picture: "keep" });
    expect(change).toEqual({ avatar: "keep", expectedRevision: 3, members: false, themeId: "", bio: "天文社" });
  });
  it("keeps file names and display data out of changes", () => {
    const picture = { id: "f", revision: 2, size: 50, references: 1, name: "private.png", mediaType: "image/png", createdAt: "2026-11-11" };
    expect(avatarCandidate(picture)).toBe(true);
    expect(avatarCandidate({ ...picture, mediaType: "text/plain" })).toBe(false);
    expect(avatarCandidate({ ...picture, size: 2 ** 21 + 1 })).toBe(false);
    expect(prepare(profile, { bio: "", members: true, themeId: "", picture })).toEqual({
      avatar: "replace", fileId: "f", fileRevision: 2, expectedRevision: 3, bio: "", members: true, themeId: "",
    });
  });
});
