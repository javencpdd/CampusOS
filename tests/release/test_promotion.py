"""No real service is restarted. All paths are in an isolated prefix."""
from pathlib import Path
import sys
import unittest
from unittest.mock import Mock

from test_native_install import program, sha
import tempfile
import json

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "deploy/native"))
import promote


def example(root, name, sql="CREATE SCHEMA demo"):
    directory, revision, _ = program(root, name)
    (directory / "migrations").mkdir()
    (directory / "migrations/000001_example.sql").write_text(sql)
    meta = directory / "release.json"
    meta.write_text(json.dumps(dict(json.loads(meta.read_bytes()), migration=1)))
    files = [p for p in directory.rglob("*") if p.is_file() and p.name != "MANIFEST.sha256"]
    manifest = directory / "MANIFEST.sha256"
    manifest.write_text("".join(f"{sha(p)}  {p.relative_to(directory)}\n" for p in sorted(files)))
    return directory, revision, sha(manifest)


class PromotionTest(unittest.TestCase):
    def setUp(self):
        base = tempfile.TemporaryDirectory()
        self.addCleanup(base.cleanup)
        self.root = Path(base.name).resolve()
        self.prefix = self.root / "site"
        old, self.previous, digest = example(self.root, "one")
        promote.releases.install(self.prefix, old, digest)
        promote.releases.select(self.prefix, self.previous, "none", digest)
        self.source, self.new, self.digest = example(self.root, "two")

    def test_restart_and_noop(self):
        restart = Mock()
        for _ in range(2):
            self.assertEqual(promote.promote(self.prefix, self.source, self.digest, restart), self.new)
        restart.assert_called_once()

    def test_recover_failed_start(self):
        restart = Mock(side_effect=[RuntimeError("failed"), None])
        with self.assertRaises(RuntimeError):
            promote.promote(self.prefix, self.source, self.digest, restart)
        self.assertEqual(restart.call_count, 2)
        self.assertEqual((self.prefix / "current").resolve().name, self.previous)

    def test_refuse_changed_sql_with_same_count(self):
        source, _, digest = example(self.root, "three", "CREATE SCHEMA other")
        restart = Mock()
        with self.assertRaises(ValueError):
            promote.promote(self.prefix, source, digest, restart)
        restart.assert_not_called()
        self.assertEqual((self.prefix / "current").resolve().name, self.previous)
