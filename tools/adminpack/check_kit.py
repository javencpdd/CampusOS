"""Build and exercise the admin signing and preview tools outside the checkout."""
from itertools import product
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

from kit import MANIFEST, MODULE, ROOT, export
from sourcekit.check import unpack
from sourcekit.verify import require, verify


def check_preview(root, preview):
    schema = json.loads((root / "contracts/admin-plugins/manifest.v1.schema.json").read_bytes())
    rule = schema["properties"]["rules"]["items"]["properties"]
    fields = rule["when"]["properties"]
    names = ("state", "ageBand", "countBand")
    combinations = set(product(*(fields[name]["enum"] for name in names)))
    examples = preview["examples"]
    require(not preview["signatureVerified"], "Raw manifest treated as signed")
    require(len(combinations) == preview["cases"] == len(examples) and
            {tuple(example[name] for name in names) for example in examples} == combinations,
            "Preview diverged from management rule schema")
    require(all(item.get("hint") in rule["hint"]["enum"] for item in examples if "hint" in item),
            "Unrecognized hint")
    require(preview["withHint"] == 29 and preview["firstHits"] == [9, 3, 17] and not preview["shadowedRules"],
            "Reference rule ordering changed")


def main():
    with tempfile.TemporaryDirectory(prefix="cos-admin-") as folder:
        area = Path(folder).resolve()
        require(not area.is_relative_to(ROOT), "Build outside the checkout")
        report, root = unpack(export, area, "管理 插件", "admin")
        subprocess.run([sys.executable, "-I", "-B", "verify.py", "--admin"], cwd=root, check=True)
        # Resolve an already installed Go toolchain before isolating the module cache.
        env = dict(os.environ, GOENV="off", GOWORK="off", GOPROXY="off", GOFLAGS="-buildvcs=false",
                   CAMPUSOS_ADMIN_EXTENSION_KEYS="")
        goroot = subprocess.check_output(["go", "env", "GOROOT"], text=True, env=env, cwd=root).strip()
        env.update(GOTOOLCHAIN="local", GOMODCACHE=str(area / "modules"), GOCACHE=str(area / "cache"))
        binary = Path(goroot) / "bin" / "go"

        def go(*args, capture=False):
            return subprocess.run([binary, *args], cwd=root, env=env, check=True, text=True,
                                  stdout=subprocess.PIPE if capture else None).stdout

        go("test", "-count=1", "./...")
        deps = go("list", "-deps", "-f", "{{if not .Standard}}{{.ImportPath}}{{end}}", "./tools/adminpack",
                  capture=True).split()
        local = ["sdk/strictjson", "sdk/admin-plugins", "tools/adminpack"]
        require(set(deps) == {MODULE + "/" + pkg for pkg in local}, "Unexpected nonstandard dependency")
        preview = json.loads(go("run", "./tools/adminpack", "preview", MANIFEST, capture=True))
        check_preview(root, preview)
        require(verify(root, kind="admin") == report["checkedFiles"], "Go modified the clean source kit")
        report.update(toolchain=go("version", capture=True).strip(), localPackages=sorted(local), thirdPartyModules=0, cases=preview["cases"],
                      firstHits=preview["firstHits"], withHint=preview["withHint"])
        print(json.dumps(report, sort_keys=True))


if __name__ == "__main__":
    main()
