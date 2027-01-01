import type { RouteRecordRaw } from "vue-router";
export const appearanceRoutes: RouteRecordRaw[] = [
  { path: "/appearance", name: "appearance", component: () => import("./pages/AppearancePage.vue") },
];

export { provideConsoleTheme, useConsoleTheme } from "./model/console";
