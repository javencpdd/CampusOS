import type { RouteRecordRaw } from "vue-router";

export const communityRoutes: RouteRecordRaw[] = [
  { path: "/", name: "home", component: () => import("./pages/CommunityPage.vue") },
  { path: "/threads/new", name: "new-thread", component: () => import("./pages/ComposeThreadPage.vue") },
  { path: "/threads/:id", name: "thread", props: true, component: () => import("./pages/ThreadDetailPage.vue") },
  { path: "/:pathMatch(.*)*", redirect: "/" },
];
