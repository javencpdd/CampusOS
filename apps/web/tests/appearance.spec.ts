import { describe, expect, it } from "vitest";
import { effectiveTheme, styleValues } from "../src/features/appearance/model/palette";

const base = { id: "school", revision: 1, name: "蓝", accent: "#204060", corners: "soft", enabled: true };
const mine = { ...base, id: "mine", accent: "#124d43", corners: "compact" };
const catalog = { revision: 1, themeId: base.id, brand: "大学", themes: [base, mine] };

describe("effective site style", () => {
  it("uses personal, default and built-in styles in order", () => {
    expect(effectiveTheme(catalog, mine.id)).toEqual(mine);
    expect(effectiveTheme(catalog, "missing")).toEqual(base);
    expect(effectiveTheme({ ...catalog, themes: [{ ...base, enabled: false }] })).toBeUndefined();
    expect(styleValues(undefined)).toEqual({});
  });
  it("rejects values outside the palette", () => {
    const themes = [base, { ...mine, accent: "url(file)" }];
    expect(effectiveTheme({ ...catalog, themes }, mine.id)).toEqual(base);
    expect(styleValues(mine)["--panel-radius"]).toBe("6px");
  });
});
