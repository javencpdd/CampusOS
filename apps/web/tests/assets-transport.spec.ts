import { afterEach, describe, expect, it, vi } from "vitest";
import { createAPI } from "@campusos/api-client/web";
import { httpClient } from "@campusos/http-client";

afterEach(() => { vi.unstubAllGlobals(); });
describe("original files", () => {
  const path = { id: "167d3562-4af2-413b-b25f-87f64bd49acf" };
  it("sends raw bytes with independent upload and error media types", async () => {
    const file = new Blob(["中文文件"], { type: "text/plain" });
    const send = vi.fn(async (_url: string, options: RequestInit) => {
      expect(options.body).toBe(file);
      expect(new Headers(options.headers).get("Content-Type")).toBe("application/octet-stream");
      return Response.json({ id: path.id, revision: 2 });
    });
    vi.stubGlobal("fetch", send);
    const api = createAPI(httpClient());
    await expect(api.assetsUpload(path, file)).resolves.toEqual({ ...path, revision: 2 });
    expect(send).toHaveBeenCalledOnce();
  });
  it("rejects errors and unexpected HTML in place of a file", async () => {
    const send = vi.fn().mockResolvedValueOnce(Response.json({ code: "not_found" }, { status: 404 }))
      .mockResolvedValueOnce(new Response("login", { headers: { "Content-Type": "text/html" } }))
      .mockResolvedValueOnce(new Response("中文", { headers: { "Content-Type": "application/octet-stream" } }));
    vi.stubGlobal("fetch", send);
    const api = createAPI(httpClient());
    await expect(api.assetsDownload(path)).rejects.toMatchObject({ status: 404 });
    await expect(api.assetsDownload(path)).rejects.toMatchObject({ status: 502 });
    await expect((await api.assetsDownload(path)).text()).resolves.toBe("中文");
  });
});
