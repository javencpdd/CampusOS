import type { CommunityManagedBoardsResult, IdentityListRolesResult } from "@campusos/api-client/admin";

export type Board = CommunityManagedBoardsResult["boards"][number];
export type Binding = IdentityListRolesResult["items"][number];

export function roleName(value: string) {
  return value === "moderator" ? "用户版主" : "后台审核员";
}

export function matchingBinding(items: Binding[], role: string, login: string, boardId: string) {
  return items.find(item => item.role === role && item.login === login.trim().toLowerCase() && item.boardId === boardId);
}
