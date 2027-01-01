import { computed, inject, onMounted, onScopeDispose, provide, ref, shallowRef, watch, type InjectionKey } from "vue";
import type { AppearancePublicResult } from "@campusos/api-client/web";
import { type provideDisplay, useRequest } from "@campusos/ui";
import { useClient } from "../../shared/api";
import { useThemeRoot } from "@campusos/theme-engine";
import { usePublished } from "./model/published";
import { styleValues } from "./model/palette";

const appearance: InjectionKey<ReturnType<typeof createAppearance>> = Symbol("appearance");

function createAppearance(display: ReturnType<typeof provideDisplay>) {
  const api = useClient();
  const catalog = shallowRef<AppearancePublicResult>();
  const preference = ref("");
  const brand = computed(() => catalog.value?.brand || "CampusOS");
  const { pack, palette } = usePublished(catalog, preference, "web");
  const legacy = computed<Record<string, string>>(() => styleValues(palette.value));
  const root = useThemeRoot("web", pack, display.fallback, legacy);
  const { run, error } = useRequest(() => {});
  const initialTitle = document.title;
  function refresh() {
    void run(signal => api.appearancePublic({ signal }), value => { catalog.value = value; });
  }
  watch(brand, value => { document.title = value === "CampusOS" ? initialTitle : value + " · 校园社区"; });
  onMounted(refresh);
  onScopeDispose(() => { document.title = initialTitle; });
  return { ...root, catalog, preference, brand, refresh, error };
}

export function provideAppearance(display: ReturnType<typeof provideDisplay>) {
  const value = createAppearance(display);
  provide(appearance, value);
  return value;
}

export function useAppearance() {
  const value = inject(appearance);
  if (!value) throw new Error("Missing appearance provider");
  return value;
}

export { usePublished } from "./model/published";
