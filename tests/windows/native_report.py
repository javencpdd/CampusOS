"""Validate the output of one Windows session before any candidate signing."""
import argparse
from hashlib import sha256
import json
from pathlib import Path
import re
import stat
import struct
import sys
import zlib

from layout import require, x64


MEMORY = 384 << 20
ISOLATION = ("dpapi", "emptyCapabilities", "canaryDenied", "networkDenied", "childDenied",
             "cleanEnvironment", "jobCloseKilled", "fuel", "deadline", "wasmEcho", "tagDigest")
SCREENS = [f"{page}-{width}{suffix}.png" for width in (860, 1180) for page in ("desktop", "plugins", "models")
           for suffix in ("", "-dark")] + [name + ".png" for name in (
               "review", "device-review", "copy-post", "copy-document", "reading", "model-confirm", "summary",
               "offline", "plugin-recovery")]
FILES = {"isolation.json", "plugin-flow.json", "reading.json", "appearance.json", *SCREENS}


def program(path, name):
    require(sys.platform == "win32" and sys.getwindowsversion().build >= 22000, "Native Windows session required")
    exe = Path(path).resolve(strict=True)
    require(exe.name == name, "Unexpected native test executable")
    x64(exe)
    return exe


def unique(pairs):
    require(len(dict(pairs)) == len(pairs), "Duplicate native report property")
    return dict(pairs)


def decode(data):
    require(0 < len(data) <= 16384, "Missing or oversized native result")
    obj = json.loads(data.decode("utf-8-sig"), object_pairs_hook=unique)
    require(type(obj) is dict, "Invalid native result")
    return obj


def check(obj, expected, metrics=()):
    require(obj.keys() == expected.keys() | set(metrics), "Missing or unexpected native result fields")
    for key, value in expected.items():
        require(type(obj[key]) is type(value) and obj[key] == value, "Unexpected native result for " + key)
    for key in metrics:
        require(type(obj[key]) is int and obj[key] > 0, "Invalid measurement for " + key)
    require(obj.get("peakWorkerCommitBytes", 0) <= MEMORY, "Worker exceeded its memory limit")


def validate_plugin(proof, run, digest, extra=None):
    check(proof, dict(run=run, scenario="native-plugin", packageSha256=digest, reviews=6, restricted=True,
                      **(extra or {})), ("peakWorkerCommitBytes",))


def validate_reading(proof, run, extra=None):
    check(proof, dict(run=run, scenario="native-reading", declinedRequests=0, approvedRequests=1, localDrafts=1,
                      deviceDisconnected=True, offlineReopened=True, **(extra or {})))


def png(data):
    require(data.startswith(b"\x89PNG\r\n\x1a\n"), "Expected WPF PNG")
    offset = 8
    size = None
    pixels = False
    while offset + 12 <= len(data):
        length, name = struct.unpack_from(">I4s", data, offset)
        start = offset + 8
        end = start + length
        require(end + 4 <= len(data) and zlib.crc32(data[start-4:end]) == struct.unpack_from(">I", data, end)[0],
                "Damaged or truncated PNG")
        if not size:
            require(name == b"IHDR" and length == 13, "Invalid PNG header")
            width, height = struct.unpack_from(">II", data, start)
            require(650 <= width <= 4096 and 410 <= height <= 4096, "Unexpected WPF capture size")
            size = (width, height)
        elif name == b"IDAT":
            pixels |= length > 0
        elif name == b"IEND":
            require(pixels and length == 0 and end + 4 == len(data), "Incomplete window capture")
            return size
        else:
            require(name != b"IHDR", "Duplicate PNG header")
        offset = end + 4
    raise ValueError("Incomplete PNG")


def read(path):
    info = path.lstat()
    require(stat.S_ISREG(info.st_mode) and not getattr(info, "st_file_attributes", 0) & stat.FILE_ATTRIBUTE_REPARSE_POINT
            and 0 < info.st_size <= 16 << 20, "Unexpected native result file")
    return path.read_bytes()


def inspect(root, run, package, steps, reading_operations):
    require(re.fullmatch("[a-f0-9]{32}", run) and {p.name for p in root.iterdir()} == FILES,
            "Incomplete or mixed native acceptance folder")
    sums, sizes, reports = {}, {}, {}
    for name in sorted(FILES):
        data = read(root / name)
        sums[name] = sha256(data).hexdigest()
        if name.endswith(".png"):
            sizes[name] = png(data)
        else:
            reports[name] = decode(data)
    isolation = reports["isolation.json"]
    os_version, runtime = isolation.get("os"), isolation.get("runtime")
    require(type(os_version) is str and re.fullmatch(r"10\.0\.\d+(\.\d+)?", os_version)
            and int(os_version.split(".")[2]) >= 22000 and type(runtime) is str and runtime.startswith(".NET 10."),
            "Unexpected OS or runtime")
    check(isolation, dict(run=run, scenario="native-isolation", os=os_version, runtime=runtime, arch="X64",
                          elevated=False, **dict.fromkeys(ISOLATION, True)),
          ("peakWorkerCommitBytes", "peakHostWorkingSet", "elapsedMs"))
    digest = sha256(read(package)).hexdigest()
    validate_plugin(reports["plugin-flow.json"], run, digest, dict(operations=steps, signed=True, separateScope=True,
                    revoked=True, withdrawnHidden=True, forumUnchanged=True))
    validate_reading(reports["reading.json"], run, dict(operations=sorted(reading_operations), forumUnchanged=True))
    high = reports["appearance.json"].get("highContrast")
    require(type(high) is bool, "Unknown high contrast state")
    check(reports["appearance.json"], dict(run=run, highContrast=high, light=True, dark=True, system=True,
                                            separateProfiles=True, lockedRestored=True))
    for page in ("desktop", "plugins", "models"):
        for width in (860, 1180):
            light, dark = (f"{page}-{width}{suffix}.png" for suffix in ("", "-dark"))
            require(sizes[light] == sizes[dark] and (high or sums[light] != sums[dark]), "Missing palette pair")
        require(sizes[f"{page}-860.png"][0] < sizes[f"{page}-1180.png"][0], "Missing width change")
    return dict(run=run, os=os_version, runtime=runtime, highContrast=high, screenshots=len(sizes),
                sampleSha256=digest, sha256=sums, sizes=sizes)


if __name__ == "__main__":
    from plugin_flow import STEPS
    from staged import INPUTS
    from reading import EXPECTED
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory", type=Path)
    parser.add_argument("run")
    parser.add_argument("sample", type=Path)
    parser.add_argument("--against", type=Path, help="Recheck an existing native-summary.json")
    args = parser.parse_args()
    index = inspect(args.directory, args.run, args.sample, STEPS, EXPECTED)
    index["testedInputsSha256"] = sha256(read(args.directory.parent / INPUTS)).hexdigest()
    # Keep the inventory outside the reviewed directory so verification can be repeated.
    serialized = json.dumps(index, sort_keys=True)
    if args.against:
        require(read(args.against).decode("utf-8-sig").rstrip("\r\n") == serialized,
                "Native evidence differs from the saved index")
        print("Windows test reports and captures match the saved inventory.")
    else:
        print(serialized)
