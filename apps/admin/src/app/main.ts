import "@campusos/design-tokens/tokens.css";
import { createApp } from "vue";
import { createRouter, createWebHistory } from "vue-router";
import { operationsRoutes } from "../features/operations";
import { inferenceRoutes } from "../features/inference";
import { extensionRoutes } from "../features/extensions";
import { connectorRoutes } from "../features/connectors";
import { knowledgeRoutes } from "../features/knowledge";
import { academicRoutes } from "../features/academics";
import { appearanceRoutes } from "../features/appearance";
import { assetRoutes } from "../features/assets";
import { architectureRoutes } from "../features/architecture";
import { boardRoutes } from "../features/community";
import { moderationRoutes } from "../features/moderation";
import { identityRoutes } from "../features/identity";
import { clientKey } from "../shared/api";
import { api } from "./client";
import App from "./App.vue";
import "./base.css";

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    ...boardRoutes,
    ...moderationRoutes,
    ...identityRoutes,
    ...assetRoutes,
    ...appearanceRoutes,
    ...academicRoutes,
    ...knowledgeRoutes,
    ...extensionRoutes,
    ...inferenceRoutes,
    ...connectorRoutes,
    ...operationsRoutes,
    ...architectureRoutes,
    { path: "/:pathMatch(.*)*", redirect: "/boards" },
  ],
  scrollBehavior: () => ({ top: 0 }),
});

createApp(App).provide(clientKey, api).use(router).mount("#app");
