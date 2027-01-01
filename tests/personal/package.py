"""Compile the README example in a fresh, offline consumer of the built nupkg."""
from pathlib import Path
import os
import shutil
import subprocess
import tempfile
import zipfile

ROOT = Path(__file__).resolve().parents[2]
SDK = ROOT / "sdk/personal-api/dotnet"


def main():
    files = list((SDK / "CampusOS.Personal/bin/Release").glob("CampusOS.Personal.*.nupkg"))
    if len(files) != 1:
        raise SystemExit("Expected exactly one release package. Remove stale output versions.")
    with zipfile.ZipFile(files[0]) as archive:
        runtime = [p for p in archive.namelist() if p.startswith(("lib/", "runtimes/", "tools/", "content/"))]
        if runtime != ["lib/net10.0/CampusOS.Personal.dll"]:
            raise SystemExit("Unexpected executable content")
        sample = archive.read("README.md").decode().split("```csharp\n")[1].split("```")[0]
    with tempfile.TemporaryDirectory() as temp:
        home = Path(temp)
        shutil.copyfile(SDK / "global.json", home / "global.json")
        shutil.copyfile(files[0], home / files[0].name)
        (home / "Program.cs").write_text(sample + "\nConsole.WriteLine(nameof(Search));\n", encoding="utf-8")
        (home / "Example.csproj").write_text("""<Project Sdk="Microsoft.NET.Sdk">
  <PropertyGroup>
    <OutputType>Exe</OutputType>
    <TargetFramework>net10.0</TargetFramework>
    <ImplicitUsings>enable</ImplicitUsings>
    <TreatWarningsAsErrors>true</TreatWarningsAsErrors>
  </PropertyGroup>
  <ItemGroup><PackageReference Include="CampusOS.Personal" Version="1.0.0-dev" /></ItemGroup>
</Project>""", encoding="utf-8")
        env = dict(os.environ, NUGET_PACKAGES=str(home / "packages"))
        subprocess.run(["dotnet", "build", "--source", ".", "-c", "Release"], env=env, cwd=home, check=True)


if __name__ == "__main__":
    main()
