import type { ModerationAdminReviewQueueResult as Page, ModerationQueueHintsResult } from "@campusos/api-client/admin";

export type Annotations = { reference: string; items: ModerationQueueHintsResult["items"] };
export const hintLabels: Record<string, string> = {
  backlog: "积压待办", "multiple-reports": "多次举报", "independent-review": "建议独立复核",
};
export function annotation(page: Page, item: Page["items"][number], current?: Annotations) {
  if (!page.hintRef || current?.reference !== page.hintRef) return "";
  const match = current.items.find(h => h.id === item.id && h.revision === item.revision);
  return match ? hintLabels[match.hint] ?? "" : "";
}
