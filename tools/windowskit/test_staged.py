"""The acceptance host, signing copy and installer must use one build."""
from pathlib import Path
import json
import shutil
import sys
from tempfile import TemporaryDirectory
import unittest

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "tests/windows"))
from staged import INPUTS, ISOLATION_LIBRARIES, SIGNED, check_inventory, hashes, record, verify


class StagedPrograms(unittest.TestCase):
    def setUp(self):
        temp = TemporaryDirectory(prefix="cos-staged-")
        self.addCleanup(temp.cleanup)
        self.base = Path(temp.name)
        self.app = self.base / "app"
        self.worker = self.app / "worker"
        self.worker.mkdir(parents=True)
        for target in (self.app, self.worker):
            (target / "CampusOS.Protocol.dll").write_bytes(b"protocol")
            (target / "WindowsBase.dll").write_bytes(target.name.encode())
        for part in ISOLATION_LIBRARIES:
            (self.app / f"CampusOS.{part}.dll").write_bytes(part.encode())
        (self.app / "CampusOS.Desktop.exe").write_bytes(b"app")
        (self.worker / "CampusOS.PluginWorker.exe").write_bytes(b"worker")
        (self.worker / "wasmtime.dll").write_bytes(b"engine")
        self.iso, self.window = self.base / "isolation", self.base / "window"
        self.iso.mkdir()
        for file in self.app.glob("CampusOS.*.dll"):
            shutil.copyfile(file, self.iso / file.name)
        shutil.copyfile(self.worker / "WindowsBase.dll", self.iso / "WindowsBase.dll")
        (self.iso / "sample.cosuser").write_bytes(b"fixture")
        shutil.copytree(self.app, self.window, ignore=shutil.ignore_patterns("worker"))
        for target, name in ((self.iso, "Isolation"), (self.window, "WindowChecks")):
            for suffix in (".exe", ".dll", ".deps.json", ".runtimeconfig.json"):
                (target / ("CampusOS." + name + suffix)).write_bytes(b"harness")

    def test_mismatched_or_missing_harness_files(self):
        for file in (self.window / "CampusOS.Desktop.exe", self.iso / "CampusOS.Forum.dll",
                     self.iso / "WindowsBase.dll", self.worker / "CampusOS.Protocol.dll"):
            original = file.read_bytes()
            file.write_bytes(b"different version")
            with self.subTest(file=file), self.assertRaises(SystemExit):
                record(self.base)
            file.write_bytes(original)
        (self.window / "CampusOS.WindowChecks.dll").unlink()
        with self.assertRaises(SystemExit):
            record(self.base)
        self.assertFalse((self.base / INPUTS).exists())

    def test_test_inputs_are_bound_to_the_candidate(self):
        record(self.base)
        with self.assertRaises(SystemExit):
            verify(self.base)
        shutil.copytree(self.worker, self.iso / "worker")
        copy = self.base / "for signing"
        shutil.copytree(self.app, copy)
        verify(self.base, unsigned=copy)
        for file in (self.iso / "worker/wasmtime.dll", self.iso / "sample.cosuser",
                     self.window / "CampusOS.WindowChecks.dll", copy / "CampusOS.Desktop.exe"):
            original = file.read_bytes()
            file.write_bytes(b"changed")
            with self.subTest(file=file), self.assertRaises(SystemExit):
                verify(self.base, unsigned=copy)
            file.write_bytes(original)
        # Even a consistent replacement in all three programs changes the saved inventory.
        for target in (self.app, self.window, self.iso):
            (target / "CampusOS.Vault.dll").write_bytes(b"new version")
        with self.assertRaisesRegex(SystemExit, "inputs changed"):
            verify(self.base)

    def test_packaged_program_allows_only_launcher_signing(self):
        record(self.base)
        shutil.copytree(self.worker, self.iso / "worker")
        app = hashes(self.app)
        packaged = app | dict.fromkeys(SIGNED, "f" * 64) | {"AppxManifest.xml": "e" * 64}
        inventory = self.base / "inventory.json"
        inventory.write_bytes(json.dumps({"sha256": packaged}).encode())
        verify(self.base, inventory=inventory)
        for name in (*SIGNED, "CampusOS.Forum.dll", "worker/wasmtime.dll", "unexpected.dll", "Assets/extra.exe"):
            with self.subTest(name=name), self.assertRaises(SystemExit):
                check_inventory(app, packaged | {name: app[name] if name in SIGNED else "1" * 64})
        packaged.pop("CampusOS.Protocol.dll")
        with self.assertRaises(SystemExit):
            check_inventory(app, packaged)
