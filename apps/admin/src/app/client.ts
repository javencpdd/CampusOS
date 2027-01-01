import { createAdminAPI } from "@campusos/api-client/admin";
import { httpClient, type Transport } from "@campusos/http-client";

// Fail closed if an admin feature accidentally selects a Web operation.
export function adminOnly(send: Transport): Transport {
  return (message, options) => {
    if (!message.url.startsWith("/api/admin/")) throw new Error("Expected an admin operation");
    return send(message, options);
  };
}

export const api = createAdminAPI(adminOnly(httpClient()));
