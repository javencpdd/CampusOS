"""Compose a self-contained review from a successful local browser matrix."""
from argparse import ArgumentParser
from base64 import b64encode
from hashlib import sha256
import json
from math import isfinite
from pathlib import Path
import re
from struct import unpack
from tempfile import NamedTemporaryFile

HERE = Path(__file__).resolve().parent
SIZES = {(1920, 1080), (1366, 910), (820, 1040), (390, 844), (320, 760)}
MODES = {"light", "dark"}


def checked_png(root, key, *, prefix="visual-"):
    if not key.startswith(prefix) or not re.fullmatch(r"[a-z0-9-]+", key):
        raise ValueError("unexpected screenshot key")
    path = root / (key + ".png")
    if path.is_symlink() or path.stat().st_size > 4 << 20:
        raise ValueError(f"invalid screenshot {key}")
    data = path.read_bytes()
    if data[:8] != b"\x89PNG\r\n\x1a\n" or data[12:16] != b"IHDR":
        raise ValueError(f"expected a PNG for {key}")
    return data, unpack(">II", data[16:24])


def verify_checks(item):
    if item["errors"] or not item["passes"]:
        raise ValueError(f'failed accessibility checks for {item["key"]}')
    expected = []
    for review in item["review"]:
        if review["rule"] != "color-contrast":
            raise ValueError("unreviewed rule")
        expected.extend(review["targets"])
    if [result["selector"] for result in item["supplemental"]] != expected:
        raise ValueError(f'incomplete contrast review for {item["key"]}')
    ratios = [item["ratio"], *(s["ratio"] for s in item["supplemental"])]
    if not all(isfinite(ratio) and 4.5 <= ratio <= 21 for ratio in ratios):
        raise ValueError(f'contrast below threshold for {item["key"]}')


def collect(root):
    source = json.loads((root / "matrix.json").read_text(encoding="utf-8"))
    operations = json.loads((root / "operations.json").read_text(encoding="utf-8"))
    if len(source["results"]) != 12 or len(operations) != 14:
        raise ValueError("incomplete gallery")
    frames = {}

    def attach(item):
        verify_checks(item)
        key = item["key"]
        if key in frames:
            raise ValueError(f"duplicate screenshot key {key}")
        data, (width, height) = checked_png(root, key)
        if width != item.get("width", width) or height != item.get("height", height):
            raise ValueError(f"size differs for {key}")
        item.update(width=width, height=height, sha256=sha256(data).hexdigest())
        frames[key] = b64encode(data).decode("ascii")

    for pack in source["results"]:
        resources = pack["resources"]
        if not 0 < resources["packBytes"] <= 2048 or not 0 < resources["js"] + resources["css"] <= 100 * 1024:
            raise ValueError(f'asset budget failed for {pack["id"]}')
        expected = {(w, h, mode) for w, h in SIZES for mode in MODES}
        for scene in pack["scenes"]:
            expected.remove((scene["width"], scene["height"], scene["mode"]))
            attach(scene)
        if expected or pack["resources"]["editions"] != 1:
            raise ValueError(f'incomplete coverage of {pack["id"]}')
    for item in operations:
        attach(item)
    return {**source, "operations": operations}, frames


def write(path, text):
    path.parent.mkdir(parents=True, exist_ok=True)
    with NamedTemporaryFile(mode="w", dir=path.parent, encoding="utf-8", delete=False) as tmp:
        tmp.write(text)
    Path(tmp.name).replace(path)


def compose(report, frames, output):
    template = (HERE / "review.html").read_text(encoding="utf-8")
    js = (HERE / "review.js").read_text(encoding="utf-8")
    css = (HERE / "review.css").read_text(encoding="utf-8")
    digest = b64encode(sha256(js.encode("utf-8")).digest()).decode("ascii")
    payload = json.dumps({**report, "frames": frames}, ensure_ascii=False, separators=(",", ":"))
    html = template.replace("@@HASH@@", digest).replace("@@CSS@@", css).replace("@@JS@@", js)
    html = html.replace("@@TITLE@@", "管理与设备授权" if "guides" in report else "风格与页面验收")
    html = html.replace("@@DATA@@", payload.replace("<", r"\u003c"))
    write(output.with_suffix(".json"), json.dumps(report, ensure_ascii=False, indent=2) + "\n")
    write(output, html)
    print(f"{len(frames)} screenshots, {output}")


if __name__ == "__main__":
    parser = ArgumentParser(description=__doc__)
    parser.add_argument("screenshots", type=Path)
    parser.add_argument("--out", type=Path, default=Path("build/theme-review.html"))
    args = parser.parse_args()
    if args.out.suffix != ".html":
        parser.error("--out must be an HTML file")
    compose(*collect(args.screenshots), args.out)
