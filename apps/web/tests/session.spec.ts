import { describe, expect, it, vi } from "vitest";
import { ApiError } from "@campusos/http-client";
import { sessionController } from "../src/app/session";

const user = {
  account: { kind: "user", id: "a", displayName: "Reader" },
  expiresAt: new Date(Date.now() + 60_000).toISOString(),
};

describe("account boundaries", () => {
  it("discards an old session check after another one finishes", async () => {
    let deliver!: (s: typeof user) => void;
    const old = new Promise<typeof user>(ok => { deliver = ok; });
    const fake = {
      identityGetSession: vi.fn().mockReturnValueOnce(old).mockRejectedValueOnce(new ApiError(401, "expired")),
      identitySignIn: vi.fn(),
      identitySignUp: vi.fn(),
      identitySignOut: vi.fn(),
    };
    const controller = sessionController(fake, vi.fn());
    const first = controller.restore();
    await controller.restore();
    deliver(user);
    await first;
    expect(controller.account.value).toBeNull();
    expect(controller.state.value.phase).toBe("guest");
    controller.close();
  });

  it("keeps private data hidden until an uncertain logout is retried", async () => {
    const fake = {
      identityGetSession: vi.fn().mockResolvedValue(user),
      identitySignIn: vi.fn(),
      identitySignUp: vi.fn(),
      identitySignOut: vi.fn().mockRejectedValueOnce(new ApiError(503, "unavailable")).mockResolvedValueOnce(undefined),
    };
    const notify = vi.fn();
    const controller = sessionController(fake, notify);
    await controller.restore();
    expect(controller.account.value).toEqual(user.account);
    const exit = controller.logout();
    expect(controller.account.value).toBeNull();
    await exit;
    await controller.restore();
    expect(controller.state.value.phase).toBe("unavailable");
    expect(fake.identityGetSession).toHaveBeenCalledOnce();
    await controller.logout();
    expect(controller.state.value.phase).toBe("guest");
    expect(notify).toHaveBeenCalledOnce();
    controller.close();
  });
});
