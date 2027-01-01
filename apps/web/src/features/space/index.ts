import { inject, provide, type InjectionKey, type Ref } from "vue";
import type { RouteRecordRaw } from "vue-router";
import { useRequest } from "@campusos/ui";
import { useClient } from "../../shared/api";

export const spaceRoutes: RouteRecordRaw[] = [
  { path: "/space", name: "space", component: () => import("./pages/MySpacePage.vue") },
  { path: "/people/:id", name: "member", props: true, component: () => import("./pages/MemberPage.vue") },
];

const updateKey: InjectionKey<(id: string) => void> = Symbol("profile-theme");

export function provideThemePreference(choice: Ref<string>) {
  const api = useClient();
  const { run, cancel } = useRequest(() => {});
  function update(id: string) { cancel(); choice.value = id; }
  provide(updateKey, update);
  return (signedIn: boolean) => {
    update("");
    if (signedIn) void run(signal => api.spacePreference({ signal }), value => { choice.value = value.themeId; });
  };
}

export function useThemePreference() {
  const update = inject(updateKey);
  if (!update) throw new Error("Missing profile theme preference");
  return update;
}
