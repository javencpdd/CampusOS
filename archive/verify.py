"""Check the local pre-split archive against the repository's independent index."""
import argparse
import hashlib
import json
from pathlib import Path, PurePosixPath
from zipfile import ZipFile


parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("backup", type=Path)
parser.add_argument("--index", type=Path, required=True)
parser.add_argument("--restore", type=Path, help="create a new directory for the verified files")
args = parser.parse_args()
index = args.index
modes = {}
manifest = json.loads((index / "sources.json").read_text(encoding="utf8"))
checks = {name: digest for digest, name in
          (row.split("  ") for row in (index / "SHA256SUMS").read_text().splitlines())}
if set(checks) != set(manifest):
    raise SystemExit("index mismatch")
files = {}
for name, rows in manifest.items():
    path = args.backup / name
    if path.name != name or hashlib.sha256(path.read_bytes()).hexdigest() != checks[name]:
        raise SystemExit(f"archive mismatch: {name}")
    with ZipFile(path) as z:
        if z.namelist() != [item["path"] for item in rows]:
            raise SystemExit(f"unexpected archive entries: {name}")
        for item in rows:
            raw = item["path"]
            entry = PurePosixPath(raw)
            if (raw != str(entry) or not entry.parts or entry.is_absolute() or ".." in entry.parts
                    or "\\" in raw or ":" in raw or raw in files):
                raise SystemExit(f"invalid entry: {raw}")
            data = z.read(raw)
            if len(data) != item["bytes"] or hashlib.sha256(data).hexdigest() != item["sha256"]:
                raise SystemExit(f"source mismatch: {raw}")
            files[raw] = data
            modes[raw] = 0o700 if item.get("executable") else 0o600
if args.restore:
    args.restore.mkdir(mode=0o700, exist_ok=False)
    for raw, data in files.items():
        target = args.restore / raw
        target.parent.mkdir(parents=True, exist_ok=True)
        with target.open("xb") as f:
            f.write(data)
        target.chmod(modes[raw])
        if target.read_bytes() != data:
            raise SystemExit(f"restore mismatch: {raw}")
print(f"Verified {len(files)} files across {len(manifest)} archives")
