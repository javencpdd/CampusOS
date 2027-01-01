import type { RouteRecordRaw } from "vue-router";
export const moderationRoutes: RouteRecordRaw[] = [
  { path: "/review", name: "review", component: () => import("./pages/ReviewPage.vue") },
];
