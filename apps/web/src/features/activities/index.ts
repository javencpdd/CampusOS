export { provideActivities, useForm } from "./model/drafts";
export type { CommonFields } from "./model/drafts";
import { defineAsyncComponent } from "vue";
export const ActivityForm = defineAsyncComponent(() => import("./components/ActivityForm.vue"));
export const ActivityStatus = defineAsyncComponent(() => import("./components/ActivityStatus.vue"));
export type { StatusView, Verb } from "./model/status";
