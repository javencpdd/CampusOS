"""Prepare a new MSIX content directory from a locked, self-contained publish."""
from pathlib import Path
from xml.etree import ElementTree
from xml.sax.saxutils import escape
import hashlib
import json
import re
import shutil
import stat

HERE = Path(__file__).resolve().parent
ROOT = HERE.parents[1]
WINDOWS = ROOT / "apps/windows"
NAME = "CampusOS.Desktop"
WORKER = "CampusOS.PluginWorker"
SDK_VERSIONS = {"CampusOS.Personal": "1.0.0-dev", "CampusOS.PluginPackages": "1.0.0-dev"}
COMPONENTS = {
    NAME: ("Broker", "Desktop", "Forum", "Models", "Personal", "PluginPackages", "Plugins", "Protocol", "Vault"),
    WORKER: ("PluginWorker", "Protocol"),
}


def require(ok, message):
    if not ok:
        raise ValueError(message)


def version(value):
    parts = value.split(".")
    require(len(parts) == 4 and parts[-1] == "0" and parts[0] != "0" and
            all(re.fullmatch("0|[1-9][0-9]{0,4}", p) and int(p) <= 65535 for p in parts),
            "Use a desktop version of the form major.minor.patch.0 with a positive major")
    return tuple(map(int, parts))


def digest(path):
    with path.open("rb") as f:
        h = hashlib.sha256()
        for block in iter(lambda: f.read(1 << 20), b""):
            h.update(block)
        return h.hexdigest()


def plain(path):
    st = path.lstat()
    require(not path.is_symlink() and not getattr(st, "st_file_attributes", 0) & stat.FILE_ATTRIBUTE_REPARSE_POINT,
            "Links and reparse points are forbidden")


def manifest(release, publisher):
    version(release)
    require(publisher.startswith("CN=") and 3 < len(publisher) <= 512 and publisher == publisher.strip() and
            publisher.isprintable(), "Invalid publisher subject")
    data = (HERE / "AppxManifest.xml").read_text(encoding="utf-8")
    data = data.replace("@VERSION@", release).replace("@PUBLISHER@", escape(publisher, {'"': '&quot;'}))
    result = data.encode("utf-8")
    identity = ElementTree.fromstring(result).find("{*}Identity")
    require(identity.attrib == dict(Name=NAME, Publisher=publisher, ProcessorArchitecture="x64", Version=release),
            "Unexpected package identity")
    return result


def nuget(package, release):
    require(re.fullmatch(r"\d+\.\d+\.\d+", release), "Invalid runtime version")
    folders = json.loads((WINDOWS / "src/PluginWorker/obj/project.assets.json").read_bytes())["packageFolders"]
    for folder in folders:
        candidate = Path(folder) / package.lower() / release
        if candidate.is_dir():
            return candidate
    raise ValueError(f"Missing restored {package} {release}")


def framework(runtime, desktop):
    files = {}
    for name in ["NETCore"] + (["WindowsDesktop"] if desktop else []):
        folder = nuget(f"Microsoft.{name}.App.Runtime.win-x64", runtime)
        for entry in ElementTree.parse(folder / "data/RuntimeList.xml").getroot():
            if name == "WindowsDesktop" and "WPF" not in entry.get("Profile", "").split(";"):
                continue
            source = folder / entry.attrib["Path"]
            dest = Path(entry.get("Culture", "")) / source.name
            require(source.is_relative_to(folder) and ".." not in source.parts, "Invalid runtime entry")
            files[dest.as_posix()] = source
    return files


def approved(app):
    """Exact file set plus byte checks for all third-party runtime packages."""
    runtime = json.loads((app / (NAME + ".runtimeconfig.json")).read_bytes())["runtimeOptions"]["includedFrameworks"]
    require({e["name"] for e in runtime} == {"Microsoft.NETCore.App", "Microsoft.WindowsDesktop.App"} and
            len({e["version"] for e in runtime}) == 1, "Unexpected desktop runtime")
    net = runtime[0]["version"]
    require(net.startswith("10.0."), "Unexpected .NET major")
    desktop = framework(net, True)
    worker = framework(net, False)
    dependencies = json.loads((app / "worker" / (WORKER + ".deps.json")).read_bytes())["libraries"]
    packages = [key for key in dependencies if key.startswith("Wasmtime/")]
    require(len(packages) == 1, "Expected one Wasmtime")
    engine = packages[0].split("/")[1]
    pinned = ElementTree.parse(ROOT / "sdk/windows-plugins/dotnet/Directory.Packages.props").find('.//PackageVersion[@Include="Wasmtime"]')
    require(pinned.attrib["Version"] == f"[{engine}]", "Unpinned worker")
    wasm = nuget("Wasmtime", engine)
    worker["wasmtime.dll"] = wasm / "runtimes/win-x64/native/wasmtime.dll"
    worker["Wasmtime.Dotnet.dll"] = wasm / "lib/net10.0/Wasmtime.Dotnet.dll"
    for component, folder in ((NAME, desktop), (WORKER, worker)):
        for suffix in (".exe", ".deps.json", ".runtimeconfig.json"):
            folder[component + suffix] = None
        for suffix in COMPONENTS[component]:
            folder["CampusOS." + suffix + ".dll"] = None
    desktop.update({"worker/" + path: source for path, source in worker.items()})
    return desktop, net, engine


def scan(base):
    plain(base)
    result = {}
    for entry in base.rglob("*"):
        plain(entry)
        if entry.is_dir():
            continue
        require(entry.is_file(), "Expected plain program files")
        name = entry.relative_to(base).as_posix()
        require(re.fullmatch(r"[a-zA-Z0-9._/-]+", name), "Unrecognized file path")
        result[name] = entry
    require(len({n.lower() for n in result}) == len(result), "Case-insensitive filename collision")
    return result


def check_program(app):
    approved_files, net, engine = approved(app)
    files = scan(app)
    missing = approved_files.keys() - files.keys()
    extra = files.keys() - approved_files.keys()
    require(not missing and not extra, f"Unexpected app layout. Missing {sorted(missing)[:5]}, extra {sorted(extra)[:5]}")
    for name, original in approved_files.items():
        if original:
            require(digest(files[name]) == digest(original), "Runtime mismatch in " + name)
    return files, net, engine


def check_dependencies(component, libraries, release):
    desktop_version = release.removesuffix(".0")
    expected = {"CampusOS." + part for part in COMPONENTS[component]}
    actual = set()
    for item in libraries:
        if not item.startswith("CampusOS."):
            continue
        ident, _, value = item.partition("/")
        if ident.endswith(".Reference"):
            name = ident.removesuffix(".Reference")
            require(name in expected and name not in SDK_VERSIONS and value == release,
                    "Unexpected desktop reference or version")
        else:
            require(value == SDK_VERSIONS.get(ident, desktop_version), "Mixed desktop library versions")
            actual.add(ident)
    require(expected == actual, "Unexpected desktop library set")


def prepare(app, target, release, publisher):
    require(not target.exists(), "Refusing to overwrite a layout")
    xml = manifest(release, publisher)
    files, net, engine = check_program(app)
    for binary in (app / NAME, app / "worker" / WORKER):
        deps = json.loads(binary.with_name(binary.name + ".deps.json").read_bytes())
        check_dependencies(binary.name, deps["libraries"], release)
    for name in ["Square44x44Logo.png", "Square150x150Logo.png", "StoreLogo.png"]:
        files["Assets/" + name] = HERE / "Assets" / name
    core = nuget("Microsoft.NETCore.App.Runtime.win-x64", net)
    ui = nuget("Microsoft.WindowsDesktop.App.Runtime.win-x64", net)
    files.update({
        "Notices/CampusOS.txt": ROOT / "LICENSE",
        "Notices/DotNet.txt": core / "LICENSE.TXT",
        "Notices/DotNet-ThirdParty.txt": core / "THIRD-PARTY-NOTICES.TXT",
        "Notices/WindowsDesktop.txt": ui / "LICENSE",
        "Notices/Wasmtime.txt": HERE / "notices/wasmtime.LICENSE"
    })
    target.mkdir(parents=True, exist_ok=False)
    hashes = {}
    for name, source in sorted(files.items()):
        dest = target / name
        dest.parent.mkdir(parents=True, exist_ok=True)
        plain(source)
        shutil.copyfile(source, dest)
        hashes[name] = digest(dest)
    (target / "AppxManifest.xml").write_bytes(xml)
    hashes["AppxManifest.xml"] = hashlib.sha256(xml).hexdigest()
    return {
        "format": 1, "identity": NAME, "version": release, "arch": "x64", "publisher": publisher,
        "runtime": net, "wasmtime": engine, "sha256": hashes
    }
