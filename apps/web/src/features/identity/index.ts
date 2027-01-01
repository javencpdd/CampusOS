import type { RouteRecordRaw } from "vue-router";

export const identityRoutes: RouteRecordRaw[] = [
  { path: "/account/devices", name: "account-devices", component: () => import("./pages/DevicesPage.vue") },
  { path: "/account/recovery", name: "account-recovery", component: () => import("./pages/RecoveryPage.vue") },
];

export { default as SignIn } from "./SignIn.vue";
