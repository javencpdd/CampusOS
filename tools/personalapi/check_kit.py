"""Exercise the standalone Python path, then rebuild the optional SDK from a local source."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

from kit import EXAMPLES, DOTNET, export
from sourcekit.check import unpack
from sourcekit.verify import require


def independent(output):
    info, project = unpack(export, output, "独立 接口", "personal")
    spec = json.loads((project / "contracts/http/personal-v1.openapi.json").read_bytes())
    require(all(path.startswith("/api/personal/v1/") for path in spec["paths"]), "Foreign API audience")
    info["personalOperations"] = sum(len(ops) for ops in spec["paths"].values())
    return info, project


def main():
    with tempfile.TemporaryDirectory(prefix="cos-api-") as folder:
        area = Path(folder).resolve()
        report, root = independent(area)
        # No executable or dependencies from the host PATH for the Python walkthrough.
        empty = area / "empty"
        empty.mkdir()
        python = Path(sys.executable).resolve()
        minimal = {**os.environ, "PATH": str(empty), "PYTHONNOUSERSITE": "1"}
        for args in (
            ["-I", "-B", "verify.py", "--personal"],
            ["-B", EXAMPLES + "mock_site.py", "--", python, "-B", EXAMPLES + "search.py"],
            ["-B", EXAMPLES + "mock_site.py", "--check-access"],
            ["-B", "tools/personalapi/generate.py"],
        ):
            subprocess.run([python, *args], cwd=root, env=minimal, check=True)
        sdk = root / DOTNET
        env = dict(os.environ, NUGET_PACKAGES=str(area / "packages"))
        for args in (
            ["build", "Walkthrough", "-c", "Release", "--source", str(empty)],
            ["pack", "CampusOS.Personal", "-c", "Release", "--no-build"],
        ):
            subprocess.run(["dotnet", *args], cwd=sdk, env=env, check=True)
        for args in (["tests/personal/package.py"], ["tests/personal/transport.py"],
                     [EXAMPLES + "mock_site.py", "--check"]):
            subprocess.run([python, "-B", *args], cwd=root, env=env, check=True)
        print(json.dumps(report, sort_keys=True))


if __name__ == "__main__":
    main()
