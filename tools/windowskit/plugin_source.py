"""Reviewed source paths for offline personal plugin authors, independent of the desktop."""
from sourcekit.verify import read

SOURCES = (
    "LICENSE",
    "contracts/windows-plugins/README.md",
    "contracts/windows-plugins/manifest.v1.schema.json",
    "plugins/windows/tag-digest/manifest.json",
    "plugins/windows/tag-digest/plugin.wat",
    "sdk/windows-plugins/README.md",
    "sdk/windows-plugins/dotnet/CampusOS.PluginPackages/CampusOS.PluginPackages.csproj",
    "sdk/windows-plugins/dotnet/CampusOS.PluginPackages/Envelope.cs",
    "sdk/windows-plugins/dotnet/CampusOS.PluginPackages/Manifest.cs",
    "sdk/windows-plugins/dotnet/CampusOS.PluginPackages/Package.cs",
    "sdk/windows-plugins/dotnet/CampusOS.PluginPackages/packages.lock.json",
    "sdk/windows-plugins/dotnet/Directory.Build.props",
    "sdk/windows-plugins/dotnet/Directory.Packages.props",
    "sdk/windows-plugins/dotnet/GuestFeatures.cs",
    "sdk/windows-plugins/fixtures/posts.json",
    "sdk/windows-plugins/template/manifest.json",
    "sdk/windows-plugins/template/plugin.wat",
    "tests/windows/author.py",
    "tools/clientpack/ClientPack.csproj",
    "tools/clientpack/Directory.Packages.props",
    "tools/clientpack/ModuleChecks.cs",
    "tools/clientpack/Program.cs",
    "tools/clientpack/packages.lock.json",
)


def plugin_files(root):
    # Rebase the root instructions and the two renamed inputs inside the ZIP.
    intro = read(root, "tools/windowskit/author.md").replace(b"](../../", b"](")
    intro = intro.replace(b"](apps/windows/global.json)", b"](global.json)")
    intro = intro.replace(b"](deploy/windows/notices/wasmtime.LICENSE)", b"](Notices/Wasmtime.txt)")
    return {name: read(root, name) for name in SOURCES} | {
        "README.md": intro,
        "verify.py": read(root, "tools/sourcekit/verify.py"),
        "global.json": read(root, "apps/windows/global.json"),
        "Notices/Wasmtime.txt": read(root, "deploy/windows/notices/wasmtime.LICENSE"),
    }
