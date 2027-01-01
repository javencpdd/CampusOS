import { defineAsyncComponent } from "vue";
import type { RouteRecordRaw } from "vue-router";

export const DocumentChoiceButton = defineAsyncComponent(() => import("./components/DocumentChoiceButton.vue"));
export const knowledgeRoutes: RouteRecordRaw[] = [
  { path: "/knowledge", name: "knowledge", component: () => import("./pages/KnowledgePage.vue") },
];
