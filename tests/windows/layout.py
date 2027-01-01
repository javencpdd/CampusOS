"""Build-time boundaries between the Windows host, worker and server."""
from pathlib import Path
from xml.etree import ElementTree
import json
import re
import struct

ROOT = Path(__file__).resolve().parents[2]
WINDOWS = ROOT / "apps/windows"
GRAPH = {
    "Plugins": {"Vault", "PluginPackages"},
    "PluginPackages": set(),
    "ClientPack": {"PluginPackages"},
    "Models": {"Vault"},
    "Forum": {"Sdk", "Vault"},
    "Desktop": {"Broker", "Forum", "Vault", "Plugins", "Models"},
    "Broker": {"Protocol", "Plugins", "Forum"},
    "PluginWorker": {"Protocol"},
    "Vault": set(),
    "Protocol": set(),
}


def require(condition, message):
    if not condition:
        raise SystemExit(message)


def wpf_temporary(path):
    # GenerateTemporaryTargetAssembly briefly writes a sibling project while
    # markup is compiled. An export may run concurrently with that build.
    if path.parent not in (WINDOWS / "src/Desktop", WINDOWS / "tests/WindowChecks"):
        return False
    project = re.escape(path.parent.name)
    return re.fullmatch(project + r"_[a-z0-9]{8}_wpftmp\.csproj", path.name) is not None


def sources():
    projects = {p.stem: p for p in (WINDOWS / "src").glob("*/*.csproj") if not wpf_temporary(p)}
    projects["PluginPackages"] = ROOT / "sdk/windows-plugins/dotnet/CampusOS.PluginPackages/CampusOS.PluginPackages.csproj"
    projects["ClientPack"] = ROOT / "tools/clientpack/ClientPack.csproj"
    require(projects.keys() == GRAPH.keys(), "Update and review the Windows dependency policy")
    guest_features = ROOT / "sdk/windows-plugins/dotnet/GuestFeatures.cs"
    for name, project in projects.items():
        tree = ElementTree.parse(project)
        links = {(project.parent / p.attrib["Include"]).resolve() for p in tree.findall(".//ProjectReference")}
        sdk = ROOT / "sdk/personal-api/dotnet/CampusOS.Personal/CampusOS.Personal.csproj"
        expected = {projects[dep] if dep != "Sdk" else sdk for dep in GRAPH[name]}
        require(links == expected, f"Unexpected project dependencies in {name}")
        packages = {p.attrib["Include"] for p in tree.findall(".//PackageReference")}
        require(packages == ({"Wasmtime"} if name in {"PluginWorker", "ClientPack"} else set()), f"Review packages in {name}")
        shared = [(project.parent / p.attrib["Include"]).resolve() for p in tree.findall(".//Compile")]
        allowed = [guest_features] if name in {"PluginWorker", "ClientPack"} else []
        require(not tree.findall(".//Reference") and shared == allowed, "Unexpected shared source in " + name)
        require((project.parent / "packages.lock.json").is_file(), "Missing package lock for " + name)
    for project in ("PluginPackages", "ClientPack"):
        for src in [*projects[project].parent.glob("*.cs"), guest_features]:
            body = src.read_text(encoding="utf-8")
            for term in ("CampusOS.Client.", "CampusOS.Personal", "System.Net", "HttpClient", "DllImport",
                         "LibraryImport", "Linker", "Instantiate", "SetWasiConfiguration", "Module.From", "Module.Deserialize"):
                require(term not in body, f"Host or execution dependency in {project}/{src.name}")
    for src in projects["Models"].parent.glob("*.cs"):
        body = src.read_text(encoding="utf-8")
        for term in ("CampusOS.Personal", "CampusOS.Client.Forum", "CampusOS.Client.Broker",
                     "Slot.Device", "Slot.Connection", "Slot.Plugin", "Slot.PostDraft", "Slot.DocumentDraft"):
            require(term not in body, f"Non-model data in {src.name}")
    for project in ("Protocol", "PluginWorker"):
        for src in projects[project].parent.rglob("*.cs"):
            if "obj" in src.parts or "bin" in src.parts:
                continue
            body = src.read_text(encoding="utf-8")
            for term in ("CampusOS.Personal", "CampusOS.Client.Vault", "CampusOS.Client.Forum",
                         "CampusOS.Client.Broker", "CampusOS.Client.Models", "HttpClient", "SetWasiConfiguration",
                         "DefineWasi", "Module.Deserialize"):
                require(term not in body, f"Forbidden reference {term} in {src.name}")


def x64(path):
    with path.open("rb") as file:
        require(file.read(2) == b"MZ", "Missing PE file header")
        file.seek(60)
        file.seek(struct.unpack("<I", file.read(4))[0])
        require(file.read(6) == b"PE\0\0\x64\x86", f"Expected Windows x64 binary {path.name}")


def published(path):
    worker = path / "worker"
    require({p.name for p in path.glob("CampusOS.*.dll")} == {
        "CampusOS.Desktop.dll", "CampusOS.Forum.dll", "CampusOS.Personal.dll", "CampusOS.Vault.dll",
        "CampusOS.PluginPackages.dll", "CampusOS.Protocol.dll", "CampusOS.Broker.dll", "CampusOS.Models.dll", "CampusOS.Plugins.dll"
    }, "Unexpected desktop application assembly")
    for exe in (path / "CampusOS.Desktop.exe", worker / "CampusOS.PluginWorker.exe", worker / "wasmtime.dll"):
        x64(exe)
    require({p.name for p in worker.glob("CampusOS.*.dll")} ==
            {"CampusOS.Protocol.dll", "CampusOS.PluginWorker.dll"}, "Unexpected worker application assembly")
    manifest = json.loads((worker / "CampusOS.PluginWorker.deps.json").read_bytes())
    components = {key.split("/")[0] for key in manifest["libraries"]}
    require({key for key in components if not key.startswith("runtimepack.")} ==
            {"CampusOS.PluginWorker", "CampusOS.Protocol", "CampusOS.Protocol.Reference", "Wasmtime"}, "Unexpected worker dependency")
    for file in path.rglob("*"):
        require(not file.is_symlink(), "Links are forbidden in the client bundle")
        if not file.is_file():
            continue
        require(file.suffix.lower() not in (".pdb", ".wasm", ".cosadmin", ".cosuser", ".sql", ".pem", ".key", ".pfx"),
                f"Unexpected client file {file.name}")
        require(file.name.lower() not in ("server", "server.exe", "campusosctl", "campusosctl.exe"),
                "Server components in client")
        if worker not in file.parents:
            require("wasmtime" not in file.name.lower() and "PluginWorker" not in file.name, "Engine in host")
