import type { RouteRecordRaw } from "vue-router";
export const assetRoutes: RouteRecordRaw[] = [
  { path: "/assets", name: "assets", component: () => import("./pages/AssetsPage.vue") },
];
