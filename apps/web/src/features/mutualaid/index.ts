import { defineAsyncComponent } from "vue";
import type { RouteRecordRaw } from "vue-router";
export const AidStatus = defineAsyncComponent(() => import("./components/AidStatus.vue"));
export const aidRoutes: RouteRecordRaw[] = [
  { path: "/mutualaid/new", name: "new-aid", component: () => import("./pages/RequestPage.vue") },
];
