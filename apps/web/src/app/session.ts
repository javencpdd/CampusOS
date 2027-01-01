import { createSession, observeSession } from "@campusos/session";
import { api } from "./client";

type Actions = Pick<typeof api, "identitySignIn" | "identityGetSession" | "identitySignUp" | "identitySignOut">;

export function sessionController(actions: Actions, notify: () => void) {
  return createSession("user", actions, notify);
}

export function useSession(onRemoteChange: () => void) {
  return observeSession("user", api, onRemoteChange);
}
