import { inject, provide, shallowRef, type InjectionKey } from "vue";
import type { Pack } from "@campusos/theme-schema";
import { useThemeRoot } from "@campusos/theme-engine";
import { useDisplay, useRequest } from "@campusos/ui";
import { useClient } from "../../../shared/api";

const key: InjectionKey<ReturnType<typeof createConsole>> = Symbol("console-theme");
function createConsole() {
  const api = useClient();
  const source = shallowRef<Pack>();
  const { run } = useRequest(() => {});
  const root = useThemeRoot("admin", source, useDisplay().fallback);
  function refresh() {
    void run(signal => api.appearanceConsole({ signal }).catch(() => ({ packs: [] })),
      result => { source.value = result.packs?.[0]; });
  }
  refresh();
  return { ...root, refresh };
}
export function provideConsoleTheme() {
  const theme = createConsole();
  provide(key, theme);
  return theme;
}
export function useConsoleTheme() {
  const theme = inject(key);
  if (!theme) throw new Error("Missing console theme");
  return theme;
}
