import { describe, expect, it } from "vitest";
import { contrast, modeFor } from "@campusos/design-tokens";

describe("shared display rules", () => {
  it("resolves explicit device overrides before the package or media query", () => {
    expect(modeFor("dark", "light", false)).toBe("dark");
    expect(modeFor("default", "dark", false)).toBe("dark");
    expect(modeFor("system", "light", true)).toBe("dark");
    expect(modeFor("default", "system", false)).toBe("light");
  });
  it("uses both foreground and background, rejecting invalid inputs", () => {
    expect(contrast("#fff", "#000000")).toBe(0);
    expect(contrast("#ffffff", "#000000")).toBe(21);
    expect(contrast("#124d43", "#ffffff")).toBeGreaterThan(7);
    expect(contrast("#8ae0c5", "#192630")).toBeGreaterThan(7);
    expect(contrast("#f3f3f3", "#ffffff")).toBeLessThan(2);
  });
});
