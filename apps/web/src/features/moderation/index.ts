import type { RouteRecordRaw } from "vue-router";
export { default as ReportForm } from "./components/ReportForm.vue";
export const moderationRoutes: RouteRecordRaw[] = [
  { path: "/cases", name: "my-cases", component: () => import("./pages/PersonalPage.vue") },
  { path: "/review", name: "review", component: () => import("./pages/ReviewPage.vue") },
];
