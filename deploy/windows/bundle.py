"""Build input for MakeAppx and verify the packed payload without extracting it.

Verification here checks the expected content. Windows still verifies Authenticode
and the pinned signing identity before deployment.
"""
import argparse
import base64
import hashlib
import json
from pathlib import Path
from xml.etree import ElementTree
import zipfile
from bundle_layout import NAME, digest, manifest, prepare, require

BLOCKMAP = "AppxBlockMap.xml"
SIGNATURE = "AppxSignature.p7x"
TYPES = "[Content_Types].xml"
ALGORITHM = "http://www.w3.org/2001/04/xmlenc#sha256"
BLOCK = 65536


def verify(msix, report, signed):
    expected = report["sha256"]
    require(report["identity"] == NAME and report["arch"] == "x64" and report["format"] == 1, "Wrong identity")
    xml = manifest(report["version"], report["publisher"])
    require(expected.get("AppxManifest.xml") == hashlib.sha256(xml).hexdigest(), "Unexpected manifest identity")
    require(0 < msix.stat().st_size < 512 << 20, "Unexpected package size")
    with zipfile.ZipFile(msix) as archive:
        entries = archive.infolist()
        actual = {entry.filename for entry in entries}
        require(len({name.lower() for name in actual}) == len(entries), "Duplicate package entry")
        allowed = set(expected) | {TYPES, BLOCKMAP}
        if signed:
            allowed.add(SIGNATURE)
        require(actual == allowed, "Unexpected or missing package entries")
        require(sum(e.file_size for e in entries) < 512 << 20 and
                all(not e.is_dir() and not e.flag_bits & 1 and 0 < e.file_size <= 96 << 20 for e in entries),
                "Oversized or invalid package entries")
        require(archive.getinfo(BLOCKMAP).file_size <= 4 << 20, "Unexpected block map size")
        blockmap = ElementTree.fromstring(archive.read(BLOCKMAP))
        require(blockmap.tag == "{http://schemas.microsoft.com/appx/2010/blockmap}BlockMap" and
                blockmap.get("HashMethod") == ALGORITHM, "Require a SHA-256 block map")
        checked = set()
        for entry in blockmap.findall("{*}File"):
            name = entry.get("Name", "").replace("\\", "/")
            require(name in expected and name not in checked, "Unexpected file in block map")
            size = archive.getinfo(name).file_size
            require(int(entry.attrib["Size"]) == size, "Size mismatch " + name)
            hashes = entry.findall("{*}Block")
            require(len(hashes) == (size + BLOCK - 1) // BLOCK, "Missing file blocks")
            sha = hashlib.sha256()
            with archive.open(name) as content:
                for item in hashes:
                    block = content.read(BLOCK)
                    sha.update(block)
                    require(base64.b64decode(item.attrib["Hash"], validate=True) == hashlib.sha256(block).digest(),
                            "Damaged block " + name)
                require(not content.read(1), "Unexpected file tail")
            require(sha.hexdigest() == expected[name], "Unexpected bytes in " + name)
            checked.add(name)
        require(checked == set(expected), "Incomplete block map")
        if signed:
            require(archive.getinfo(SIGNATURE).file_size < 4 << 20 and archive.read(SIGNATURE).startswith(b"PKCX"),
                    "Missing native package signature")
    return digest(msix)


def main():
    cli = argparse.ArgumentParser(description=__doc__)
    modes = cli.add_subparsers(dest="mode", required=True)
    layout = modes.add_parser("prepare")
    layout.add_argument("--app", required=True, type=Path)
    layout.add_argument("--layout", required=True, type=Path)
    layout.add_argument("--inventory", required=True, type=Path)
    layout.add_argument("--version", required=True)
    layout.add_argument("--publisher", required=True)
    check = modes.add_parser("verify")
    check.add_argument("--inventory", required=True, type=Path)
    check.add_argument("--msix", required=True, type=Path)
    check.add_argument("--signed", action="store_true", help="Require the signature entry as well as the content")
    args = cli.parse_args()
    if args.mode == "prepare":
        require(not args.inventory.exists(), "Use a fresh inventory path")
        report = prepare(args.app, args.layout, args.version, args.publisher)
        with args.inventory.open("x", encoding="utf-8", newline="\n") as output:
            json.dump(report, output, sort_keys=True, indent=2, ensure_ascii=False)
            output.write("\n")
        print(f"Desktop layout {report['version']} · {len(report['sha256'])} files")
    else:
        report = json.loads(args.inventory.read_bytes())
        print("sha256=" + verify(args.msix, report, args.signed))


if __name__ == "__main__":
    main()
