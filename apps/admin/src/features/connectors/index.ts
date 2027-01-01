import type { RouteRecordRaw } from "vue-router";

export const connectorRoutes: RouteRecordRaw[] = [
  { path: "/connectors", name: "connectors", component: () => import("./pages/ConnectorsPage.vue") },
];
