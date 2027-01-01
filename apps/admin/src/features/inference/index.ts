import type { RouteRecordRaw } from "vue-router";
export const inferenceRoutes: RouteRecordRaw[] = [
  { path: "/inference", component: () => import("./pages/ModelsPage.vue") },
];
