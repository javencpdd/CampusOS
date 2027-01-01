import { defineAsyncComponent } from "vue";
import type { RouteRecordRaw } from "vue-router";
export const ListingStatus = defineAsyncComponent(() => import("./components/ListingStatus.vue"));
export const marketRoutes: RouteRecordRaw[] = [
  { path: "/secondhand/new", name: "new-listing", component: () => import("./pages/ListingPage.vue") },
];
