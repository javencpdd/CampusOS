"""Export four separate source kits and atomically record their full digests."""
from hashlib import sha256
import json
from pathlib import Path
import subprocess
import sys
from tempfile import NamedTemporaryFile

from .verify import plain, read, require


ROOT = Path(__file__).resolve().parents[2]
KITS = (
    ("admin-plugins", "CampusOS-Admin-Plugins-v1", ["tools/adminpack/kit.py"]),
    ("personal-api", "CampusOS-Personal-API-v1", ["tools/personalapi/kit.py"]),
    ("windows/plugin-kit", "CampusOS-Personal-Plugins", ["tools/windowskit/export.py", "--plugin"]),
    ("windows/acceptance-kit", "CampusOS-Windows-checks", ["tools/windowskit/export.py"]),
)


def receipt(root, directory, prefix, info):
    digest = info["sha256"]
    name = info["file"]
    require(name == f"{prefix}-{digest[:12]}.zip", "Wrong archive name")
    path = directory + "/" + name
    data = read(root, path)
    require(len(data) == info["bytes"] and sha256(data).hexdigest() == digest, "Digest mismatch")
    return f"{digest}  {path}\n"


def export(output):
    output.mkdir(parents=True, exist_ok=True)
    plain(output, True)
    lines = []
    for directory, prefix, command in KITS:
        target = output
        for part in directory.split("/"):
            target /= part
            target.mkdir(exist_ok=True)
            plain(target, True)
        result = subprocess.check_output([sys.executable, "-B", *command, "--out", str(target.resolve())],
                                         cwd=ROOT)
        lines.append(receipt(output, directory, prefix, json.loads(result)))
    filename = output / "source-kits.sha256"
    with NamedTemporaryFile(dir=output, delete=False) as tmp:
        tmp.write("".join(lines).encode("ascii"))
    try:
        Path(tmp.name).replace(filename)
    finally:
        Path(tmp.name).unlink(missing_ok=True)
    return filename


if __name__ == "__main__":
    print(export(ROOT / "build"))
