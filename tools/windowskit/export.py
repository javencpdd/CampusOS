"""Export reviewed Windows acceptance or personal plugin sources."""
from pathlib import Path
import argparse
import json
import sys

sys.path.insert(0, str(Path(__file__).resolve().parents[1]))
from sourcekit import archive as sourcekit
from sourcekit.verify import allowed as source_allowed, read, require
from plugin_source import plugin_files

ROOT = Path(__file__).resolve().parents[2]


def allowed(name):
    return source_allowed(name, "desktop")


def desktop_files(root):
    names = read(root, "tools/windowskit/inputs.txt").decode("ascii").splitlines()
    require(names == sorted(set(names)) and len({s.casefold() for s in names}) == len(names),
            "Sort and deduplicate the reviewed Windows inputs")
    files = {"README.md": read(root, "tools/windowskit/README.md"),
             "verify.py": read(root, "tools/sourcekit/verify.py")}
    for name in names:
        require(allowed(name), "Unapproved Windows acceptance input")
        files[name] = read(root, name)
    return files


def archive(root=ROOT, *, plugin=False):
    files = plugin_files(root) if plugin else desktop_files(root)
    return sourcekit.archive(files, kind="plugin" if plugin else "desktop")


def export(output, *, plugin=False):
    name = "CampusOS-Personal-Plugins" if plugin else "CampusOS-Windows-checks"
    return sourcekit.export(output, name, archive(plugin=plugin))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--out", type=Path)
    parser.add_argument("--plugin", action="store_true", help="Personal plugin authoring sources only")
    args = parser.parse_args()
    dest = args.out or ROOT / "build/windows" / ("plugin-kit" if args.plugin else "acceptance-kit")
    print(json.dumps(export(dest, plugin=args.plugin), sort_keys=True))
