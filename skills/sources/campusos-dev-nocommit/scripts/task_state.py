"""Small private restart hints for local CampusOS validation, never a release attestation."""

import hashlib
import json
import os
from pathlib import Path
import re
import shutil
import stat
import subprocess
import sys
import tempfile
import time
from contextlib import contextmanager

DIRECTORY = Path(".campusos/agent")
ID = r"[a-z][a-z0-9-]{0,39}"
STAGE = r"v[0-9]+\.[0-9]+-dev"
PHASES = ("implement", "verify", "review", "done")
TTL = 24 * 60 * 60
INDEPENDENT_OF_PROGRESS = {"focused-go", "full-go", "project", "skills"}


def _digest(value):
    return hashlib.sha256(json.dumps(value, sort_keys=True).encode()).hexdigest()


def _inputs(task, stage, *, skip_progress=False):
    """Fingerprint the actual working tree and index. Unknown inputs block reuse."""
    def git(*args):
        return subprocess.run(["git", *args], check=True, stdout=subprocess.PIPE).stdout

    tools = []
    for name in ("go", "make", "node", "pnpm", "dotnet", "docker", "python3",
                 os.getenv("CAMPUSOS_BROWSER") or "google-chrome"):
        tool = shutil.which(name)
        tools.append((tool, Path(tool).stat().st_mtime_ns if tool else None))
    flags = ("GOFLAGS", "GO_TEST_FLAGS", "GOWORK", "CGO_ENABLED", "GOOS", "GOARCH", "GOTOOLCHAIN",
             "DOCKER_CONTEXT", "DOCKER_HOST", "CAMPUSOS_BROWSER", "CAMPUSOS_RUN_BROWSER",
             "NODE_OPTIONS", "CI", "MAKEFLAGS")
    digest = hashlib.sha256(_digest([task, stage, sys.version, sys.platform, tools,
                                     [os.getenv(key) for key in flags]]).encode())
    # Writing up a finished test is not an input to that test. The docs
    # checks still see every record, and all other source changes invalidate.
    scope = ("--", ".", ":(exclude,glob)docs/进度/**/*.md") if skip_progress else ()
    digest.update(git("--no-optional-locks", "status", "--branch", "--porcelain=v2",
                      "-z", "--untracked-files=no", "--ignore-submodules=all", *scope))
    digest.update(git("ls-files", "--stage", "-z", *scope))
    names = git("ls-files", "-z", "--cached", "--others", "--exclude-standard", *scope)
    for raw in names.split(b"\0")[:-1]:
        path = Path(os.fsdecode(raw))
        if (path.resolve() != path.absolute() or path.suffix in {".key", ".pem", ".env"}
                or (path.name.startswith(".env") and not path.name.endswith(".example"))):
            return None
        digest.update(raw + b"\0")
        try:
            info = path.stat()
        except FileNotFoundError:
            digest.update(b"missing\0")
            continue
        if not stat.S_ISREG(info.st_mode):
            return None
        digest.update(f"{info.st_mode}:{info.st_size}:{info.st_mtime_ns}\0".encode())
        with path.open("rb") as file:
            for chunk in iter(lambda: file.read(131072), b""):
                digest.update(chunk)
    return digest.hexdigest()


def _directory(create=False):
    for path in (DIRECTORY.parent, DIRECTORY):
        if path.is_symlink() or path.resolve() != path.absolute():
            raise ValueError("unsafe task directory")
        if create:
            path.mkdir(mode=0o700, exist_ok=True)
    return DIRECTORY


def _fresh(record, inputs):
    return (inputs is not None and record.get("inputs") == inputs
            and 0 <= time.time() - record["at"] < TTL)


def _summary(stage, task, data):
    print(stage, task, data["phase"], time.strftime("%Y-%m-%d %H:%M:%S %z", time.localtime(data["updated"])))


class TaskState:
    def __init__(self, task, stage):
        if not re.fullmatch(ID, task) or not re.fullmatch(STAGE, stage):
            raise ValueError("invalid task or stage")
        self.task, self.stage = task, stage
        self.path = DIRECTORY / f"task-{stage}-{task}.json"
        self.data = None

    def _read(self):
        _directory()
        if self.path.is_symlink():
            raise ValueError("unsafe task file")
        if not self.path.exists():
            return None
        if not self.path.is_file() or self.path.stat().st_size > 65536:
            raise ValueError("invalid task file")
        data = json.loads(self.path.read_text(encoding="utf-8"))
        if (not isinstance(data, dict) or data.get("phase") not in PHASES
                or not isinstance(data.get("updated"), int) or not 0 <= data["updated"] < 2**32
                or not isinstance(data.get("checks"), dict)):
            raise ValueError("invalid task checkpoint")
        for name, result in data["checks"].items():
            if (not re.fullmatch(ID, name) or not isinstance(result, dict)
                    or result.get("state") not in ("passed", "running", "failed", "changed", "interrupted")
                    or not isinstance(result.get("at"), int)):
                raise ValueError("invalid task result")
        return data

    @contextmanager
    def writer(self):
        _directory()
        lock = self.path.with_suffix(".lock")
        if subprocess.run(["git", "check-ignore", "-q", "--", str(self.path)]).returncode:
            raise ValueError("task records must be ignored by Git")
        _directory(create=True)
        if lock.is_symlink() or (lock.exists() and not lock.is_file()):
            raise ValueError("unsafe task lock")
        with os.fdopen(os.open(lock, os.O_CREAT | os.O_RDWR, 0o600), "r+b") as file:
            try:
                if os.name == "nt":
                    import msvcrt
                    msvcrt.locking(file.fileno(), msvcrt.LK_NBLCK, 1)
                else:
                    import fcntl
                    fcntl.flock(file, fcntl.LOCK_EX | fcntl.LOCK_NB)
            except OSError as exc:
                raise RuntimeError("task locked, check the running validation") from exc
            self.data = self._read() or {"phase": "implement", "checks": {}}
            try:
                yield self
            finally:
                self.data = None

    def checkpoint(self, phase):
        if self.data is None or phase not in PHASES:
            raise ValueError("invalid checkpoint or missing task lock")
        self.data.update(phase=phase, updated=int(time.time()))
        fd, temp = tempfile.mkstemp(dir=DIRECTORY)
        try:
            with os.fdopen(fd, "w", encoding="utf-8") as file:
                json.dump(self.data, file, indent=2)
            os.replace(temp, self.path)
        finally:
            Path(temp).unlink(missing_ok=True)

    def inputs(self, name=None):
        skip = name in INDEPENDENT_OF_PROGRESS
        return _inputs(self.task, self.stage, skip_progress=skip)

    def run(self, name, command, reuse):
        if self.data is None or not re.fullmatch(ID, name):
            raise ValueError("invalid check or missing task lock")
        previous = self.data["checks"].get(name, {})
        inputs = self.inputs(name)
        key = _digest(command)
        if (reuse and previous.get("state") == "passed" and previous.get("command") == key
                and _fresh(previous, inputs)):
            print(f"{name}: reused (same inputs and command)", flush=True)
            return 0
        result = {"at": int(time.time()), "command": key, "state": "running", "inputs": inputs}
        self.data["checks"][name] = result
        self.checkpoint("verify")
        print(f"{name}: running", flush=True)
        try:
            code = subprocess.run(command).returncode
        except (OSError, subprocess.SubprocessError, KeyboardInterrupt) as exc:
            result["state"] = "interrupted" if isinstance(exc, KeyboardInterrupt) else "failed"
            self.checkpoint("verify")
            raise
        state = "failed" if code else "passed"
        if not code and (not inputs or self.inputs(name) != inputs):
            state = "changed"
            print(f"{name}: 输入已变化或无法核对，命令已结束，结果不可复用，请复验。")
            if inputs:
                code = 1
        result.update(at=int(time.time()), state=state)
        self.checkpoint("verify")
        print(f"{name}: {state}", flush=True)
        return code

    def report(self):
        data = self._read()
        if not data:
            print(f"{self.stage} {self.task}: no checkpoint")
            return
        _summary(self.stage, self.task, data)
        inputs = {}
        for name, check in data["checks"].items():
            status = check["state"]
            if status == "running":
                status = "unfinished (check running processes)"
            elif status == "passed":
                group = name in INDEPENDENT_OF_PROGRESS
                if group not in inputs:
                    inputs[group] = self.inputs(name)
                if not _fresh(check, inputs[group]):
                    status = "stale"
            elif status == "changed":
                status = "stale"
            print(f"  {name}: {status}")

    @staticmethod
    def recent():
        files = sorted(_directory().glob("task-*.json"), key=lambda f: f.lstat().st_mtime, reverse=True)
        for file in files[:5]:
            match = re.fullmatch(rf"task-({STAGE})-({ID})\.json", file.name)
            if match:
                stage, task = match.groups()
                data = TaskState(task, stage)._read()
                if data:
                    _summary(stage, task, data)
        if not files:
            print("no checkpoints")
