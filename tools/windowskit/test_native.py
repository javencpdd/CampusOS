"""Synthetic checks for evidence parsing only. Never create native acceptance artifacts."""
from hashlib import sha256
import json
from pathlib import Path
import struct
import subprocess
import sys
from tempfile import TemporaryDirectory
import unittest
import zlib

sys.path.insert(0, str(Path(__file__).resolve().parents[2] / "tests/windows"))
from native_report import ISOLATION, MEMORY, SCREENS, decode, inspect, png, program, validate_plugin, validate_reading
from plugin_flow import STEPS
from reading import EXPECTED


def chunk(name, payload):
    return struct.pack(">I", len(payload)) + name + payload + struct.pack(">I", zlib.crc32(name + payload))


def picture(width, dark):
    height = 410
    header = struct.pack(">IIBBBBB", width, height, 8, 0, 0, 0, 0)
    scan = b"\0" + (b"\x11" if dark else b"\xfe") * width
    return (b"\x89PNG\r\n\x1a\n" + chunk(b"IHDR", header)
            + chunk(b"IDAT", zlib.compress(scan * height)) + chunk(b"IEND", b""))


class NativeReportChecks(unittest.TestCase):
    run_id = "1" * 32
    digest = sha256(b"sample").hexdigest()

    def setUp(self):
        self.plugin = dict(scenario="native-plugin", run=self.run_id, restricted=True, reviews=6,
                           peakWorkerCommitBytes=300, packageSha256=self.digest)
        self.reading = dict(scenario="native-reading", run=self.run_id, declinedRequests=0, approvedRequests=1,
                            localDrafts=1, offlineReopened=True, deviceDisconnected=True)

    def test_receipt_requires_native_run_and_worker(self):
        validate_plugin(self.plugin, self.run_id, self.digest)
        for key, value in (("scenario", "portable"), ("run", "2" * 32), ("restricted", False),
                           ("restricted", "true"), ("peakWorkerCommitBytes", 0), ("packageSha256", "e" * 64),
                           ("peakWorkerCommitBytes", MEMORY + 1), ("peakWorkerCommitBytes", True),
                           ("reviews", 5), ("unexpected", "data")):
            with self.subTest(key=key), self.assertRaises(SystemExit):
                validate_plugin(self.plugin | {key: value}, self.run_id, self.digest)
        with self.assertRaises(SystemExit):
            decode(b'{"ok":false,"ok":true}')

    def test_measured_reading(self):
        validate_reading(self.reading, self.run_id)
        for key, value in (("declinedRequests", 1), ("approvedRequests", 2), ("approvedRequests", True),
                           ("deviceDisconnected", 1), ("localDrafts", 0), ("offlineReopened", False)):
            with self.subTest(key=key), self.assertRaises(SystemExit):
                validate_reading(self.reading | {key: value}, self.run_id)

    def test_portable_driver_cannot_write_a_native_receipt(self):
        with TemporaryDirectory() as area:
            portable = Path(area) / "CampusOS.Checks.exe"
            portable.touch()
            for expected in ("CampusOS.Isolation.exe", "CampusOS.WindowChecks.exe"):
                with self.assertRaises(SystemExit):
                    program(portable, expected)

    def test_invalid_screenshots(self):
        sample = picture(700, False)
        self.assertEqual(png(sample), (700, 410))
        for data in (b"", sample[:-2], sample + b"extra", picture(649, False),
                     sample[:42] + bytes([sample[42] ^ 1]) + sample[43:]):
            with self.assertRaises((ValueError, SystemExit)):
                png(data)

    def test_clean_or_mixed_set(self):
        with TemporaryDirectory(prefix="cos-test-report-") as area:
            base = Path(area)
            root = base / "proof"
            root.mkdir()
            sample = base / "input"
            sample.write_bytes(b"sample")
            docs = {
                "isolation.json": dict(scenario="native-isolation", run=self.run_id, os="10.0.22000", arch="X64",
                                       runtime=".NET 10.0.0", elevated=False, peakWorkerCommitBytes=8,
                                       peakHostWorkingSet=80, elapsedMs=2, **dict.fromkeys(ISOLATION, True)),
                "appearance.json": dict(run=self.run_id, highContrast=False, light=True, dark=True, system=True,
                                        separateProfiles=True, lockedRestored=True),
                "plugin-flow.json": dict(**self.plugin, operations=STEPS, signed=True, separateScope=True,
                                         revoked=True, withdrawnHidden=True, forumUnchanged=True),
                "reading.json": dict(**self.reading, operations=sorted(EXPECTED), forumUnchanged=True),
            }
            for name, obj in docs.items():
                (root / name).write_bytes(json.dumps(obj).encode())
            for name in SCREENS:
                (root / name).write_bytes(picture(1100 if "1180" in name else 770, "dark" in name))

            def read_set():
                return inspect(root, self.run_id, sample, STEPS, EXPECTED)

            result = read_set()
            self.assertEqual(result["screenshots"], 21)
            self.assertEqual(len(result["sha256"]), 25)
            command = [sys.executable, "-B", Path(__file__).resolve().parents[2] / "tests/windows/native_report.py",
                       root, self.run_id, sample]
            inputs = base / "tested-inputs.json"
            inputs.write_bytes(b"synthetic inputs")
            saved = base / "test-index.json"
            saved.write_bytes(subprocess.check_output(command))
            subprocess.run(command + ["--against", saved], stdout=subprocess.PIPE, check=True)
            inputs.write_bytes(b"different inputs")
            self.assertNotEqual(subprocess.run(command + ["--against", saved], capture_output=True).returncode, 0)
            inputs.write_bytes(b"synthetic inputs")
            # An individually valid replacement must still fail the original inventory.
            screen = root / "offline.png"
            screen.write_bytes(picture(770, True))
            changed = subprocess.run(command + ["--against", saved], capture_output=True)
            self.assertNotEqual(changed.returncode, 0)
            self.assertIn(b"differs from the saved index", changed.stderr)
            screen.write_bytes(picture(770, False))
            for name, wrong in (
                ("appearance.json", {"run": "0" * 32}),
                ("isolation.json", {"elevated": True}),
                ("isolation.json", {"childDenied": "true"}),
                ("plugin-flow.json", {"operations": []}),
                ("reading.json", {"forumUnchanged": False}),
            ):
                path = root / name
                path.write_bytes(json.dumps(docs[name] | wrong).encode())
                with self.assertRaises(SystemExit):
                    read_set()
                path.write_bytes(json.dumps(docs[name]).encode())
            (root / "extra").touch()
            with self.assertRaises(SystemExit):
                read_set()
            (root / "extra").unlink()
            (root / "plugins-860-dark.png").write_bytes(picture(770, False))
            with self.assertRaises(SystemExit):
                read_set()
            (root / "appearance.json").write_bytes(json.dumps(dict(docs["appearance.json"], highContrast=True)).encode())
            self.assertTrue(read_set()["highContrast"])
            (root / "summary.png").unlink()
            with self.assertRaises(SystemExit):
                read_set()
