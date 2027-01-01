import type { SpaceMyResult, SpaceSaveInput } from "@campusos/api-client/web";
import { ApiError } from "@campusos/http-client";
import type { LibraryFile } from "../../assets";

export type Presentation = SpaceMyResult["presentation"];
export type Edit = Pick<SpaceMyResult, "bio" | "members" | "themeId"> & { presentation?: Presentation; picture: LibraryFile | "keep" | "remove" };

export function prepare(item: Pick<SpaceMyResult,"revision">, edit: Edit): Omit<SpaceSaveInput, "commandId"> {
  const picture = edit.picture;
  return {
    expectedRevision: item.revision, bio: edit.bio.trim(), members: edit.members, themeId: edit.themeId,
    ...(edit.presentation && { presentation: edit.presentation }),
    ...(typeof picture === "string" ? { avatar: picture } :
      { avatar: "replace", fileId: picture.id, fileRevision: picture.revision }),
  };
}

export function avatarCandidate(item: Pick<LibraryFile, "mediaType" | "size">) {
  return item.size > 0 && item.size <= 2 * 1024 * 1024 && ["image/png", "image/jpeg"].includes(item.mediaType);
}

export const avatarHelp = "请选择不超过 2 MiB 的 JPEG 或 PNG 图片，长宽均不超过 2048 像素。";

export function saveProblem(err: unknown) {
  if (err instanceof ApiError) {
    if (err.message === "invalid_avatar") return avatarHelp;
    if (err.status === 400) return "请核对个人简介、头像和主页装扮。";
    if (err.status === 404) return "原件或主题已不可用，请刷新并重新选择。";
    if (err.status === 409) return "个人资料已在其他页面修改，请刷新后核对。";
  }
  return "结果未确认。可以重试原操作，或刷新后查看。";
}
