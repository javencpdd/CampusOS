#!/usr/bin/env python3
"""Read the configured plan and stage-specific progress from the working tree."""

import argparse
import json
import re
from pathlib import Path


def show_context(root: Path, stage: str = "", snapshot: bool = False, limit: int | None = None) -> None:
    status = json.loads((root / "config/project-status.json").read_text(encoding="utf-8"))
    stage = stage or status["development_stage"]
    if not re.fullmatch(r"v\d+\.\d+-dev", stage):
        raise ValueError(f"invalid development stage: {stage}")
    plan = (root / status["plan"]).resolve()
    entry = plan.relative_to(root).as_posix()
    if not plan.is_file():
        raise FileNotFoundError(f"missing configured plan: {entry}")
    print("==> stage")
    print(stage)
    print("==> plan docs")
    print(entry)
    if snapshot:
        print("\n".join(plan.read_text(encoding="utf-8").splitlines()[:120]))
    else:
        for doc in sorted(plan.parent.glob("*.md")):
            if doc != plan:
                print(doc.relative_to(root).as_posix())

    print("==> progress docs")
    progress = root / "docs/进度" / stage
    version = re.escape(stage.removesuffix("-dev"))
    numbered = []
    for doc in progress.glob("*.md"):
        match = re.fullmatch(rf"{version}\.(\d+)-dev\.md", doc.name)
        if match:
            numbered.append((int(match[1]), doc))
    if not numbered:
        print(f"no numbered progress in {progress.relative_to(root).as_posix()}")
    numbered.sort()
    if limit is None and snapshot:
        limit = 30
    for _, doc in (numbered[-limit:] if limit else numbered):
        print(doc.relative_to(root).as_posix())


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--stage", default="", help="select a progress directory")
    parser.add_argument("--snapshot", action="store_true", help="show the plan and latest progress")
    parser.add_argument("--limit", type=int, help="only show the latest N progress records")
    args = parser.parse_args()
    show_context(Path.cwd(), args.stage, args.snapshot, args.limit)
