import type { RouteRecordRaw } from "vue-router";

export const documentRoutes: RouteRecordRaw[] = [
  { path: "/documents", name: "documents", component: () => import("./pages/DocumentsPage.vue") },
];
