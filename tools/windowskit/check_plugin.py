"""Build the personal plugin tool from its source kit and use only the extracted examples."""
import json
from pathlib import Path
import subprocess
import sys
import tempfile

from export import export
from sourcekit.check import unpack


def main():
    with tempfile.TemporaryDirectory(prefix="cos-author-") as folder:
        report, root = unpack(lambda path: export(path, plugin=True), Path(folder), "插件 工具", "plugin")
        for command in (
            [sys.executable, "-I", "-B", "verify.py", "--plugin"],
            ["dotnet", "restore", "tools/clientpack", "--locked-mode"],
            ["dotnet", "build", "tools/clientpack", "--no-restore", "-c", "Release"],
            [sys.executable, "-I", "-B", "tests/windows/author.py"],
        ):
            subprocess.run(command, check=True, cwd=root)
        config = root / "tools/clientpack/bin/Release/net10.0/clientpack.deps.json"
        libraries = sorted(json.loads(config.read_bytes())["libraries"])
        print(json.dumps({"sourceSha256": report["sha256"], "sourceFiles": report["checkedFiles"],
                          "dependencies": libraries}, sort_keys=True))


if __name__ == "__main__":
    main()
