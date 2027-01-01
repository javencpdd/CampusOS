#!/usr/bin/env python3
"""Validate repository-local links in current CampusOS documentation."""

from __future__ import annotations

from datetime import date
import json
import re
import sys
from pathlib import Path
from urllib.parse import unquote


ROOT = Path(__file__).resolve().parents[1]
SCAN_ROOTS = tuple(ROOT / path for path in (
    "README.md", "docs", "docs-site", "contracts", "migrations", "plugins",
    "archive", "sdk", "skills", ".agents/skills", ".github/PULL_REQUEST_TEMPLATE",
    "apps/windows/README.md", "deploy/windows/README.md", "data/README.md",
    "integrations/napcat-campusos/README.md", "tests/visual/README.md",
    "tools/adminpack", "tools/personalapi", "tools/windowskit",
))
EXCLUDED_PARTS = {"node_modules", "dist", ".vitepress", ".git"}
INLINE_LINK = re.compile(r"!?\[[^\]]*\]\(([^)]+)\)")
REFERENCE_LINK = re.compile(r"^\s*\[[^\]]+\]:\s*(\S+)", re.MULTILINE)
FENCED_BLOCK = re.compile(r"```.*?```|~~~.*?~~~", re.DOTALL)


def markdown_files() -> list[Path]:
    files: set[Path] = set()
    for candidate in SCAN_ROOTS:
        if candidate.is_file() and candidate.suffix.lower() == ".md":
            files.add(candidate)
        elif candidate.is_dir():
            for path in candidate.rglob("*.md"):
                if not EXCLUDED_PARTS.intersection(path.relative_to(ROOT).parts):
                    files.add(path)
    return sorted(files)


def normalize_target(raw: str) -> str:
    target = raw.strip()
    if target.startswith("<") and ">" in target:
        target = target[1 : target.index(">")]
    elif " " in target:
        target = target.split(None, 1)[0]
    return unquote(target.strip())


def should_skip(target: str) -> bool:
    lower = target.lower()
    return (
        not target
        or target.startswith("/")
        or lower.startswith(("http://", "https://", "mailto:", "tel:", "data:"))
        or "{{" in target
        or "${" in target
    )


def resolve(source: Path, target: str) -> Path:
    without_anchor = target.split("#", 1)[0].split("?", 1)[0]
    return (source.parent / without_anchor).resolve() if without_anchor else source


def markdown_anchors(text: str) -> set[str]:
    """Collect ATX headings and named anchors, ignoring code examples."""
    text = FENCED_BLOCK.sub("", text)
    anchors = set(re.findall(r'<(?:a|span)\b[^>]*\b(?:id|name)=["\']([^"\']+)', text))
    for heading in re.findall(r"^#{1,6}[ \t]+(.+)$", text, re.MULTILINE):
        label = INLINE_LINK.sub(lambda match: match[0].split("](")[0], heading)
        base = re.sub(r"[^\w -]", "", label.strip().lower()).replace(" ", "-")
        slug, n = base, 0
        while slug in anchors:
            n += 1
            slug = f"{base}-{n}"
        anchors.add(slug)
    return anchors


def recorded_day(text: str, prefix: str = "") -> date:
    match = re.search(rf"^> {prefix}(\d{{4}}-\d{{2}}-\d{{2}})(?:\s|$)", text, re.MULTILINE)
    if not match:
        raise ValueError("missing update date")
    return date.fromisoformat(match[1])


def progress_errors(folder: Path, stage: str) -> list[str]:
    """Compare the active stage index with dates written in the records themselves."""
    index = (folder / "README.md").read_text(encoding="utf-8")
    rows: dict[str, list[str]] = {}
    for line in index.splitlines():
        if line.startswith("|"):
            for path in INLINE_LINK.findall(line):
                rows.setdefault(normalize_target(path), []).append(line.split("|")[1].strip())

    errors = []
    latest = date.min
    for path in sorted((folder / stage).glob("*-dev.md")):
        relative = path.relative_to(folder).as_posix()
        entries = rows.get(relative, [])
        if len(entries) != 1:
            errors.append(f"{relative}: expected one progress entry, found {len(entries)}")
            continue
        try:
            recorded = recorded_day(path.read_text(encoding="utf-8"))
            listed = date.fromisoformat(entries[0])
        except ValueError:
            errors.append(f"{relative}: expected YYYY-MM-DD in the record and index")
            continue
        latest = max(latest, recorded)
        if listed != recorded:
            errors.append(f"{relative}: index date {listed} differs from record date {recorded}")
    try:
        updated = recorded_day(index, "更新于 ")
        if updated < latest:
            errors.append(f"progress index {updated} predates the latest record {latest}")
    except ValueError:
        errors.append("progress index: missing or invalid update date")
    return errors


def main() -> int:
    stage = json.loads((ROOT / "config/project-status.json").read_text(encoding="utf-8"))["development_stage"]
    errors = progress_errors(ROOT / "docs/进度", stage)
    anchors: dict[Path, set[str]] = {}
    checked = 0
    files = markdown_files()
    for source in files:
        text = FENCED_BLOCK.sub("", source.read_text(encoding="utf-8"))
        links = [*INLINE_LINK.findall(text), *REFERENCE_LINK.findall(text)]
        for raw in links:
            target = normalize_target(raw)
            if should_skip(target):
                continue
            checked += 1
            resolved = resolve(source, target)
            try:
                resolved.relative_to(ROOT)
            except ValueError:
                errors.append(f"{source.relative_to(ROOT)}: link escapes repository: {target}")
                continue
            if not resolved.exists():
                errors.append(f"{source.relative_to(ROOT)}: missing target: {target}")
                continue
            fragment = target.partition("#")[2]
            if fragment and resolved.suffix.lower() == ".md":
                if resolved not in anchors:
                    anchors[resolved] = markdown_anchors(resolved.read_text(encoding="utf-8"))
                if fragment not in anchors[resolved]:
                    errors.append(f"{source.relative_to(ROOT)}: missing anchor: {target}")

    if errors:
        print("CampusOS documentation link check failed:", file=sys.stderr)
        for error in errors:
            print(f"- {error}", file=sys.stderr)
        return 1
    print(f"CampusOS documentation link check passed: {len(files)} files, {checked} local links")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
