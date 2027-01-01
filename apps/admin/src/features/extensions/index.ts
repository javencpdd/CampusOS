import type { RouteRecordRaw } from "vue-router";

export const extensionRoutes: RouteRecordRaw[] = [
  { path: "/extensions", component: () => import("./pages/ExtensionsPage.vue") },
];
