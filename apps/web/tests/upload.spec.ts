import { describe, expect, it, vi } from "vitest";
import { ApiError } from "@campusos/http-client";
import { checkFile, uploader } from "../src/features/assets/model/upload";

const file = new File(["观测报告"], "报告.txt");

function fixture() {
  const expired = vi.fn();
  const saved = vi.fn();
  const api = {
    assetsReserve: vi.fn(async () => ({ id: "one", revision: 1 })),
    assetsUpload: vi.fn(async () => ({ id: "one", revision: 2 })),
    assetsCancel: vi.fn(async () => {}),
  };
  return { api, saved, expired, ...uploader(api, expired, saved) };
}

describe("文件上传", () => {
  it("校验大小、类型、双向字符和 UTF-8 文件名长度", () => {
    expect(checkFile(file)).toBe("");
    for (const name of ["使用说明.htm", "a/b.pdf", "a\\b.txt", ".隐藏.pdf", "文".repeat(79) + ".txt", "a\u202e.txt"]) {
      expect(checkFile(new File(["x"], name))).not.toBe("");
    }
    expect(checkFile(new File([], "空.txt"))).not.toBe("");
    expect(checkFile(new File([new Uint8Array(8 * 1024 * 1024 + 1)], "图.png"))).not.toBe("");
  });

  it("丢失预留或上传回执后重试同一命令，不重复扣额", async () => {
    const u = fixture();
    u.choose(file);
    u.api.assetsReserve.mockRejectedValueOnce(new Error("interrupted"));
    u.api.assetsUpload.mockRejectedValueOnce(new Error("interrupted"));
    await Promise.all([u.submit(), u.submit()]);
    expect(u.api.assetsReserve).toHaveBeenCalledTimes(1);
    await u.submit();
    expect(u.saved).not.toHaveBeenCalled();
    await u.submit();
    const calls = u.api.assetsReserve.mock.calls as unknown[][];
    expect(calls).toHaveLength(2);
    expect(calls[0][0]).toEqual(calls[1][0]);
    expect(u.api.assetsUpload).toHaveBeenCalledTimes(2);
    expect(u.saved).toHaveBeenCalledWith("one");
    expect(u.attempt.value).toBeUndefined();
  });

  it("中止时取消预留，丢弃迟到的确认", async () => {
    const u = fixture();
    u.choose(file);
    let finish!: (version: { id: string; revision: number }) => void;
    u.api.assetsUpload.mockReturnValueOnce(new Promise(resolve => { finish = resolve; }));
    const task = u.submit();
    await vi.waitFor(() => expect(u.api.assetsUpload).toHaveBeenCalled());
    u.cancel();
    expect(u.api.assetsCancel).toHaveBeenCalledWith({ id: "one" });
    finish({ id: "one", revision: 2 });
    await task;
    expect(u.saved).not.toHaveBeenCalled();
    expect(u.busy.value).toBe(false);
  });

  it("配额错误允许重试，未授权时交由会话层处理", async () => {
    const u = fixture();
    u.choose(file);
    u.api.assetsReserve.mockRejectedValueOnce(new ApiError(409, "quota_exhausted"))
      .mockRejectedValueOnce(new ApiError(401, "expired"));
    await u.submit();
    expect(u.error.value).toContain("可用空间不足");
    await u.submit();
    expect(u.expired).toHaveBeenCalledOnce();
    expect(u.api.assetsUpload).not.toHaveBeenCalled();
  });
});
