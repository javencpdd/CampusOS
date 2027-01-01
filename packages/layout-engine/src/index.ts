import { computed, onScopeDispose, ref, type Ref } from "vue";
import { choices, navigation, type Pack, type Target, type NavKey } from "@campusos/theme-schema";

export type Device = "desktop" | "tablet" | "mobile";
export function deviceFor(width: number): Device {
  return width <= 700 ? "mobile" : width <= 1020 ? "tablet" : "desktop";
}
export function layoutFor(target: Target, pack: Pack | undefined, device: Device) {
  const options = choices[target];
  const layout = pack?.layout;
  return {
    device,
    variant: layout?.[device] ?? Object.keys(options[device])[0],
    regions: layout?.regions ?? Object.keys(options.regions),
    navigation: (layout?.navigation ?? Object.keys(navigation)) as NavKey[],
    list: pack?.surfaces.list ?? "rows",
    hero: pack?.surfaces.hero ?? "campus",
    reading: pack?.surfaces.reading ?? "normal",
    records: pack?.surfaces.records ?? "lines",
    profile: pack?.surfaces.profile ?? "portrait",
  };
}
export type Layout = ReturnType<typeof layoutFor>;

// One observer per application shell. Changes within a breakpoint do not
// remount page content or invalidate in-flight business requests.
export function useLayout(target: Target, pack: Readonly<Ref<Pack | undefined>>) {
  const device = ref(deviceFor(window.innerWidth));
  const update = () => { device.value = deviceFor(window.innerWidth); };
  window.addEventListener("resize", update);
  onScopeDispose(() => window.removeEventListener("resize", update));
  return computed(() => layoutFor(target, pack.value, device.value));
}
