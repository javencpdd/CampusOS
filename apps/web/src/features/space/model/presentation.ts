import type { Presentation } from "./profile";
export const tones = {
  jade: ["松石", "#155445", "#8be4bf"], ocean: ["海蓝", "#214d85", "#9fd8ff"],
  plum: ["紫藤", "#54376d", "#cfbdff"], amber: ["秋日", "#70401c", "#ffda99"], rose: ["蔷薇", "#8a2948", "#ffb3c8"],
} as const;

export function palette(name = "") {
  if (!Object.hasOwn(tones, name)) return {};
  const [, light, dark] = tones[name as keyof typeof tones];
  return { "--tone": light, "--night": dark };
}

export function resetLook(value: Presentation): Presentation {
  // Changing style must never reveal a hidden region or erase text.
  return { note: value.note, interests: value.interests, hidden: value.hidden };
}

export function normalize(value: Presentation = {}): Presentation {
  return {
    templateId: value.templateId || undefined, cover: value.cover || undefined, card: value.card || undefined,
    accent: value.accent || undefined, interests: value.interests?.trim() || undefined, note: value.note?.trim() || undefined,
    order: value.order?.length ? [...value.order] : undefined, hidden: value.hidden?.length ? [...value.hidden].sort() : undefined,
  };
}

export function changedLook(before: Presentation, after: Presentation) {
  return JSON.stringify(normalize(before)) !== JSON.stringify(normalize(after));
}
export function overLimit(value: Presentation) {
  return Array.from(value.note?.trim() || "").length > 160 || Array.from(value.interests?.trim() || "").length > 100;
}
