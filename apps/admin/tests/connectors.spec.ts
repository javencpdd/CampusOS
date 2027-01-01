import { describe, expect, it } from "vitest";
import { approved, channelValid, hooks, machines, selection } from "../src/features/connectors/model/directory";
import { attemptReason, deliveryStatus } from "../src/features/connectors/model/history";

const release = { id: "book", name: "校历", revision: 2, enabled: true, audience: "public" };
const user = { id: "a", label: "登记服务", digest: "a1" };
const scope = {
  id: "grant", revision: 1, protocol: "mcp", current: true, channel: "", enabled: true, machineId: user.id,
  machineDigest: user.digest, collection: release, allowRead: true, changedAt: "2026-01-01T00:00:00Z",
};
const directory = { collections: [release], machines: [user], bindings: [scope] };

describe("受管连接", () => {
  it("按协议分开原文权限，变更集合或服务需重新选择", () => {
    const [mcp, message] = machines(directory);
    expect(selection(mcp, [release]).allowRead).toBe(true);
    expect(selection(message, [release]).allowRead).toBe(false);
    expect(selection(mcp, [{ ...release, revision: 3 }])).toEqual({ collectionId: "", channel: "", allowRead: false });
    expect(selection({ ...mcp, digest: "new" }, [release]).allowRead).toBe(false);
  });
  it("保留已移出目录的记录用于停用，禁止继承权限", () => {
    const [removed] = machines({ ...directory, machines: [] });
    expect(removed.permission?.id).toBe(scope.id);
    expect(approved(removed, [release])).toBeUndefined();
    const [old] = hooks({ endpoints: [], collections: [], subscriptions: [{
      ...scope, endpointDigest: "old", endpointId: "endpoint", idempotent: true,
    }] });
    expect(old.permission?.id).toBe(scope.id);
    expect(approved(old, [release])).toBeUndefined();
  });
  it("拒绝不符合通道合同的输入", () => {
    expect(channelValid("room.a_1-C")).toBe(true);
    for (const v of ["", "房间", "hello world", "room/2", "x".repeat(65)]) expect(channelValid(v)).toBe(false);
  });
  it("按外部记录区分未知与核对结论", () => {
    expect(deliveryStatus({ state: "unknown", resolution: "" })).toBe("待核对");
    expect(deliveryStatus({ state: "unknown", resolution: "processed" })).toBe("已核对 · 对方已处理");
    expect(deliveryStatus({ state: "unknown", resolution: "absent" })).toBe("已核对 · 对方未处理");
    expect(attemptReason("unexpected private message")).toBe("");
  });
});
