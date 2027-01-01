"""Cross-pack an unsigned test MSIX with Microsoft's makemsix, then damage a copy."""
import argparse
from pathlib import Path
import json
import shutil
import struct
import subprocess
import sys
import tempfile
from xml.etree import ElementTree
from zipfile import BadZipFile, ZipFile
import zlib
from layout import ROOT

sys.path.insert(0, str(ROOT / "deploy/windows"))
from bundle_layout import prepare, version
from bundle import BLOCKMAP, verify


def run():
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("--tool", type=Path, required=True)
    cli.add_argument("--out", type=Path, required=True)
    cli.add_argument("--version", default="1.0.0.0")
    options = cli.parse_args()
    version(options.version)
    tool = options.tool.resolve(strict=True)
    dest = options.out.resolve()
    dest.mkdir(parents=True, exist_ok=False)
    stage = dest / "checked"
    subprocess.run([sys.executable, "-B", ROOT / "tests/windows/check.py", "--version", options.version,
                    "--out", stage, "--acceptance"], check=True)
    layout = dest / "layout"
    report = prepare(stage / "app", layout, options.version, "CN=CampusOS Offline Test")
    (dest / "inventory.json").write_text(json.dumps(report, indent=2, sort_keys=True) + "\n", encoding="utf-8")
    artifact = dest / "unsigned-test.msix"
    subprocess.run([tool, "pack", "-d", layout, "-p", artifact], check=True)
    sha = verify(artifact, report, False)
    with ZipFile(artifact) as archive:
        blocks = ElementTree.fromstring(archive.read(BLOCKMAP))
        executable = archive.getinfo("CampusOS.Desktop.exe")
    try:
        verify(artifact, report, True)
    except ValueError:
        pass
    else:
        raise AssertionError("Accepted unsigned input for release")
    with tempfile.TemporaryDirectory(prefix="damaged-", dir=dest) as test:
        changed = Path(test) / "changed.msix"
        shutil.copyfile(artifact, changed)
        with changed.open("r+b") as payload:
            payload.seek(executable.header_offset + 26)
            length, extra = struct.unpack("<HH", payload.read(4))
            payload.seek(length + extra + executable.compress_size // 2, 1)
            byte = payload.read(1)
            payload.seek(-1, 1)
            payload.write(bytes([byte[0] ^ 1]))
        try:
            verify(changed, report, False)
        except (BadZipFile, ValueError, zlib.error):
            pass
        else:
            raise AssertionError("Accepted corrupted program")
    result = dict(testVersion=options.version, runtime=report["runtime"], wasmtime=report["wasmtime"],
                  unsignedMsixSha256=sha, msixBytes=artifact.stat().st_size, files=len(report["sha256"]),
                  blocks=len(blocks.findall(".//{*}Block")), changedExecutableRejected=True,
                  signatureEntryRequired=True, nativeAcceptance=False, signed=False)
    evidence = json.dumps(result, indent=2) + "\n"
    (dest / "portable.json").write_text(evidence, encoding="utf-8")
    print(evidence)


if __name__ == "__main__":
    run()
