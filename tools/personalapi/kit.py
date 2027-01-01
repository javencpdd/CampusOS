"""Deliver the personal OpenAPI, SDK and examples without server or desktop sources."""
import argparse
import json
from pathlib import Path
import sys

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "tools"))
from sourcekit import archive
from sourcekit.verify import read

EXAMPLES = "contracts/http/examples/personal-v1/"
DOTNET = "sdk/personal-api/dotnet/"
SOURCES = (
    "LICENSE",
    "contracts/http/personal-v1.openapi.json",
    EXAMPLES + "README.md",
    EXAMPLES + "access_check.py",
    EXAMPLES + "fixture.py",
    EXAMPLES + "fixture_access.py",
    EXAMPLES + "fixture_files.py",
    EXAMPLES + "mock_site.py",
    EXAMPLES + "search.py",
    DOTNET + "CampusOS.Personal/CampusOS.Personal.csproj",
    DOTNET + "CampusOS.Personal/Generated.cs",
    DOTNET + "CampusOS.Personal/PersonalSite.cs",
    DOTNET + "CampusOS.Personal/Wire.cs",
    DOTNET + "Directory.Build.props",
    DOTNET + "README.md",
    DOTNET + "Walkthrough/Program.cs",
    DOTNET + "Walkthrough/TransportProbe.cs",
    DOTNET + "Walkthrough/Walkthrough.csproj",
    DOTNET + "global.json",
    "tests/personal/package.py",
    "tests/personal/transport.py",
    "tools/personalapi/generate.py",
)


def contents():
    files = {key: read(ROOT, key) for key in SOURCES}
    files["README.md"] = read(ROOT, "tools/personalapi/README.md").replace(b"](../../", b"](")
    files["verify.py"] = read(ROOT, "tools/sourcekit/verify.py")
    return archive.archive(files, kind="personal")


def export(output):
    return archive.export(output, "CampusOS-Personal-API-v1", contents())


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("--out", type=Path, default=ROOT / "build/personal-api")
    print(json.dumps(export(cli.parse_args().out), sort_keys=True))
