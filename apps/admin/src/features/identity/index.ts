export { default as SignIn } from "./SignIn.vue";

import type { RouteRecordRaw } from "vue-router";
export const identityRoutes: RouteRecordRaw[] = [
  { path: "/registration", component: () => import("./pages/RegistrationPage.vue") },
  { path: "/personal-access", component: () => import("./pages/PersonalAccessPage.vue") },
  { path: "/roles", component: () => import("./pages/RolesPage.vue") },
];
