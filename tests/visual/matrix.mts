// Independent acceptance surface. No production layout code or designer mocks.
export const suites = {
  web: ["campus-spring", "blue-academy", "daylight", "youth", "classic-forum", "study-night"],
  admin: ["admin-standard", "admin-compact", "admin-night"],
  "personal-space": ["space-portrait", "space-postcard", "space-journal"],
} as const;
export type Target = keyof typeof suites;

export const sizes = [
  { width: 1366, height: 910, device: "desktop" },
  { width: 1920, height: 1080, device: "desktop" },
  { width: 820, height: 1040, device: "tablet" },
  { width: 390, height: 844, device: "mobile" },
  { width: 320, height: 760, device: "mobile" },
] as const;
export type Size = typeof sizes[number];
export const modes = ["light", "dark"] as const;
export type Mode = typeof modes[number];
export const expectedFrames =
  Object.values(suites).reduce((total, list) => total + list.length, 0) * sizes.length * modes.length + 14;

export interface Style {
  target: Target;
  name: string;
  id: string;
  description: string;
  layout: Record<Size["device"],string> & { regions: string[] };
  tokens: { accent: string; night: string };
  surfaces: { reading?: string; list?: string; records?: string; profile?: string };
}

export const textPairs = [
  ["ink", "paper"], ["ink", "canvas"], ["brand", "paper"], ["brand", "pale"],
  ["ink", "pale"], ["ink", "hero"], ["brand", "canvas"], ["muted", "paper"], ["muted", "canvas"], ["on-brand", "brand"],
  ["ok", "ok-wash"], ["warn", "warn-wash"], ["danger", "danger-wash"],
] as const;
