"""Plan and run scoped checks. Never stage, commit, push or start a development stack."""
import argparse
from contextlib import nullcontext
import json
import os
from pathlib import Path, PurePosixPath
import re
import shlex
import subprocess
import sys

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
sys.path.insert(1, str(HERE.parents[1] / "campusos-project-onboarding/scripts"))
from impact import plan_checks
from project_context import show_context
from task_state import TaskState


def arguments(argv):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("repo", nargs="?", help="repository root or vX.Y-dev")
    parser.add_argument("stage", nargs="?", help="vX.Y-dev")
    action = parser.add_mutually_exclusive_group()
    action.add_argument("--plan", action="store_true", help="preview without writing or testing")
    action.add_argument("--resume", action="store_true", help="inspect recent or named task state, read-only")
    action.add_argument("--checkpoint", choices=("implement", "verify", "review", "done"))
    parser.add_argument("--task", help="short non-secret task identifier, e.g. v1-2-372")
    parser.add_argument("--reuse", action="store_true", help="reuse only matching successful checks for --task")
    parser.add_argument("--level", choices=("auto", "L0", "L1", "L2", "L3"), default="auto",
                        help="L0 read-only, L1-L3 minimum required level")
    parser.add_argument("--scope", action="append", default=[], help="changed repo-relative path, repeatable")
    args = parser.parse_args(argv)
    if args.repo and not args.stage and re.fullmatch(r"v\d+\.\d+-dev", args.repo):
        args.stage, args.repo = args.repo, None
    if (args.checkpoint or args.reuse) and not args.task:
        parser.error("--checkpoint and --reuse require --task")
    if args.reuse and (args.plan or args.resume or args.checkpoint or args.level == "L0"):
        parser.error("--reuse requires an actual check")
    if args.level == "L0" and args.checkpoint:
        parser.error("L0 is read-only")
    return args


def git(*args):
    return subprocess.check_output(["git", "--no-optional-locks", *args])


def changed_paths(scopes):
    paths = set()
    for args in [("diff", "--no-renames", "--name-only"),
                 ("diff", "--cached", "--no-renames", "--name-only"),
                 ("ls-files", "--others", "--exclude-standard")]:
        paths.update(os.fsdecode(p) for p in git(*args, "-z").split(b"\0") if p)
    if not scopes:
        return paths
    selected = set()
    for value in scopes:
        scope = PurePosixPath(value.replace("\\", "/"))
        if (not scope.parts or scope.is_absolute() or ".." in scope.parts
                or ":" in value or any(char in value for char in "*?[]")):
            raise ValueError("--scope requires a literal, repo-relative path")
        matches = {p for p in paths if scope == PurePosixPath(p) or scope in PurePosixPath(p).parents}
        if not matches:
            raise ValueError(f"no pending change matches --scope {scope}")
        selected.update(matches)
    print(f"本任务 {len(selected)} 个文件，另有 {len(paths - selected)} 个文件未参与分级。")
    return selected


def warn_duplicates():
    locations = {Path.home() / ".agents", Path(os.environ.get("CODEX_HOME") or Path.home() / ".codex")}
    names = ("campusos-dev-nocommit", "campusos-dev-workflow", "campusos-docker-development")
    duplicates = [n for n in names if any((base / "skills" / n / "SKILL.md").is_file() for base in locations)]
    if duplicates:
        print(f"同名个人技能 {', '.join(duplicates)}。本仓库使用 skills/sources/ 下的规范版本。", file=sys.stderr)


def main(argv=None):
    args = arguments(argv)
    os.chdir(args.repo or HERE.parents[3])
    root = Path.cwd()
    if Path(os.fsdecode(git("rev-parse", "--show-toplevel")).rstrip("\n")).resolve() != root:
        raise ValueError("use the repository root")
    stage = args.stage or json.loads(Path("config/project-status.json").read_text(encoding="utf-8"))["development_stage"]
    if not re.fullmatch(r"v\d+\.\d+-dev", stage):
        raise ValueError("invalid stage")
    warn_duplicates()
    print(git("status", "-sb", "--untracked-files=no").splitlines()[0].decode(errors="replace"))
    state = TaskState(args.task, stage) if args.task else None
    if args.resume:
        if state:
            state.report()
        else:
            TaskState.recent()
        return 0
    if args.checkpoint:
        with state.writer():
            state.checkpoint(args.checkpoint)
        print(stage, args.task, args.checkpoint)
        return 0

    show_context(root, stage, limit=5)
    paths = changed_paths(args.scope)
    plan = plan_checks(paths, args.level, os.environ.get("CAMPUSOS_SKILL_RUN_GO", "auto"))
    print(f"==> {plan.level}  检查范围 {len(paths)} 个变更文件")
    if plan.level == "L0":
        print("仅查看，未执行检查或保存记录。")
        return 0
    base = [["git", "diff", "--check"], ["git", "diff", "--cached", "--check"],
            [sys.executable, "-B", "scripts/check-line-endings.py", "--include-untracked"]]
    for command in [*base, *plan.steps.values()]:
        print("  ", shlex.join(command))
    for note in plan.notes:
        print("需核对", note)
    if args.plan:
        return 0

    os.environ.setdefault("GOCACHE", str(root / ".cache" / "go-build"))
    with state.writer() if state else nullcontext():
        if state:
            state.checkpoint("verify")
            before = state.inputs()
        sys.stdout.flush()
        for command in base:
            subprocess.run(command, check=True)
        for name, command in plan.steps.items():
            code = state.run(name, command, args.reuse) if state else subprocess.run(command).returncode
            if code:
                return code
        if state:
            if before and state.inputs() != before:
                raise RuntimeError("检查期间输入变化，请核对当前改动并复验。")
            state.checkpoint("review")
    print("已完成所列自动检查。请单独核对专项验收和跳过项。")
    return 0


if __name__ == "__main__":
    try:
        sys.exit(main())
    except (ValueError, OSError, KeyError, RuntimeError, subprocess.SubprocessError) as error:
        print(f"check_task: {error}", file=sys.stderr)
        sys.exit(2)
