"""Check the local, reproducible delivery inventory without invoking a compiler."""
from hashlib import sha256
from pathlib import Path
from tempfile import TemporaryDirectory
import unittest

from .catalog import KITS, export, receipt


class SourceKitCatalog(unittest.TestCase):
    def test_repeatable_and_refuses_changed_content(self):
        with TemporaryDirectory(prefix="campusos-kits-") as area:
            output = Path(area) / "交付 目录"
            original = export(output).read_bytes()
            self.assertEqual(export(output).read_bytes(), original)
            lines = original.decode("ascii").splitlines()
            self.assertEqual(len(lines), 4)
            self.assertEqual(len(list(output.rglob("*.zip"))), 4)
            for (directory, prefix, _), line in zip(KITS, lines, strict=True):
                digest, path = line.split("  ")
                self.assertEqual(path, f"{directory}/{prefix}-{digest[:12]}.zip")
                data = (output / path).read_bytes()
                self.assertEqual(digest, sha256(data).hexdigest())
            info = {"sha256": digest, "file": Path(path).name, "bytes": len(data)}
            (output / path).write_bytes(b"changed")
            with self.assertRaises(ValueError):
                receipt(output, directory, prefix, info)
            with self.assertRaises(ValueError):
                receipt(output, directory, "other", info)
            self.assertEqual((output / path).read_bytes(), b"changed")
