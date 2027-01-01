"""Build the dependency-free admin plugin source kit from a fixed file list."""
import argparse
import json
from pathlib import Path
import re
import sys

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "tools"))
from sourcekit import archive
from sourcekit.verify import read, require

MANIFEST = "plugins/admin/review-hints/manifest.json"
MODULE = "github.com/campusos/CampusOS"
SOURCES = (
    "LICENSE",
    "contracts/admin-plugins/envelope.v1.schema.json",
    "contracts/admin-plugins/manifest.v1.schema.json",
    MANIFEST,
    "sdk/admin-plugins/keys.go",
    "sdk/admin-plugins/manifest.go",
    "sdk/admin-plugins/queue.go",
    "sdk/admin-plugins/signature.go",
    "sdk/admin-plugins/signature_test.go",
    "sdk/strictjson/decode.go",
    "tools/adminpack/main.go",
    "tools/adminpack/main_test.go",
    "tools/adminpack/preview.go",
    "tools/adminpack/preview_test.go",
)


def contents():
    files = {key: read(ROOT, key) for key in SOURCES}
    # Preserve the module path and minimum Go version, omit all site dependencies.
    lines = read(ROOT, "go.mod").decode("utf-8").splitlines()[:3]
    require(len(lines) == 3 and lines[:2] == ["module " + MODULE, ""] and
            re.fullmatch(r"go 1\.\d+\.\d+", lines[2]), "Review module header before exporting")
    files["go.mod"] = ("\n".join(lines) + "\n").encode("ascii")
    files["README.md"] = read(ROOT, "tools/adminpack/README.md").replace(b"](../../", b"](")
    files["verify.py"] = read(ROOT, "tools/sourcekit/verify.py")
    return archive.archive(files, kind="admin")


def export(output):
    return archive.export(output, "CampusOS-Admin-Plugins-v1", contents())


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("--out", type=Path, default=ROOT / "build/admin-plugins")
    print(json.dumps(export(cli.parse_args().out), sort_keys=True))
