"""Portable MSIX policy checks. Never install or sign a test container."""
import base64
import hashlib
import json
from pathlib import Path
import sys
import tempfile
from xml.etree import ElementTree
import zipfile
from layout import ROOT, require

sys.path.insert(0, str(ROOT / "deploy/windows"))
from bundle import ALGORITHM, BLOCK, BLOCKMAP, TYPES, verify
from bundle_layout import NAME, WORKER, check_dependencies, check_program, digest, manifest, prepare, version


def rejects(operation):
    try:
        operation()
    except (ValueError, zipfile.BadZipFile):
        return
    raise AssertionError("Expected desktop release rejection")


def fixture(file, contents):
    # Minimal synthetic block map fixture to exercise the verifier independently
    # of a Windows SDK. This archive is neither installable nor signed.
    root = ElementTree.Element("BlockMap", xmlns="http://schemas.microsoft.com/appx/2010/blockmap", HashMethod=ALGORITHM)
    with zipfile.ZipFile(file, "x") as archive:
        for name, data in contents.items():
            archive.writestr(name, data)
            entry = ElementTree.SubElement(root, "File", Name=name.replace("/", "\\"), Size=str(len(data)))
            for start in range(0, len(data), BLOCK):
                sha = hashlib.sha256(data[start:start + BLOCK]).digest()
                ElementTree.SubElement(entry, "Block", Hash=base64.b64encode(sha).decode())
        archive.writestr(BLOCKMAP, ElementTree.tostring(root))
        archive.writestr(TYPES, b"<Types/>")


def portable(app, release):
    for bad in ("1.0", "0.1.0.0", "1.0.0.1", "1.01.0.0", "1.0.65536.0", "1.2.3-dev", "../1.0.0.0"):
        rejects(lambda: version(bad))
    publisher = "CN=Offline test, O=A & B"
    require(version("1.2.3.0") < version("1.10.0.0"), "Version ordering is lexical")
    rejects(lambda: manifest("1.0.0.0", ""))
    check_program(app)
    with tempfile.TemporaryDirectory(prefix="campusos-msix-check-") as folder:
        base = Path(folder)
        if release:
            report = prepare(app, base / "layout", release, publisher)
            names = report["sha256"]
            require("Notices/Wasmtime.txt" in names and "Assets/StoreLogo.png" in names and
                    "worker/CampusOS.PluginWorker.exe" in names, "Incomplete release layout")
            rejects(lambda: prepare(app, base / "layout", release, publisher))
            deps = json.loads((app / (NAME + ".deps.json")).read_bytes())["libraries"]
            worker = json.loads((app / "worker" / (WORKER + ".deps.json")).read_bytes())["libraries"]
            for sdk in ("CampusOS.PluginPackages", "CampusOS.Personal"):
                changed = {k: v for k, v in deps.items() if not k.startswith(sdk + "/")}
                rejects(lambda: check_dependencies(NAME, changed, release))
                rejects(lambda: check_dependencies(NAME, changed | {sdk + "/9.9.9": {}}, release))
                rejects(lambda: check_dependencies(WORKER, worker | {sdk + "/1.0.0-dev": {}}, release))
            wrong = "2.0.0.0" if release == "1.0.0.0" else "1.0.0.0"
            rejects(lambda: prepare(app, base / "wrong", wrong, publisher))

        # Add unexpected files only to this freshly published test directory.
        for name in ("server.exe", "worker/CampusOS.Vault.dll", "worker/secret.pfx", "plugins/member.cosuser"):
            path = app / name
            path.parent.mkdir(exist_ok=True)
            with path.open("xb") as output:
                output.write(b"unexpected")
            try:
                rejects(lambda: check_program(app))
            finally:
                path.unlink()
                if path.parent.name == "plugins":
                    path.parent.rmdir()
        msix = base / "fixture.msix"
        release = "1.0.0.0"
        files = {"AppxManifest.xml": manifest(release, publisher), "worker/sample.dll": b"data" * 18000}
        report = {"format": 1, "arch": "x64", "version": release, "identity": NAME,
                  "publisher": publisher, "sha256": {k: hashlib.sha256(v).hexdigest() for k, v in files.items()}}
        fixture(msix, files)
        require(verify(msix, report, False) == digest(msix), "MSIX digest mismatch")
        rejects(lambda: verify(msix, report, True))
        for key, wrong in (("version", "2.0.0.0"), ("arch", "x86"), ("identity", "Server"), ("publisher", "CN=Other")):
            rejects(lambda: verify(msix, report | {key: wrong}, False))
        changed = base / "modified.msix"
        fixture(changed, files | {"worker/sample.dll": b"modified"})
        rejects(lambda: verify(changed, report, False))
        extra = base / "extra.msix"
        fixture(extra, files | {"../server.exe": b"forbidden"})
        rejects(lambda: verify(extra, report, False))
        msix.write_bytes(msix.read_bytes().replace(b"datadata", b"bad!data", 1))
        rejects(lambda: verify(msix, report, False))
    print("Desktop allowlist, version, package block map and damage checks passed")
