import { choices, engine, navigation, schema, type Pack, type Target } from "@campusos/theme-schema";

export function starter(target: Target, id: string): Pack {
  const options = choices[target];
  return {
    schema, engine, id, target, name: "校园新风格", author: "Campus team", version: "1.0.0", license: "All rights reserved",
    tokens: {
      accent: "#124d43", night: "#8ae0c5", highlight: "#ffcf73", mode: "system",
      font: "sans", size: "normal", density: "regular", corners: "soft", buttons: "rounded",
      shadow: "soft", icons: "regular", motion: "subtle",
    },
    layout: {
      desktop: Object.keys(options.desktop)[0], tablet: Object.keys(options.tablet)[0],
      mobile: Object.keys(options.mobile)[0], width: "normal", regions: Object.keys(options.regions),
      ...(target === "web" && { navigation: Object.keys(navigation) }),
    },
    surfaces: target === "web" ? { texture: "plain", hero: "campus", list: "rows", reading: "normal" }
      : target === "admin" ? { texture: "plain", records: "lines" } : { texture: "plain", profile: "portrait", hero: "campus" },
  };
}

export function suggestId(taken: string[], base = "my-style") {
  const existing = new Set(taken);
  const prefix = base.slice(0,34);
  for (let index = 1; ; index++) {
    const id = prefix + "-" + index;
    if (!existing.has(id)) return id;
  }
}
