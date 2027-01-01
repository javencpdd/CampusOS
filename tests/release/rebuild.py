"""Rebuild an externally pinned source archive without a checkout or network."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]


def verify(dist: Path, checksum: str) -> None:
    subprocess.run(["go", "run", "./tools/release", "verify", "--checksum", checksum, str(dist)],
                   cwd=ROOT, check=True)


def rebuild(dist: Path, checksum: str) -> None:
    verify(dist, checksum)
    metadata = json.loads((dist / "runtime/release.json").read_bytes())
    revision = metadata["revision"]
    # pnpm uses a separate content store per filesystem. /tmp can be an
    # empty tmpfs even when the checked-out workspace is fully cached.
    scratch = ROOT / ".cache"
    scratch.mkdir(exist_ok=True)
    with tempfile.TemporaryDirectory(prefix="campusos-rebuild-", dir=scratch) as tmp:
        work = Path(tmp)
        subprocess.run(["tar", "-xzf", dist / "source.tar.gz"], cwd=work, check=True)
        src = work / "source"
        if (src / ".git").exists() or any(src.rglob("node_modules")):
            raise RuntimeError("checkout metadata or dependency tree in source archive")
        output = work / "releases"
        # Build in a fresh, differently named directory using only cached
        # dependencies. The CLI checks every file before running package tools.
        env = dict(os.environ, GOWORK="off", GOPROXY="off", GOFLAGS="-buildvcs=false")
        subprocess.run(["go", "run", "./tools/release", "build", "--offline", "--frozen",
                        revision, "--out", output], env=env, cwd=src, check=True)
        other = output / revision
        for file in ("runtime/MANIFEST.sha256", "SHA256SUMS"):
            first = set((dist / file).read_text().splitlines())
            second = set((other / file).read_text().splitlines())
            if first != second:
                raise RuntimeError(f"different {file} entries: {sorted(first ^ second)[:10]}")
        verify(other, checksum)
        print(f"reproduced revision={revision} checksum={checksum}")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("--checksum", required=True)
    args = parser.parse_args()
    rebuild(args.directory.resolve(strict=True), args.checksum)
