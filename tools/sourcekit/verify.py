"""Check an extracted source kit before restoring or building."""
import argparse
from hashlib import sha256
from pathlib import Path
import os
import re
import stat
import sys


MANIFEST = "SHA256SUMS"
LIMIT = 4 << 20
BANNED = {"con", "prn", "aux", "nul", *(f"{p}{i}" for p in ("com", "lpt") for i in range(1, 10))}


def require(ok, message):
    if not ok:
        raise ValueError(message)


def name_valid(name):
    return all(re.fullmatch(r"[A-Za-z0-9_-][A-Za-z0-9_.-]*", part) and
               not part.endswith(".") and part.split(".")[0].lower() not in BANNED
               for part in name.split("/"))


def plain(path, directory=False):
    info = path.lstat()
    test = stat.S_ISDIR if directory else stat.S_ISREG
    require(test(info.st_mode) and not (getattr(info, "st_file_attributes", 0) & stat.FILE_ATTRIBUTE_REPARSE_POINT),
            "Unexpected link or file type in source tree")
    if not directory:
        require(0 < info.st_size <= LIMIT, "Unexpected source file size")


def read(root, name):
    require(name_valid(name), "Invalid source name")
    entry = root
    for part in name.split("/"):
        plain(entry, True)
        entry /= part
    plain(entry)
    data = entry.read_bytes()
    require(0 < len(data) <= LIMIT, "Unexpected source file size")
    return data


# Both the exporter and the clean-room verifier use these audience limits.
# Exporters additionally enumerate every input instead of scanning directories.
COMMON = {"verify.py", "README.md", "LICENSE"}
REQUIRED = {
    "desktop": {"tests/windows/accept.ps1", "apps/windows/CampusOS.sln",
                "contracts/http/personal-v1.openapi.json"},
    "plugin": {"tools/clientpack/ClientPack.csproj", "global.json", "tests/windows/author.py",
               "sdk/windows-plugins/template/plugin.wat", "Notices/Wasmtime.txt"},
    "personal": {"contracts/http/personal-v1.openapi.json", "contracts/http/examples/personal-v1/access_check.py",
                 "tools/personalapi/generate.py", "tests/personal/transport.py",
                 "sdk/personal-api/dotnet/CampusOS.Personal/CampusOS.Personal.csproj"},
    "admin": {"go.mod", "tools/adminpack/main.go", "sdk/admin-plugins/manifest.go",
              "sdk/strictjson/decode.go", "plugins/admin/review-hints/manifest.json",
              "contracts/admin-plugins/manifest.v1.schema.json", "contracts/admin-plugins/envelope.v1.schema.json"},
}
PREFIXES = {
    "desktop": ("apps/windows/", "tests/windows/", "tools/clientpack/", "deploy/windows/",
                "sdk/personal-api/dotnet/", "sdk/windows-plugins/", "plugins/windows/tag-digest/",
                "contracts/http/examples/personal-v1/"),
    "plugin": ("contracts/windows-plugins/", "sdk/windows-plugins/", "plugins/windows/tag-digest/", "tools/clientpack/"),
    "personal": ("contracts/http/examples/personal-v1/", "sdk/personal-api/dotnet/", "tests/personal/", "tools/personalapi/"),
    "admin": ("contracts/admin-plugins/", "plugins/admin/review-hints/", "sdk/admin-plugins/", "sdk/strictjson/",
              "tools/adminpack/"),
}
EXTENSIONS = {
    "desktop": {".cs", ".csproj", ".sln", ".props", ".xaml", ".json", ".xml", ".wat",
                ".ico", ".png", ".ps1", ".py", ".md", ".LICENSE"},
    "plugin": {".cs", ".csproj", ".props", ".json", ".md", ".wat"},
    "personal": {".cs", ".csproj", ".props", ".json", ".md", ".py"},
    "admin": {".go", ".json"},
}


def allowed(name, kind):
    if not name_valid(name) or kind not in REQUIRED:
        return False
    if name in COMMON or name in REQUIRED[kind]:
        return True
    path = Path(name)
    if kind == "desktop" and name.startswith("apps/windows/src/Vault/"):
        return len(path.parts) == 5 and (path.suffix in {".cs", ".csproj"} or path.name == "packages.lock.json")
    return (name.startswith(PREFIXES[kind]) and path.suffix in EXTENSIONS[kind] and
            not {"obj", "bin", "build", "node_modules", "data", "profiles", "vault"} &
            {part.casefold() for part in path.parts})


def check_names(names, kind):
    require(kind in REQUIRED and (COMMON | REQUIRED[kind]) <= names, "Incomplete source kit")
    require(all(allowed(n, kind) for n in names), "Unexpected input in " + kind + " source kit")


def verify(root, *, kind="desktop"):
    manifest = read(root, MANIFEST).decode("ascii")
    expected = {}
    for line in manifest.splitlines():
        digest, _, name = line.partition("  ")
        require(re.fullmatch("[a-f0-9]{64}", digest) and name_valid(name), "Invalid checksum row")
        require(name not in expected, "Duplicate checksum row")
        expected[name] = digest
    names = [*expected, MANIFEST]
    require(len(set(s.casefold() for s in names)) == len(names), "Windows path collision")
    check_names(expected.keys(), kind)
    found = set()
    parents = {str(p).replace("\\", "/") for n in names for p in Path(n).parents}

    def fail(error):
        raise error

    for base, folders, files in os.walk(root, onerror=fail):
        for folder in folders:
            child = Path(base, folder)
            plain(child, True)
            require(child.relative_to(root).as_posix() in parents, "Unexpected directory, check a clean extraction")
        for file in files:
            name = Path(base, file).relative_to(root).as_posix()
            if name == MANIFEST:
                continue
            require(name in expected, "Unexpected file, check a clean extraction")
            require(sha256(read(root, name)).hexdigest() == expected[name], "Changed source: " + name)
            found.add(name)
    require(found == expected.keys(), "Missing source file")
    return len(expected)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    kind = parser.add_mutually_exclusive_group()
    for name, label in (("personal", "personal API"), ("plugin", "personal plugin"), ("admin", "admin plugin")):
        kind.add_argument("--" + name, dest="audience", action="store_const", const=name,
                          help="Expect the " + label + " source kit")
    parser.set_defaults(audience="desktop")
    options = parser.parse_args()
    try:
        count = verify(Path(__file__).resolve().parent, kind=options.audience)
        print(f"Verified {count} source files")
    except (ValueError, OSError) as error:
        print(f"Source verification failed: {error}", file=sys.stderr)
        sys.exit(1)
