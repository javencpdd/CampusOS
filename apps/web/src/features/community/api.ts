import type {
  CommunityGetThreadResult, CommunityListBoardsResult, CommunityListThreadsQuery,
  CommunityListThreadsResult, CommunityPublishThreadInput, CommunityPublishThreadResult,
} from "@campusos/api-client/web";
import type { Client } from "../../shared/api";

export type Thread = CommunityGetThreadResult;
export type Board = CommunityListBoardsResult["items"][number];
export type Page = CommunityListThreadsResult;
export type Item = Page["items"][number];
export type Query = CommunityListThreadsQuery;
export type Post = CommunityPublishThreadInput;
export type Published = CommunityPublishThreadResult;

export const readThread = (api: Client) => (id: string, signal: AbortSignal) =>
  api.communityGetThread({ id }, { signal });

export const listing = (client: Client) => ({
  boards: async (signal: AbortSignal) => (await client.communityListBoards({ signal })).items,
  page: (query: Query, signal: AbortSignal) => client.communityListThreads(query, { signal }),
});
export const publish = (client: Client) => (post: Post, signal: AbortSignal) =>
  client.communityPublishThread(post, { signal });
