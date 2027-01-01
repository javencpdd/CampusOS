import { computed, watch, type Ref } from "vue";
import type { Preference } from "@campusos/design-tokens";
import { useLayout } from "@campusos/layout-engine";
import { accepted, type Pack, type Target } from "@campusos/theme-schema";
import "./surfaces.css";

import { attributes, variables } from "./styles";
export { attributes, variables } from "./styles";
export { default as ThemeScope } from "./ThemeScope.vue";

// Only the application shell may mount on <html>. Nested previews and public
// profiles bind attributes and variables on their own element instead.
export function useThemeRoot(target: Exclude<Target, "personal-space">,
  source: Readonly<Ref<Pack | undefined>>, fallback: Ref<Exclude<Preference, "default">>,
  palette?: Readonly<Ref<Record<string, string>>>) {
  const pack = computed(() => accepted(source.value, target) ? source.value : undefined);
  const layout = useLayout(target, pack);
  const styles = computed(() => pack.value ? variables(pack.value) : palette?.value ?? {});
  watch([pack, styles], ([value, properties], _, cleanup) => {
    const root = document.documentElement;
    fallback.value = value?.tokens.mode === "dark" || value?.tokens.mode === "light" ? value.tokens.mode : "system";
    const attrs: Record<string, string> = value ? attributes(value) : {};
    for (const [k,v] of Object.entries(attrs)) root.setAttribute(k, v);
    for (const [k,v] of Object.entries(properties)) root.style.setProperty(k,v);
    cleanup(() => {
      Object.keys(attrs).forEach(k => root.removeAttribute(k));
      Object.keys(properties).forEach(k => root.style.removeProperty(k));
      fallback.value = "system";
    });
  }, { immediate: true, flush: "sync" });
  return { layout, pack };
}
