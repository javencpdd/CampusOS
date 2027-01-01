"""Bind the native test programs to the exact application selected for signing."""
from argparse import ArgumentParser
from hashlib import sha256
import json
from pathlib import Path
import sys

from layout import ROOT, require

sys.path.insert(0, str(ROOT / "deploy/windows"))
from bundle_layout import NAME, WORKER, digest, scan


INPUTS = "tested-inputs.json"
SIGNED = {NAME + ".exe", "worker/" + WORKER + ".exe"}
ISOLATION_LIBRARIES = ("Broker", "Forum", "Personal", "PluginPackages", "Plugins", "Vault")


def hashes(folder):
    return {name: digest(path) for name, path in scan(folder).items()}


def same(label, actual, expected):
    changed = sorted(name for name in actual.keys() | expected.keys() if expected.get(name) != actual.get(name))
    require(not changed, f"{label} differs from the staged application: {', '.join(changed[:6])}")


def harness(name, actual, expected, sample=False):
    own = {f"CampusOS.{name}{suffix}" for suffix in (".dll", ".exe", ".deps.json", ".runtimeconfig.json")}
    if sample:
        own.add("sample.cosuser")
    require(own <= actual.keys(), f"Missing {name} test inputs")
    same(name, {key: value for key, value in actual.items() if key not in own}, expected)


def fingerprint(entries):
    encoded = json.dumps(entries, sort_keys=True, separators=(",", ":")).encode("ascii")
    return {"files": len(entries), "sha256": sha256(encoded).hexdigest()}


def describe(app, window, isolation, copied):
    desktop = {k: v for k, v in app.items() if not k.startswith("worker/")}
    worker = {k[7:]: v for k, v in app.items() if k.startswith("worker/")}
    # Isolation runs with .NET Core, not WPF. In particular WindowsBase.dll
    # comes from a different runtime pack in these two processes.
    core = {k: v for k, v in worker.items()
            if not k.startswith(WORKER + ".") and k not in {"Wasmtime.Dotnet.dll", "wasmtime.dll"}}
    protocol = "CampusOS.Protocol.dll"
    require(protocol in core and core[protocol] == desktop.get(protocol), "Worker protocol mismatch")
    for suffix in ISOLATION_LIBRARIES:
        key = "CampusOS." + suffix + ".dll"
        require(key in desktop, f"Missing desktop library {key}")
        core[key] = desktop[key]
    harness("WindowChecks", window, desktop)
    local = {k: v for k, v in isolation.items() if not k.startswith("worker/")}
    harness("Isolation", local, core, sample=True)
    copy = {k[7:]: v for k, v in isolation.items() if k.startswith("worker/")}
    same("Isolation worker", copy, worker if copied else {})
    return dict(application=fingerprint(app), window=fingerprint(window), isolation=fingerprint(local),
                sharedWindowFiles=len(desktop), sharedIsolationFiles=len(core), workerFiles=len(worker))


def snapshot(root, app, copied):
    result = describe(app, hashes(root / "window"), hashes(root / "isolation"), copied)
    return (json.dumps(result, indent=2, sort_keys=True) + "\n").encode("ascii")


def record(root):
    raw = snapshot(root, hashes(root / "app"), False)
    with (root / INPUTS).open("xb") as output:
        output.write(raw)
    print("Native test dependencies match the staged application.", flush=True)


def check_inventory(app, packaged):
    # SignTool changes just the two launchers. They are independently verified
    # by the signing script. All other product bytes must survive packaging.
    require(SIGNED <= packaged.keys() and all(packaged[key] != app[key] for key in SIGNED),
            "Expected both signed executables")
    files = {k: v for k, v in packaged.items() if k != "AppxManifest.xml"
             and not (k.startswith("Assets/") and k.endswith(".png"))
             and not (k.startswith("Notices/") and k.endswith(".txt"))}
    same("Packaged program", files, app | {key: packaged[key] for key in SIGNED})


def verify(root, unsigned=None, inventory=None):
    app = hashes(root / "app")
    require(snapshot(root, app, True) == (root / INPUTS).read_bytes(), "Native test inputs changed")
    if unsigned:
        same("Signing copy", hashes(unsigned), app)
    if inventory:
        check_inventory(app, json.loads(inventory.read_bytes())["sha256"])


if __name__ == "__main__":
    parser = ArgumentParser(description=__doc__)
    parser.add_argument("stage", type=Path)
    group = parser.add_mutually_exclusive_group()
    group.add_argument("--unsigned", type=Path)
    group.add_argument("--inventory", type=Path)
    args = parser.parse_args()
    verify(args.stage, args.unsigned, args.inventory)
    print("Native test inputs verified.")
