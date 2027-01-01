import type { RouteRecordRaw } from "vue-router";

export const operationsRoutes: RouteRecordRaw[] = [
  { path: "/operations", name: "operations", component: () => import("./pages/OperationsPage.vue") },
];
