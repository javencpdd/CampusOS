import type { AppearancePublicResult } from "@campusos/api-client/web";

export function effectiveTheme(catalog: AppearancePublicResult | undefined, selected = "") {
  const themes = catalog?.themes.filter(t => t.enabled && !t.removed && (!t.target || t.target === "web") && /^#[a-f\d]{6}$/.test(t.accent) && ["soft", "compact"].includes(t.corners)) ?? [];
  return themes.find(t => t.id === selected) ?? themes.find(t => t.id === catalog?.themeId);
}

export function styleValues(theme: ReturnType<typeof effectiveTheme>): Record<string, string> {
  if (!theme) return {};
  return {
    "--tone": theme.accent,
    "--night": "color-mix(in srgb, " + theme.accent + " 30%, white)",
    "--panel-radius": theme.corners === "soft" ? "18px" : "6px",
    "--control-radius": theme.corners === "soft" ? "10px" : "5px",
  };
}
