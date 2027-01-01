import { defineAsyncComponent } from "vue";
import type { RouteRecordRaw } from "vue-router";
export { provideArticles } from "./model/drafts";
export const articleRoutes: RouteRecordRaw[] = [
  { path: "/articles/new", name: "new-article", component: () => import("./pages/WritePage.vue") },
  { path: "/articles/:id/edit", name: "edit-article", component: () => import("./pages/WritePage.vue"), props: true },
];
export const ArticleReader = defineAsyncComponent(() => import("./components/ArticleReader.vue"));
