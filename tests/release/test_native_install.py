"""Exercise the Linux release layout without touching a running installation."""
import hashlib
import json
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest

SCRIPT = Path(__file__).resolve().parents[2] / "deploy/native/modular/releases.py"


def sha(file):
    return hashlib.sha256(file.read_bytes()).hexdigest()


def program(base, label):
    revision = hashlib.sha256(label.encode()).hexdigest()
    source = base / label
    files = {"bin/server": label, "bin/campusosctl": label, "admin/index.html": label,
             "web/index.html": label, "release.json": json.dumps({
                 "format": 1, "revision": revision, "tools": {"platform": "linux-amd64"}})}
    for name, data in files.items():
        path = source / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(data)
    manifest = source / "MANIFEST.sha256"
    manifest.write_text("".join(f"{sha(source / name)}  {name}\n" for name in sorted(files)))
    return source, revision, sha(manifest)


class InstallTest(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.base = Path(tmp.name).resolve()
        self.prefix = self.base / "opt"
        self.current = self.prefix / "current"
        self.first = program(self.base, "first")
        self.second = program(self.base, "second")

    def switch(self, *args, good=True):
        result = subprocess.run([sys.executable, SCRIPT, "--prefix", self.prefix, *args],
                                capture_output=True, text=True, timeout=10)
        self.assertEqual(result.returncode == 0, good, result.stderr)
        return result.stdout.strip()

    def install(self, spec, good=True):
        folder, revision, digest = spec
        output = self.switch("install", folder, "--manifest", digest, good=good)
        if good:
            self.assertEqual(output, revision)

    def select(self, previous, spec, good=True):
        _, revision, digest = spec
        self.switch("select", revision, "--from", previous, "--manifest", digest, good=good)

    def test_program_switch_and_stale_selector(self):
        self.install(self.first)
        self.install(self.first)
        self.install(self.second)
        self.assertFalse(self.current.exists())
        self.select("none", self.first)
        self.select("none", self.second, False)
        self.select(self.first[1], self.second)
        self.select(self.first[1], self.first, False)
        self.assertEqual((self.current / "web/index.html").read_text(), "second")
        self.select(self.second[1], self.first)
        self.assertEqual((self.current / "bin/server").stat().st_mode & 0o777, 0o555)
        self.assertEqual((self.current / "admin/index.html").stat().st_mode & 0o777, 0o444)

    def test_refuse_unexpected_input_and_changed_installation(self):
        self.install(self.first)
        self.select("none", self.first)
        source, rev, digest = self.second
        self.switch("install", source, "--manifest", "0" * 64, good=False)
        link = source / "extra"
        link.symlink_to(self.current)
        self.install(self.second, False)
        link.unlink()
        self.install(self.second)
        changed = self.prefix / "releases" / rev / "web/index.html"
        changed.chmod(0o644)
        changed.write_text("changed")
        self.install(self.second, False)
        self.switch("select", rev, "--from", self.first[1], "--manifest", digest, good=False)
        self.assertEqual((self.current / "web/index.html").read_text(), "first")

    def test_block_foreign_directories(self):
        self.prefix.mkdir(mode=0o755)
        self.current.mkdir()
        self.install(self.first)
        self.select("none", self.first, False)
        self.assertFalse(self.current.is_symlink())
        self.prefix.chmod(0o777)
        self.install(self.second, False)


if __name__ == "__main__":
    unittest.main()
