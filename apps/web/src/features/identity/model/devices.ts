import type { IdentityDevicesResult, IdentityIssueDeviceInput } from "@campusos/api-client/web";
import { ApiError } from "@campusos/http-client";

export type Device = IdentityDevicesResult["items"][number];
type Resources = IdentityIssueDeviceInput["resources"];
export type Selection = Resources["boards"];
export const capabilities = {
  "posts.campus.read": "读取校园帖子",
  "posts.mine.read": "读取我的帖子（含私密帖）",
  "posts.mine.write": "编辑我的普通帖",
  "files.list": "查看文件清单",
  "files.download": "下载文件",
  "files.write": "修改文档与上传版本",
  "profile.read": "读取我的资料",
  "profile.write": "修改昵称与简介",
} as const;
export type Capability = keyof typeof capabilities;
// Templates select operations only. Choosing a different task never carries
// over a resource selection or a grant to create new objects.
export const templates = [
  { name: "按标签或关键词找帖", scopes: ["posts.campus.read"] },
  { name: "编辑我的普通帖", scopes: ["posts.mine.read", "posts.mine.write"] },
  { name: "查看和下载文件", scopes: ["files.list", "files.download"] },
  { name: "编辑已有文档", scopes: ["files.list", "files.download", "files.write"] },
] as const satisfies readonly { name: string; scopes: readonly Capability[] }[];

export const resources = { boards: "版块", documents: "文档", files: "原件" };
export type Collection = keyof typeof resources;

export function emptySelection(): Selection { return { all: false, ids: [] }; }
export function emptyResources(): Resources {
  return {
    boards: emptySelection(), documents: emptySelection(), files: emptySelection(),
    createPosts: false, createFiles: false, createDocuments: false,
  };
}

export function visibleScopes(scopes: readonly string[]) {
  return {
    posts: scopes.some(s => s.startsWith("posts.")),
    files: scopes.some(s => s.startsWith("files.")),
    writePosts: scopes.includes("posts.mine.write"),
    writeFiles: scopes.includes("files.write"),
  };
}

// Hidden inputs never confer rights. Switching off a scope resets its resources.
export function constrain(scopes: readonly string[], selected: Resources): Resources {
  const { posts, files, writePosts, writeFiles } = visibleScopes(scopes);
  const clean = (show: boolean, set: Selection) => show ? { all: set.all, ids: set.all ? [] : [...set.ids] } : emptySelection();
  return {
    boards: clean(posts, selected.boards), files: clean(files, selected.files), documents: clean(files, selected.documents),
    createPosts: writePosts && selected.createPosts,
    createFiles: writeFiles && selected.createFiles, createDocuments: writeFiles && selected.createDocuments,
  };
}

export function explainSelection(scopes: string[], selected: Resources) {
  const { posts, files } = visibleScopes(scopes);
  const empty = (set: Selection) => !set.all && !set.ids.length;
  if (!scopes.length) return "请至少选择一项权限。";
  if (posts && empty(selected.boards)) return "请选择允许访问的版块。";
  if (files && empty(selected.documents) && empty(selected.files) && !selected.createFiles && !selected.createDocuments)
    return "请选择允许访问的文件，或明确允许新建。";
  return "";
}

export function deviceError(err: unknown) {
  const code = err instanceof ApiError ? err.status : 0;
  if (code === 400) return "请检查设备名称、有效天数与授权范围。";
  if (code === 403) return "请检查当前密码，或刷新确认站点是否仍允许签发。";
  if (code === 429) return "请检查是否已有 10 台有效设备，或等一分钟再试。";
  if (code === 404 || code === 409) return "设备已变更。请关闭对话框并刷新列表核对。";
  return "尚未确认操作结果。请刷新列表，撤销无法确认的设备后重新创建。";
}

export function permissions(device: Pick<Device, "resources" | "scopes">) {
  const selected = device.resources;
  const result: string[] = device.scopes.map(s => capabilities[s as Capability] ?? s);
  for (const k of Object.keys(resources) as Collection[]) {
    const set = selected[k];
    if (set.all) result.push("全部" + resources[k] + "（含以后新增）");
    else if (set.ids.length) result.push(resources[k] + " × " + set.ids.length);
  }
  if (selected.createPosts) result.push("允许发帖");
  if (selected.createDocuments) result.push("新建文档");
  if (selected.createFiles) result.push("新增原件");
  return result;
}
