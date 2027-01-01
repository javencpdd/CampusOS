"""Portable checks and optional Windows-only acceptance staging."""
from pathlib import Path
import argparse
import subprocess
import tempfile
from appearance import check_palettes
from author import author_check
from reading import reading_check
from upload_outcomes import upload_check
from plugin_flow import plugin_check
from package_checks import portable
from layout import WINDOWS, published, sources
from staged import record


def net(*args):
    subprocess.run(["dotnet", *args], cwd=WINDOWS, check=True)


def release_properties(version):
    return ["-p:DesktopReleaseVersion=" + version.removesuffix(".0")] if version else []


def publish(project, folder, version=None):
    net("publish", project, "--no-restore", "--self-contained", "true", "-r", "win-x64",
        "-p:DebugType=none", "-p:DebugSymbols=false", "-p:CopyOutputSymbolsToPublishDirectory=false",
        *release_properties(version), "-c", "Release", "-o", str(folder))


def stage(target, native, version, signed, checks):
    target.mkdir(parents=True, exist_ok=False)
    publish("src/Desktop", target / "app", version)
    publish("src/PluginWorker", target / "app/worker", version)
    published(target / "app")
    subprocess.run([*checks, "--release", target / "app", version.removesuffix(".0") if version else "1.0.0-dev"],
                   check=True)
    portable(target / "app", version)
    if native:
        publish("tests/Isolation", target / "isolation", version)
        publish("tests/WindowChecks", target / "window", version)
        (target / "isolation/sample.cosuser").write_bytes(signed)
        record(target)


def main():
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("--out", type=Path, help="Keep the cross-build in a fresh output directory")
    cli.add_argument("--acceptance", action="store_true", help="Also stage the two Windows test harnesses")
    cli.add_argument("--version", help="Independent MSIX version, for example 1.0.0.0")
    args = cli.parse_args()
    if args.version:
        from bundle_layout import version
        version(args.version)
    sources()
    print("WPF palette contrast:", check_palettes(), flush=True)
    net("restore", "CampusOS.sln", "--locked-mode", *release_properties(args.version))
    net("build", "CampusOS.sln", "-c", "Release", "--no-restore", *release_properties(args.version))
    for suite in ("Checks", "EngineChecks"):
        net("run", "--no-build", "--project", "tests/" + suite, "-c", "Release")
    checks = ["dotnet", str(WINDOWS / "tests/Checks/bin/Release/net10.0/CampusOS.Checks.dll")]
    reading_check([*checks, "--reading"])
    upload_check([*checks, "--upload-outcomes"])
    signed = author_check(lambda sample: plugin_check([*checks, "--plugin-flow", str(sample)]))
    if args.out:
        stage(args.out.resolve(), args.acceptance, args.version, signed, checks)
    else:
        with tempfile.TemporaryDirectory(prefix="campusos-win-") as base:
            stage(Path(base) / "staged", False, args.version, signed, checks)
    print("Windows cross-build and portable tests passed. Native acceptance runs separately.")


if __name__ == "__main__":
    main()
