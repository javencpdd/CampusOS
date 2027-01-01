"""Compare a checkout and a clean, independently extracted Windows source kit."""
from hashlib import sha256
import json
from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory

from export import ROOT, export
from sourcekit.check import unpack
from sourcekit.verify import require

RELEASE = "1.0.0.0"


def build(root, work):
    def run(*args):
        subprocess.run([sys.executable, "-B", *args], cwd=root, check=True)

    staged = work / "checked"
    inventory = work / "inventory.json"
    run("tests/windows/check.py", "--version", RELEASE, "--out", staged, "--acceptance")
    run("deploy/windows/bundle.py", "prepare", "--app", staged / "app", "--version", RELEASE,
        "--layout", work / "layout", "--inventory", inventory, "--publisher", "CN=CampusOS Offline Test")
    return json.loads(inventory.read_bytes())


def compare(checkout, extracted):
    original, rebuilt = checkout["sha256"], extracted["sha256"]
    require(original and rebuilt, "Empty Windows inventory")
    differences = sorted(name for name in original.keys() | rebuilt.keys() if original.get(name) != rebuilt.get(name))
    require(not differences, "Windows payload changed across builds: " + ", ".join(differences[:12]))
    require(checkout == extracted, "Windows inventory metadata changed across builds")
    data = json.dumps(checkout, sort_keys=True, separators=(",", ":")).encode("ascii")
    return {"identicalFiles": len(original), "inventoryDigest": sha256(data).hexdigest()}


def main():
    # This executes only the current, locally reviewed sources. Do not accept a
    # user-provided path or arbitrary external ZIP as a build input.
    with TemporaryDirectory(prefix="cos-kit-") as folder:
        area = Path(folder).resolve()
        require(not area.is_relative_to(ROOT), "Use a temporary directory outside the checkout")
        archive, clean = unpack(export, area, "独立 源码", "desktop")
        subprocess.run([sys.executable, "-I", "-B", "verify.py"], cwd=clean, check=True)
        first = build(ROOT, area / "reference")
        second = build(clean, area / "rebuild")
        report = compare(first, second)
        report.update(sourceFiles=archive["checkedFiles"], sourceSha256=archive["sha256"], nativeAcceptance=False, signed=False)
        print(json.dumps(report, sort_keys=True))


if __name__ == "__main__":
    main()
