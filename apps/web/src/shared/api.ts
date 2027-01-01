import { inject, type InjectionKey } from "vue";
import type { createAPI } from "@campusos/api-client/web";

export type Client = ReturnType<typeof createAPI>;
export const clientKey: InjectionKey<Client> = Symbol("web-api");

export function useClient() {
  const client = inject(clientKey);
  if (!client) throw new Error("Missing Web API client");
  return client;
}
