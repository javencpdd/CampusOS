"""Measure declared WPF palette pairs independently from Windows rendering."""

from itertools import product
from xml.etree import ElementTree
import re

from layout import WINDOWS, require

VIEWS = WINDOWS / "src/Desktop"
THEMES = VIEWS / "Themes"
XAML = "{http://schemas.microsoft.com/winfx/2006/xaml/presentation}"
KEY = "{http://schemas.microsoft.com/winfx/2006/xaml}Key"
TEXT = ("Ink", "Muted", "Link", "Alert")
SURFACES = ("Page", "Panel", "Hint")
ROLES = set(TEXT + SURFACES + ("OnBrand", "Brand", "Stroke"))


def luminance(hex_value):
    require(re.fullmatch(r"#[0-9a-fA-F]{6}", hex_value), "Use opaque sRGB brushes in the desktop palettes")
    values = [int(hex_value[i:i + 2], 16) / 255 for i in (1, 3, 5)]
    linear = [n / 12.92 if n <= 0.04045 else ((n + 0.055) / 1.055) ** 2.4 for n in values]
    return sum(l * w for l, w in zip(linear, (0.2126, 0.7152, 0.0722)))


def check_mode(name):
    root = ElementTree.parse(THEMES / (name + ".xaml")).getroot()
    brushes = {node.get(KEY): luminance(node.attrib["Color"]) for node in root.findall(XAML + "SolidColorBrush")}
    require(brushes.keys() == ROLES and len(root) == len(brushes), "Unexpected or missing color in " + name)
    require((brushes["Page"] > brushes["Ink"]) == (name == "Light"), "Incorrect palette direction " + name)

    def measure(pairs, threshold):
        results = []
        for foreground, background in pairs:
            a, b = brushes[foreground], brushes[background]
            ratio = (max(a, b) + .05) / (min(a, b) + .05)
            require(ratio >= threshold, f"{name}: inadequate contrast {foreground}/{background} = {ratio:.3f}")
            results.append(ratio)
        return {"pairs": len(results), "minRatio": round(min(results), 4)}

    return {"text": measure([*product(TEXT, SURFACES), ("OnBrand", "Brand")], 4.5),
            "controls": measure(product(("Stroke", "Brand"), SURFACES), 3.0)}


def check_palettes():
    for folder in (VIEWS, VIEWS / "Views", THEMES):
        for path in folder.glob("*.xaml"):
            if path in (THEMES / "Light.xaml", THEMES / "Dark.xaml"):
                continue
            data = path.read_text(encoding="utf-8")
            require(not re.search(r'=["\']#[0-9A-Fa-f]{6,8}["\']', data), "Fixed color in " + path.name)
            for key in re.findall(r"\{StaticResource (\w+)\}", data):
                require(key not in ROLES, f"Color {key} would not follow a live mode change in {path.name}")
    return {mode: check_mode(mode) for mode in ("Light", "Dark")}


if __name__ == "__main__":
    print(check_palettes())
