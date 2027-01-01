"""Exercise the same verified server bundle as a native install and an image."""
import argparse
import json
import os
from pathlib import Path
import subprocess
import sys

from containers import image_name
from support import Candidate, require

ROOT = Path(__file__).resolve().parents[2]
WRAPPER = ROOT / "scripts/with-test-postgres.sh"


def check_layout(site):
    live = site.runtime
    require({p.name for p in (live / "bin").iterdir()} == {"server", "campusosctl"}, "unexpected executable")
    for source in (ROOT / "contracts/http").glob("*openapi.json"):
        target = live / source.name
        require(target.is_file() and source.read_bytes() == target.read_bytes(), f"contract differs: {source.name}")
    for p in live.rglob("*"):
        parts = {part.lower() for part in p.relative_to(live).parts}
        require(not ({"archive", "backups", "pluginworker", "windows", "node_modules"} & parts),
                f"foreign path in site: {p.name}")
        require(p.suffix.lower() not in (".wasm", ".pfx", ".key", ".dll", ".msi", ".exe", ".msix", ".msixbundle", ".cosadmin", ".cosuser", ".coskey"),
                f"foreign artifact in site: {p.name}")


def build_image(site):
    subprocess.run(["docker", "build", "--network=none", "--file", site.runtime / "deploy/docker/modular/Dockerfile",
                    "--build-arg", "CAMPUSOS_REVISION=" + site.revision,
                    "--build-arg", "CAMPUSOS_MANIFEST=" + site.manifest, "-t", image_name(site), site.runtime],
                   check=True, cwd=ROOT)


def exercise(site, script, platform=None, previous=None, database=False):
    command = ([WRAPPER] if database else []) + [sys.executable, "-B", ROOT / "tests/release" / (script + ".py")]
    if platform:
        command.append(platform)
    command.extend([site.path, "--checksum", site.checksum])
    if previous:
        command.extend(["--previous", previous.path, "--previous-checksum", previous.checksum])
    env = os.environ.copy()
    if script == "appearance":
        location = ROOT / "build/release-checks" / site.revision / platform
        location.mkdir(parents=True, exist_ok=True)
        env["CAMPUSOS_SCREENSHOTS"] = str(location)
    subprocess.run(command, cwd=ROOT, env=env, check=True)


def compare_appearance(site):
    root = ROOT / "build/release-checks" / site.revision
    target = root / "comparison.json"
    result = subprocess.run(["node", "tests/browser/visual/compare.mjs", root / "native", root / "docker"],
                            check=True, stdout=subprocess.PIPE, cwd=ROOT, timeout=180)
    report = json.loads(result.stdout)
    require(report["total"] == report["identical"] + len(report["changed"]), "incomplete visual comparison")
    target.write_bytes(result.stdout)
    print("Native and Docker measurements agree.", report["identical"], "/", report["total"],
          "PNG files identical. Review any pixel differences in", target.relative_to(ROOT))


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("directory")
    parser.add_argument("--checksum", required=True)
    parser.add_argument("--previous")
    parser.add_argument("--previous-checksum")
    args = parser.parse_args()
    if bool(args.previous) != bool(args.previous_checksum):
        parser.error("the previous directory and its independent checksum must be supplied together")
    site = Candidate(args.directory, args.checksum)
    previous = Candidate(args.previous, args.previous_checksum) if args.previous else None
    check_layout(site)
    exercise(site, "rebuild")
    build_image(site)
    for kind in ("native", "docker"):
        native = kind == "native"
        exercise(site, "native" if native else "containers", database=native)
        exercise(site, "recovery", kind, database=native)
        exercise(site, "appearance", kind, database=native)
    compare_appearance(site)
    if previous and previous.migration == site.migration:
        build_image(previous)
        exercise(site, "native_faults", previous=previous, database=True)
        exercise(site, "container_faults", previous=previous)
    elif previous:
        exercise(site, "upgrade", previous=previous, database=True)
    print("Site checks passed", site.revision)


if __name__ == "__main__":
    main()
