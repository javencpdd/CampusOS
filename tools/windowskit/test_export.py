"""Exercise source selection, deterministic export and pre-build verification."""
from hashlib import sha256
from io import BytesIO
from pathlib import Path
import re
import os
import sys
import tempfile
import unittest
from zipfile import ZipFile

from export import ROOT, allowed, archive, export
from rebuild import compare
from sourcekit.verify import COMMON, MANIFEST, REQUIRED, check_names, name_valid, read, verify


sys.path.insert(0, str(ROOT / "tests/windows"))
from layout import wpf_temporary


class AcceptanceKitTest(unittest.TestCase):
    def setUp(self):
        temp = tempfile.TemporaryDirectory(prefix="campusos-kit-")
        self.addCleanup(temp.cleanup)
        self.root = Path(temp.name)

    def extract(self):
        raw, total = archive()
        with ZipFile(BytesIO(raw)) as package:
            names = package.namelist()
            self.assertEqual(names, sorted(set(names)))
            self.assertEqual(len(names), total + 1)
            for name in names:
                self.assertTrue(name_valid(name))
                self.assertTrue(allowed(name) or name in {MANIFEST, "README.md", "verify.py"})
                self.assertNotIn(b"PRIVATE KEY-----", package.read(name))
            package.extractall(self.root)
        self.assertEqual(verify(self.root), total)

    def test_wpf_build_intermediates(self):
        desktop = ROOT / "apps/windows/src/Desktop"
        window = ROOT / "apps/windows/tests/WindowChecks"
        self.assertTrue(wpf_temporary(desktop / "Desktop_3hozvtii_wpftmp.csproj"))
        self.assertTrue(wpf_temporary(window / "WindowChecks_21ldfc6f_wpftmp.csproj"))
        for file in (desktop / "Desktop.csproj", desktop / "Desktop_extra_wpftmp.csproj",
                     desktop / "Other_3hozvtii_wpftmp.csproj", window / "WindowChecks_21ldfc6f_wpftmp.cs",
                     desktop.parent / "Forum/Forum_3hozvtii_wpftmp.csproj"):
            self.assertFalse(wpf_temporary(file))

    def test_source_set(self):
        self.extract()
        self.assertTrue((self.root / "apps/windows/src/Vault/ProfileStore.cs").is_file())
        for path in ["apps/web", "apps/admin", "internal", "cmd", "archive", "backups", "data",
                     "contracts/http/admin.openapi.json", "deploy/docker", "apps/windows/src/Desktop/bin"]:
            self.assertFalse((self.root / path).exists())
        # Missing an ordinary source file should fail here, before transfer.
        for project in ("apps/windows/src", "apps/windows/tests", "tools/clientpack",
                        "sdk/personal-api/dotnet/CampusOS.Personal", "sdk/windows-plugins/dotnet"):
            for candidate in (ROOT / project).rglob("*"):
                if {"obj", "bin"} & set(candidate.parts) or candidate.suffix not in {".cs", ".csproj", ".xaml"}:
                    continue
                name = candidate.relative_to(ROOT)
                if wpf_temporary(candidate):
                    self.assertFalse((self.root / name).exists())
                    continue
                self.assertTrue((self.root / name).is_file(), f"Review the new source for inputs.txt: {name}")

    def test_plugin_sources_and_local_docs(self):
        first = export(self.root, plugin=True)
        self.assertEqual(export(self.root, plugin=True), first)
        tree = self.root / "author"
        with ZipFile(self.root / first["file"]) as package:
            for name in package.namelist():
                self.assertTrue(name_valid(name))
                self.assertFalse(name.startswith(("apps/", "deploy/", "sdk/personal-api/", "cmd/", "internal/")))
                self.assertFalse(name.endswith((".dll", ".exe", ".cosuser", ".cosadmin", ".coskey", ".pfx", ".pem")))
                self.assertNotIn(b"PRIVATE KEY-----", package.read(name))
            package.extractall(tree)
        self.assertEqual(verify(tree, kind="plugin"), first["checkedFiles"])
        with self.assertRaises(ValueError):
            verify(tree)
        for directory in ("sdk/windows-plugins/dotnet", "tools/clientpack"):
            for src in (ROOT / directory).rglob("*.cs"):
                if not {"obj", "bin"} & set(src.parts):
                    self.assertTrue((tree / src.relative_to(ROOT)).is_file())
        for md in tree.rglob("*.md"):
            for link in re.findall(r"\]\((?![a-z]+:|#)([^ )]+)\)", md.read_text(encoding="utf-8")):
                target = (md.parent / link.split("#")[0]).resolve()
                self.assertTrue(target.is_relative_to(tree.resolve()) and target.exists(), link)
        (tree / "tools/clientpack/Program.cs").write_bytes(b"changed")
        with self.assertRaises(ValueError):
            verify(tree, kind="plugin")

    def test_acceptance_sources_cannot_replace_plugin_kit(self):
        self.extract()
        with self.assertRaises(ValueError):
            verify(self.root, kind="plugin")

    def test_build_twice_and_refuse_collision(self):
        first = export(self.root)
        self.assertEqual(export(self.root), first)
        path = self.root / first["file"]
        self.assertEqual(sha256(path.read_bytes()).hexdigest(), first["sha256"])
        path.write_bytes(b"existing")
        with self.assertRaises(ValueError):
            export(self.root)
        self.assertEqual(path.read_bytes(), b"existing")

    def test_source_audiences(self):
        for kind in REQUIRED:
            names = REQUIRED[kind] | COMMON
            check_names(names, kind)
            for path in ("internal/main.go", "apps/admin/src/test.ts", "backups/data.json", "tools/clientpack/key.pem"):
                with self.subTest(kind=kind, path=path), self.assertRaises(ValueError):
                    check_names(names | {path}, kind)
            for other in REQUIRED.keys() - {kind}:
                with self.subTest(kind=kind, other=other), self.assertRaises(ValueError):
                    check_names(names | REQUIRED[other], kind)

    def test_rebuild_inventory(self):
        files = {"A.dll": "a" * 64, "worker/B.dll": "b" * 64}
        initial = {"version": "1.0.0.0", "sha256": files}
        other = dict(initial, sha256=dict(reversed(list(files.items()))))
        self.assertEqual(compare(initial, other)["identicalFiles"], 2)
        self.assertEqual(compare(initial, other), compare(other, initial))
        for after in ({"A.dll": files["A.dll"]}, files | {"A.dll": "1" * 64}, files | {"C.dll": "2" * 64}):
            with self.subTest(after=after), self.assertRaisesRegex(ValueError, r"\.dll"):
                compare(initial, dict(other, sha256=after))
        with self.assertRaisesRegex(ValueError, "metadata"):
            compare(initial, dict(other, version="2.0.0.0"))
        with self.assertRaises(ValueError):
            compare({"sha256": {}}, {"sha256": {}})

    def test_changed_missing_and_extra(self):
        self.extract()
        src = self.root / "apps/windows/src/Forum/Accounts.cs"
        original = src.read_bytes()
        src.write_bytes(original + b"\n")
        with self.assertRaises(ValueError):
            verify(self.root)
        src.unlink()
        with self.assertRaises(ValueError):
            verify(self.root)
        src.write_bytes(original)
        (self.root / "Directory.Build.props").write_text("untracked", encoding="ascii")
        with self.assertRaises(ValueError):
            verify(self.root)

    def test_paths_and_controls(self):
        for name in ("../a", "name/./a", "/abs", "C:/user", "a\\b", "AUX.txt", "dir/COM1.cs", "file."):
            self.assertFalse(name_valid(name))
        for name in ("apps/windows/secret.pfx", "apps/windows/key.coskey", "deploy/windows/private.pem",
                     "apps/windows/bin/Local.cs", "apps/windows/obj/Debug/project.assets.json",
                     "apps/windows/profiles/local.json", "apps/windows/src/Vault/secrets.json"):
            self.assertFalse(allowed(name))
        self.extract()
        manifest = self.root / MANIFEST
        body = manifest.read_bytes()
        manifest.write_bytes(body + body)
        with self.assertRaises(ValueError):
            verify(self.root)
        digest, name = body.splitlines()[0].split(b"  ")
        manifest.write_bytes(body + digest + b"  " + name.swapcase() + b"\n")
        with self.assertRaises(ValueError):
            verify(self.root)

    @unittest.skipIf(os.name == "nt", "symlink creation requires an optional Windows privilege")
    def test_link_and_parent_link(self):
        self.extract()
        (self.root / "link").symlink_to(self.root / "README.md")
        with self.assertRaises(ValueError):
            read(self.root, "link")
        (self.root / "library").symlink_to(self.root / "apps", target_is_directory=True)
        with self.assertRaises(ValueError):
            read(self.root, "library/windows/CampusOS.sln")
        with self.assertRaises(ValueError):
            verify(self.root)


if __name__ == "__main__":
    unittest.main()
