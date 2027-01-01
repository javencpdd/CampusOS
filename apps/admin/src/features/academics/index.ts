import type { RouteRecordRaw } from "vue-router";
export const academicRoutes: RouteRecordRaw[] = [
  { path: "/terms", name: "terms", component: () => import("./pages/TermsPage.vue") },
];
