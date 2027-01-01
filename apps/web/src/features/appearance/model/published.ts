import { computed, shallowRef, watch, type Ref } from "vue";
import { useRequest } from "@campusos/ui";
import type { AppearancePublicResult } from "@campusos/api-client/web";
import { accepted, type Pack, type Theme } from "@campusos/theme-schema";
import { useClient } from "../../../shared/api";
import { effectiveTheme } from "./palette";

// At most two lookups, for the member and the site. A stale edition must not
// overwrite another account's presentation, even if the network ignores abort.
export function usePublished(catalog: Readonly<Ref<AppearancePublicResult | undefined>>,
  preference: Readonly<Ref<string>>, target: "web" | "personal-space") {
  const api = useClient();
  const pack = shallowRef<Pack>();
  const palette = shallowRef<Theme>();
  const request = useRequest(() => {});
  const candidates = computed(() => {
    const data = catalog.value;
    if (!data) return [];
    if (target === "web") {
      const selected = effectiveTheme(data, preference.value);
      const base = effectiveTheme(data);
      return [selected, selected === base ? undefined : base].filter((v): v is Theme => !!v);
    }
    const ids = new Set([preference.value, data.spaceThemeId]);
    return Array.from(ids, id => data.themes.find(t => t.target === target && t.enabled && t.id === id && !t.removed))
      .filter((v): v is Theme => !!v);
  });
  watch(candidates, values => {
    request.cancel();
    pack.value = undefined;
    palette.value = undefined;
    function read(index: number) {
      const item = values[index];
      if (!item) return;
      if (!item.slug) {
        if (target === "web") palette.value = item;
        return;
      }
      void request.run(async signal => {
        try {
          const result = await api.appearancePublished({ themeId: item.id, revision: String(item.revision) }, { signal });
          if (accepted(result, target) && result.id === item.slug && result.version === item.version) return result;
        } catch { /* Unavailable resources use the next allowed style. */ }
        return undefined;
      }, result => {
        if (result) pack.value = result;
        else read(index + 1);
      });
    }
    read(0);
  }, { immediate: true, flush: "sync" });
  return { pack, palette, loading: request.loading };
}
