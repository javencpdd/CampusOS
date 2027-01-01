#!/usr/bin/env python3
"""Use the same read-only catalog check as CI in the specified checkout."""
import argparse
from pathlib import Path
import subprocess
import sys

if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=Path.cwd())
    parser.add_argument("--json", action="store_true")
    args = parser.parse_args()
    root = args.root.resolve()
    command = [sys.executable, "-B", str(root / "scripts/schema_catalog.py"), "--root", str(root)]
    if args.json:
        command.append("--json")
    raise SystemExit(subprocess.call(command, cwd=root))
