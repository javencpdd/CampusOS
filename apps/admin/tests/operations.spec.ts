import { describe, expect, it } from "vitest";
import { age, backlog, inspection, millis, requests } from "../src/features/operations/model/signals";

const active = { enabled: true, available: true, latest: [], pending: 0 };
const report = { missing: 0, corrupt: 0, quotaDrift: 0, untracked: 0, brokenBindings: 0, pending: 0, examined: 2, checkedAt: "" };
const sample = { operation: "identity.me", samples: 40, p50Us: 2, p95Us: 25, sqlP95Us: 1, sqlCount: 6, clientErrors: 1, serverErrors: 0 };

describe("运维总览", () => {
  it("未配置、不可用、无历史和上次检查均能区分", () => {
    expect(inspection({ ...active, enabled: false, available: false }).text).toBe("未启用原件");
    expect(inspection({ ...active, available: false, latest: [report] }).issue).toBe(true);
    expect(inspection(active).text).toBe("暂无对账记录");
    expect(inspection({ ...active, latest: [report] }).text).toBe("上次核对一致");
    expect(inspection({ ...active, latest: [{ ...report, pending: 1 }] }).issue).toBe(true);
    expect(inspection({ ...active, latest: [{ ...report, brokenBindings: 2, missing: 1 }] }).text).toBe("发现 3 项差异");
  });
  it("重试和死信不重复加入积压", () => {
    const q = { consumer: "knowledge", dead: 3, leased: 1, ready: 4, retried: 2, oldestSeconds: 11 };
    expect(backlog([q, { ...q, oldestSeconds: 65 }])).toEqual({ total: 10, dead: 6, oldest: 65 });
    expect([0, 119, 3600, 86400].map(age)).toEqual(["0 秒", "1 分钟", "1 小时", "1 天"]);
  });
  it("优先显示服务端错误和耗时较长的接口，筛选不修改原始样本", () => {
    const rows = [sample, { ...sample, operation: "identity.signIn", p95Us: 900 }, { ...sample, operation: "assets.list", serverErrors: 1 }];
    expect(requests(rows, "").map(s => s.operation)).toEqual(["assets.list", "identity.signIn", "identity.me"]);
    expect(requests(rows, " Identity. ")).toHaveLength(2);
    expect(rows[0]).toBe(sample);
    expect([1, 2500].map(millis)).toEqual(["<0.01", "2.50"]);
  });
});
