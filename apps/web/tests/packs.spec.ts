import { describe, expect, it } from "vitest";
import { accepted, nextVersion, pngSource, problems, versionCode } from "@campusos/theme-schema";
import { deviceFor, layoutFor } from "@campusos/layout-engine";
import { variables } from "@campusos/theme-engine";
import pack from "../../../examples/themes/river.json";

describe("portable style packages", () => {
  it("has bounded responsive profiles and stable component roles", () => {
    expect(problems(pack)).toEqual([]);
    expect(accepted(pack, "admin")).toBe(false);
    expect([320, 700, 701, 1020, 1021].map(w => layoutFor("web", pack, deviceFor(w)).variant))
      .toEqual(["dock", "dock", "split", "split", "stream"]);
    expect(variables(pack)).toMatchObject({ "--tone": "#264975", "--button-radius": "99px", "--reading": "660px" });
    expect(nextVersion("1.9.999")).toBe("1.10.0");
    expect(nextVersion("999.999.999")).toBe("");
    expect(versionCode("1.01.0")).toBe(-1);
  });
  it("rejects dangerous values and structural substitutions", () => {
    for (const p of [undefined, null, {}, { ...pack, script: true }, { ...pack, artwork: "https://remote.test" },
      { ...pack, tokens: { ...pack.tokens, accent: "red;display:none" } },
      { ...pack, surfaces: { ...pack.surfaces, list: "__proto__" } },
      { ...pack, layout: { ...pack.layout, regions: ["feed", "feed", "boards"] } },
      { ...pack, surfaces: { ...pack.surfaces, records: false } },
      { ...pack, name: "校园\uFFFD" }, { ...pack, name: "校园\u00A0新风格" }, { ...pack, name: "校园\ud800" },
      { ...pack, logo: "" }, { ...pack, artwork: "" }, { ...pack, surfaces: { ...pack.surfaces, profile: "" } },
      { ...pack, target: "admin" }]) expect(accepted(p, "web")).toBe(false);
    expect(accepted({ ...pack, name: "校园 🌳" }, "web")).toBe(true);
    expect(pngSource("data:image/png;base64,xxx")).toBe("");
    expect(pngSource("iVBORw0KGgoAAAAA", 3)).toBe("");
  });
});
