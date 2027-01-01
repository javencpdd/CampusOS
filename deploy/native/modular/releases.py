"""Install and select immutable CampusOS program directories on Linux.

This utility never opens the database or the private instance directory.
The caller is responsible for stopping services and checking compatibility.
"""
import argparse
import contextlib
import fcntl
import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import sys
import tempfile

DIGEST = re.compile(r"[0-9a-f]{64}")
MANIFEST = "MANIFEST.sha256"
REQUIRED = {"release.json", "bin/server", "bin/campusosctl", "web/index.html", "admin/index.html"}


def check(ok, message):
    if not ok:
        raise ValueError(message)


def checksum(path):
    h = hashlib.sha256()
    with path.open("rb") as f:
        for block in iter(lambda: f.read(1024 * 1024), b""):
            h.update(block)
    return h.hexdigest()


def validate(root, expected, installed=False):
    check(root.is_dir() and root.resolve() == root, "expected a real release directory")
    check(DIGEST.fullmatch(expected), "supply the trusted MANIFEST.sha256 digest")
    actual = set()
    for path in root.rglob("*"):
        check(not path.is_symlink(), "links are not supported inside a release")
        if path.is_dir():
            continue
        check(path.is_file(), "unexpected release entry")
        actual.add(path.relative_to(root).as_posix())
    check(REQUIRED | {MANIFEST} <= actual, "incomplete program directory")
    manifest = root / MANIFEST
    check(checksum(manifest) == expected, "unexpected manifest digest")
    checks = {}
    for line in manifest.read_text(encoding="ascii").splitlines():
        value, sep, name = line.partition("  ")
        check(sep and DIGEST.fullmatch(value) and name not in checks, "invalid file list")
        checks[name] = value
    check(set(checks) == actual - {MANIFEST}, "extra or missing release files")
    for name, value in checks.items():
        path = root / name
        check(checksum(path) == value, f"file differs from manifest: {name}")
        if installed:
            mode = 0o555 if name.startswith("bin/") else 0o444
            check(path.stat().st_mode & 0o7777 == mode, f"unexpected installed mode: {name}")
    metadata = json.loads((root / "release.json").read_bytes())
    check(metadata.get("format") == 1 and metadata["tools"]["platform"] == "linux-amd64",
          "unsupported release format or platform")
    revision = metadata["revision"]
    check(isinstance(revision, str) and DIGEST.fullmatch(revision), "invalid source revision")
    return revision, sorted(actual)


def sync_directory(directory):
    fd = os.open(directory, os.O_RDONLY | os.O_DIRECTORY)
    try:
        os.fsync(fd)
    finally:
        os.close(fd)


@contextlib.contextmanager
def locked(prefix):
    check(prefix.is_absolute() and prefix != Path("/") and prefix.resolve() == prefix,
          "prefix must be an absolute dedicated directory without symlinks")
    prefix.mkdir(mode=0o755, parents=True, exist_ok=True)
    releases = prefix / "releases"
    check(not releases.is_symlink(), "releases cannot be a link")
    releases.mkdir(mode=0o755, exist_ok=True)
    for directory in (prefix, releases):
        check(directory.stat().st_mode & 0o022 == 0, "program directories must not be group or world writable")
    fd = os.open(prefix / ".release.lock", os.O_CREAT | os.O_RDWR | os.O_NOFOLLOW, 0o600)
    try:
        fcntl.flock(fd, fcntl.LOCK_EX)
        yield releases
    finally:
        os.close(fd)


def install(prefix, source, expected):
    source = source.absolute()
    check(not prefix.is_relative_to(source), "install outside the distribution directory")
    revision, files = validate(source, expected)
    with locked(prefix) as releases:
        target = releases / revision
        check(not target.is_symlink(), "release cannot be a link")
        if target.exists():
            check(validate(target, expected, True)[0] == revision, "installed revision differs")
            return revision
        with tempfile.TemporaryDirectory(prefix=".stage-", dir=releases) as tmp:
            stage = Path(tmp) / revision
            stage.mkdir(mode=0o755)
            for name in files:
                output = stage / name
                output.parent.mkdir(parents=True, exist_ok=True)
                with (source / name).open("rb") as src, output.open("xb") as dst:
                    shutil.copyfileobj(src, dst)
                    dst.flush()
                    os.fchmod(dst.fileno(), 0o555 if name.startswith("bin/") else 0o444)
                    os.fsync(dst.fileno())
            check(validate(stage, expected, True)[0] == revision, "release changed during installation")
            for directory in sorted((p for p in stage.rglob("*") if p.is_dir()), reverse=True):
                directory.chmod(0o755)
                sync_directory(directory)
            stage.chmod(0o755)
            sync_directory(stage)
            stage.rename(target)
            sync_directory(releases)
    return revision


def select(prefix, revision, previous, expected):
    check(DIGEST.fullmatch(revision), "invalid new revision")
    check(previous == "none" or DIGEST.fullmatch(previous), "invalid previous revision")
    with locked(prefix) as releases:
        target = releases / revision
        check(validate(target, expected, True)[0] == revision, "incorrect revision in target")
        link = prefix / "current"
        if previous == "none":
            check(not os.path.lexists(link), "current is already set")
        else:
            check(link.is_symlink() and os.readlink(link) == "releases/" + previous,
                  "current does not match the expected previous revision")
        with tempfile.TemporaryDirectory(prefix=".select-", dir=prefix) as tmp:
            staged = Path(tmp) / "current"
            staged.symlink_to("releases/" + revision)
            staged.replace(link)
            sync_directory(prefix)
    return revision


def main():
    os.umask(0o022)
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--prefix", type=Path, default=Path("/opt/campusos"))
    commands = parser.add_subparsers(required=True, dest="command")
    add = commands.add_parser("install")
    add.add_argument("directory", type=Path)
    add.add_argument("--manifest", required=True)
    use = commands.add_parser("select")
    use.add_argument("revision")
    use.add_argument("--from", dest="previous", required=True)
    use.add_argument("--manifest", required=True)
    args = parser.parse_args()
    if args.command == "install":
        print(install(args.prefix, args.directory, args.manifest))
    else:
        print(select(args.prefix, args.revision, args.previous, args.manifest))


if __name__ == "__main__":
    try:
        main()
    except (ValueError, OSError, KeyError, TypeError) as exc:
        sys.exit(f"release not selected: {exc}")
