import { observeSession } from "@campusos/session";
import { api } from "./client";

export function useAdminSession() {
  return observeSession("admin", {
    identityGetSession: api.identityAdminGetSession,
    identitySignIn: api.identityAdminSignIn,
    identitySignOut: api.identityAdminSignOut,
  }, () => {});
}
