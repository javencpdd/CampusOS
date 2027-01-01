import type { RouteRecordRaw } from "vue-router";

export const academicRoutes: RouteRecordRaw[] = [
  { path: "/timetable", name: "timetable", component: () => import("./pages/TimetablePage.vue") },
];
