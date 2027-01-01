import type { Pack } from "@campusos/theme-schema";

const serif = '"Songti SC", "Noto Serif CJK SC", SimSun, serif';
export function variables(pack: Pack): Record<string, string> {
  const t = pack.tokens;
  const styles: Record<string, string> = {
    "--tone": t.accent, "--night": t.night, "--art-sun": t.highlight,
    "--panel-radius": t.corners === "square" ? "2px" : t.corners === "soft" ? "18px" : "6px",
    "--control-radius": t.corners === "square" ? "2px" : t.corners === "soft" ? "10px" : "5px",
    "--symbol-weight": t.icons === "fine" ? "1.45" : t.icons === "bold" ? "2.25" : "1.8",
    "--type-size": t.size === "large" ? "18px" : "16px",
    "--content": pack.layout.width === "wide" ? "1376px" : pack.layout.width === "narrow" ? "860px" : "1180px",
    "--reading": pack.surfaces.reading === "focus" ? "660px" : pack.surfaces.reading === "roomy" ? "860px" : "750px",
    "--duration": t.motion === "none" ? "0s" : t.motion === "lively" ? ".28s" : ".16s",
  };
  if (t.font === "serif") styles["--font"] = serif;
  if (t.font === "editorial") styles["--title-font"] = serif;
  if (t.buttons === "pill") styles["--button-radius"] = "99px";
  if (t.shadow === "none") styles["--shadow"] = "none";
  if (t.shadow === "raised") styles["--shadow"] = "0 10px 32px rgb(18 39 50 / 12%), 0 2px 6px rgb(0 0 0 / 6%)";
  if (t.density !== "regular") {
    const compact = t.density === "compact";
    styles["--row-pad"] = compact ? "10px" : "26px";
    styles["--panel-pad"] = compact ? "clamp(12px, 1.5vw, 18px)" : "clamp(18px, 3.5vw, 38px)";
    styles["--gutter"] = compact ? "12px" : "clamp(18px, 2.7vw, 32px)";
  }
  return styles;
}

export function attributes(pack: Pack) {
  return {
    "data-pack": pack.id, "data-density": pack.tokens.density,
    "data-motion": pack.tokens.motion, "data-texture": pack.surfaces.texture,
    "data-reading": pack.surfaces.reading ?? "normal", "data-records": pack.surfaces.records ?? "lines",
  };
}
