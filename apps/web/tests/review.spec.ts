import { effectScope } from "vue";
import { describe, expect, it, vi } from "vitest";
import { ApiError } from "@campusos/http-client";
import { commandFor, useRequest } from "@campusos/review-ui";

describe("review form and request ownership", () => {
  it("keeps one retry key per case and revision", () => {
    const command = commandFor();
    const original = command({ id: "a", revision: 1 });
    expect(command({ id: "a", revision: 1 })).toEqual(original);
    expect(command({ id: "a", revision: 2 }).commandId).not.toBe(original.commandId);
    expect(command({ id: "b", revision: 1 }).commandId).not.toBe(original.commandId);
  });
  it("ignores a case response after access was revoked", async () => {
    const scope = effectScope();
    const expired = vi.fn();
    const stale = vi.fn();
    const display = vi.fn();
    const request = scope.run(() => useRequest(expired, stale))!;
    let deliver!: (value: string) => void;
    const old = request.run(() => new Promise<string>(ok => { deliver = ok; }), display);
    await request.run(async () => { throw new ApiError(403, "revoked"); }, display);
    deliver("cached evidence");
    await old;
    expect(display).not.toHaveBeenCalled();
    expect(stale).toHaveBeenCalledOnce();
    expect(request.error.value).toContain("权限");
    await request.run(async () => { throw new ApiError(401, "expired"); }, display);
    expect(expired).toHaveBeenCalledOnce();
    scope.stop();
  });
  it("does not clear the busy state of a newer callback", async () => {
    const scope = effectScope();
    const request = scope.run(() => useRequest(vi.fn()))!;
    let finish!: () => void;
    let pending!: Promise<void>;
    await request.run(async () => 1, () => {
      pending = request.run(() => new Promise<void>(resolve => { finish = resolve; }), vi.fn());
    });
    expect(request.loading.value).toBe(true);
    finish();
    await pending;
    expect(request.loading.value).toBe(false);
    scope.stop();
  });
});
