import { defineAsyncComponent } from "vue";
import type { RouteRecordRaw } from "vue-router";

export type { LibraryFile } from "./model/upload";
export const FileLibrary = defineAsyncComponent(() => import("./components/FileLibrary.vue"));
export const fileRoutes: RouteRecordRaw[] = [
  { path: "/files", name: "files", component: () => import("./pages/FilesPage.vue") },
];
