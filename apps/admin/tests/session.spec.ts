import { describe, expect, it, vi } from "vitest";
import { createSession } from "@campusos/session";
import { adminOnly } from "../src/app/client";
import { commandForForm } from "../src/shared/resources";
import { matchingBinding } from "../src/features/identity/model/grants";
import { searchCatalog } from "../src/features/architecture/model/catalog";

describe("admin boundaries", () => {
  it("only permits admin operations", () => {
    const transport = vi.fn();
    const call = adminOnly(transport);
    expect(() => call({ method: "GET", url: "/api/session" })).toThrow();
    expect(transport).not.toHaveBeenCalled();
  });
  it("does not accept the wrong session type", async () => {
    const controller = createSession("admin", {
      identityGetSession: vi.fn().mockResolvedValue({ account: { kind: "user" }, expiresAt: new Date(Date.now() + 60000) }),
      identitySignIn: vi.fn(), identitySignOut: vi.fn(),
    }, vi.fn());
    await controller.restore();
    expect(controller.account.value).toBeNull();
    controller.close();
  });
  it("keeps retry keys unique across intents", () => {
    const key = commandForForm();
    const first = key({ name: "A" });
    expect(key({ name: "A" })).toBe(first);
    expect(key({ name: "B" })).not.toBe(first);
    expect(key({ name: "A" })).not.toBe(first);
  });
  it("resolves an inactive record only for the exact role, principal and board", () => {
    const input = [{ login: "reader", id: "a", boardId: "b", role: "moderator", displayName: "昵称", active: false, revision: 3 }];
    expect(matchingBinding(input, "moderator", " READER ", "b")?.revision).toBe(3);
    expect(matchingBinding(input, "reviewer", "reader", "b")).toBeUndefined();
    expect(matchingBinding(input, "moderator", "reader", "c")).toBeUndefined();
  });
  it("finds columns only within a selected schema", () => {
    expect(searchCatalog("identity", "board_id").map(t => t.name)).toEqual(["role_bindings"]);
    expect(searchCatalog("community", "身份账号")).toHaveLength(0);
  });
});
