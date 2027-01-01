"""Shared fixture for isolated, externally pinned release rehearsals."""
import hashlib
import json
from pathlib import Path
import re
import subprocess
from time import monotonic, sleep

from rebuild import verify


def require(condition, reason):
    if not condition:
        raise RuntimeError(reason)


def wait_for(probe, what, seconds=30):
    end = monotonic() + seconds
    while True:
        value = probe()
        if value:
            return value
        if monotonic() >= end:
            raise RuntimeError(f"timeout waiting for {what}")
        sleep(0.1)


def digest(path):
    sha = hashlib.sha256()
    with path.open("rb") as stream:
        for block in iter(lambda: stream.read(1024 * 1024), b""):
            sha.update(block)
    return sha.hexdigest()


def invoke(argv, *, cwd=None, env=None, stdin="", good=True, timeout=90):
    # Never dump arguments, input, output or process environments on failure.
    result = subprocess.run(argv, cwd=cwd, env=env, timeout=timeout, input=stdin,
                            text=True, capture_output=True)
    require((result.returncode == 0) == good, f"{Path(argv[0]).name} gave unexpected exit {result.returncode}")
    return result.stdout if good else result.stderr


class Candidate:
    def __init__(self, directory, checksum):
        self.path = Path(directory).resolve(strict=True)
        verify(self.path, checksum)
        self.checksum = checksum
        self.runtime = self.path / "runtime"
        self.manifest = digest(self.runtime / "MANIFEST.sha256")
        self.meta = json.loads((self.runtime / "release.json").read_bytes())
        self.revision = self.meta["revision"]
        require(re.fullmatch("[0-9a-f]{64}", self.revision), "invalid revision")
        self.migration = self.meta["migration"]

    def unpack(self, destination):
        destination.mkdir(mode=0o700)
        invoke(["tar", "-xzf", self.path / "campusos-linux-amd64.tar.gz"], cwd=destination)
        contents = destination / "campusos"
        require(digest(contents / "MANIFEST.sha256") == self.manifest, "different runtime archive")
        invoke(["sha256sum", "--check", "--quiet", "MANIFEST.sha256"], cwd=contents)
        return contents
