import "@campusos/design-tokens/tokens.css";
import { createApp } from "vue";
import { createRouter, createWebHistory } from "vue-router";
import { identityRoutes } from "../features/identity";
import { aidRoutes } from "../features/mutualaid";
import { marketRoutes } from "../features/secondhand";
import { articleRoutes } from "../features/publishing";
import { knowledgeRoutes } from "../features/knowledge";
import { academicRoutes } from "../features/academics";
import { spaceRoutes } from "../features/space";
import { documentRoutes } from "../features/documents";
import { fileRoutes } from "../features/assets";
import { notificationRoutes } from "../features/notifications";
import { moderationRoutes } from "../features/moderation";
import { communityRoutes } from "../features/community";
import { clientKey } from "../shared/api";
import { api } from "./client";
import App from "./App.vue";
import "./base.css";

const router = createRouter({
  history: createWebHistory(),
  routes: [...identityRoutes, ...aidRoutes, ...marketRoutes, ...articleRoutes, ...fileRoutes, ...documentRoutes, ...spaceRoutes, ...academicRoutes, ...knowledgeRoutes, ...notificationRoutes, ...moderationRoutes, ...communityRoutes],
  scrollBehavior: () => ({ top: 0 }),
});
createApp(App).provide(clientKey, api).use(router).mount("#app");
