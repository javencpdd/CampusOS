export type Mode = "light" | "dark";
export type Preference = Mode | "system" | "default";

export function modeFor(value: Preference, fallback: Exclude<Preference, "default">, dark: boolean): Mode {
  const choice = value === "default" ? fallback : value;
  return choice === "system" ? dark ? "dark" : "light" : choice;
}

export function isRGB(color: string): boolean {
  return /^#[0-9a-f]{6}$/i.test(color);
}

function luminance(hex: string) {
  const [r, g, b] = [1, 3, 5].map(i => {
    const value = parseInt(hex.slice(i, i + 2), 16) / 255;
    return value <= 0.04045 ? value / 12.92 : ((value + 0.055) / 1.055) ** 2.4;
  });
  return .2126 * r + .7152 * g + .0722 * b;
}

export function contrast(a: string, b: string) {
  if (!isRGB(a) || !isRGB(b)) return 0;
  const x = luminance(a);
  const y = luminance(b);
  return (Math.max(x, y) + .05) / (Math.min(x, y) + .05);
}
