import type { RouteRecordRaw } from "vue-router";
export const architectureRoutes: RouteRecordRaw[] = [
  { path: "/architecture", component: () => import("./pages/CatalogPage.vue") },
];
