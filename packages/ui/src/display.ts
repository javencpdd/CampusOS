import { computed, inject, onScopeDispose, provide, ref, watch, type InjectionKey } from "vue";
import { modeFor, type Preference } from "@campusos/design-tokens";

const key: InjectionKey<ReturnType<typeof createDisplay>> = Symbol("campusos-display");

function createDisplay(surface: "web" | "admin") {
  const storageKey = "campusos.display." + surface;
  const media = window.matchMedia("(prefers-color-scheme: dark)");
  const dark = ref(media.matches);
  const preferred = ref<Preference>("default");
  const fallback = ref<Exclude<Preference, "default">>("system");
  function read() {
    try {
      const value = localStorage.getItem(storageKey);
      preferred.value = value === "light" || value === "dark" || value === "system" ? value : "default";
    } catch { /* Device settings are optional in private browsing. */ }
  }
  function choose(value: Preference) {
    preferred.value = value;
    try { localStorage.setItem(storageKey, value); } catch { /* Keep the current tab usable. */ }
  }
  function update() { dark.value = media.matches; }
  function changed(event: StorageEvent) { if (event.key === storageKey || event.key === null) read(); }
  read();
  const mode = computed(() => modeFor(preferred.value, fallback.value, dark.value));
  media.addEventListener("change", update);
  window.addEventListener("storage", changed);
  const root = document.documentElement;
  watch(mode, value => { root.dataset.mode = value; }, { immediate: true, flush: "sync" });
  onScopeDispose(() => {
    media.removeEventListener("change", update);
    window.removeEventListener("storage", changed);
    delete root.dataset.mode;
  });
  return { mode, preferred, choose, fallback, systemDark: computed(() => dark.value) };
}

export function provideDisplay(surface: "web" | "admin") {
  const display = createDisplay(surface);
  provide(key, display);
  return display;
}
export function useDisplay() {
  const display = inject(key);
  if (!display) throw new Error("Missing display provider");
  return display;
}
