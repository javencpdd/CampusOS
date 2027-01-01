"""Exercise local checkpoints in throwaway worktrees only."""

from contextlib import redirect_stdout
from io import StringIO
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest
from unittest.mock import patch

from task_state import TaskState


class CheckpointTests(unittest.TestCase):
    def setUp(self):
        folder = tempfile.TemporaryDirectory()
        self.addCleanup(folder.cleanup)
        self.addCleanup(os.chdir, Path.cwd())
        os.chdir(folder.name)
        env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
        isolated = patch.dict(os.environ, dict(env, GIT_CONFIG_NOSYSTEM="1", GIT_CONFIG_GLOBAL=os.devnull), clear=True)
        isolated.start()
        self.addCleanup(isolated.stop)
        self.git("init", "-q")
        Path(".gitignore").write_text(".campusos/\n.env\n.cache/\n")
        self.git("add", ".gitignore")
        self.state = TaskState("scope", "v1.2-dev")
        self.argv = [sys.executable, "-I", "-B", "-c",
                     "open('.campusos/count', 'a').write('x')", "do-not-store-this"]
        self.log = StringIO()
        output = redirect_stdout(self.log)
        output.__enter__()
        self.addCleanup(output.__exit__, None, None, None)

    @staticmethod
    def git(*args):
        subprocess.run(["git", *args], check=True)

    def run_step(self, reuse=True, expected=0):
        with self.state.writer():
            self.assertEqual(self.state.run("full-go", self.argv, reuse), expected)
        return len(Path(".campusos/count").read_text())

    def test_read_only_and_private(self):
        self.state.report()
        TaskState.recent()
        self.assertFalse(Path(".campusos").exists())
        self.run_step()
        with self.state.writer():
            self.state.checkpoint("review")
        self.state.report()
        TaskState.recent()
        self.assertIn("scope review", self.log.getvalue())
        self.assertIn("full-go: passed", self.log.getvalue())
        for value in ("do-not-store-this", str(Path.cwd()), sys.executable):
            self.assertNotIn(value, self.state.path.read_text())
            self.assertNotIn(value, self.log.getvalue())
        if os.name != "nt":
            self.assertEqual(self.state.path.stat().st_mode & 0o077, 0)

    def test_reuse_requires_matching_worktree_index_branch_and_command(self):
        self.assertEqual(self.run_step(), 1)
        Path(".env").write_text("test")
        self.assertEqual(self.run_step(), 1)
        self.assertEqual(self.run_step(False), 2)
        source = Path("task.go")
        source.write_text("new")
        self.assertEqual(self.run_step(), 3)
        self.git("add", str(source))
        self.assertEqual(self.run_step(), 4)
        source.write_text("edit")
        self.assertEqual(self.run_step(), 5)
        self.git("symbolic-ref", "HEAD", "refs/heads/another")
        self.assertEqual(self.run_step(), 6)
        self.argv.append("new-argument")
        self.assertEqual(self.run_step(), 7)
        with patch.dict(os.environ, {"GOFLAGS": "-race"}):
            self.assertEqual(self.run_step(), 8)

    def test_failure_interruption_and_concurrent_change_cannot_reuse(self):
        with self.state.writer():
            failed = self.argv[:3] + ["-c", "raise SystemExit(9)"]
            self.assertEqual(self.state.run("fail", failed, True), 9)
            with self.assertRaises(OSError):
                self.state.run("missing", ["absent-application-1895"], True)
            self.argv[4] += ";open('new.go', 'a').write('x')"
        self.assertEqual(self.run_step(expected=1), 1)
        self.assertEqual(self.run_step(expected=1), 2)
        self.state.report()
        for value in ("fail: failed", "missing: failed", "full-go: stale"):
            self.assertIn(value, self.log.getvalue())

    def test_interrupted_run_replaces_previous_success(self):
        self.assertEqual(self.run_step(), 1)
        with self.state.writer(), patch("task_state._inputs", return_value="digest"):
            with patch("task_state.subprocess.run", side_effect=KeyboardInterrupt), self.assertRaises(KeyboardInterrupt):
                self.state.run("full-go", self.argv, False)
        self.state.report()
        self.assertIn("full-go: interrupted", self.log.getvalue())
        self.assertEqual(self.run_step(), 2)

    def test_unverifiable_input_disables_reuse(self):
        Path("management.env").write_text("example")
        self.assertEqual(self.run_step(), 1)
        self.assertEqual(self.run_step(), 2)
        self.assertIn("不可复用", self.log.getvalue())

    def test_recording_evidence_invalidates_docs_but_not_code(self):
        self.assertEqual(self.run_step(), 1)
        with self.state.writer():
            self.assertEqual(self.state.run("docs", self.argv, True), 0)
        progress = Path("docs/进度/v1.2-dev/record.md")
        progress.parent.mkdir(parents=True)
        progress.write_text("first verification")
        self.assertEqual(self.run_step(), 2)
        self.git("add", str(progress))
        Path("docs/进度/README.md").write_text("record")
        self.assertEqual(self.run_step(), 2)
        self.state.report()
        self.assertIn("full-go: passed", self.log.getvalue())
        self.assertIn("docs: stale", self.log.getvalue())
        with self.state.writer():
            self.assertEqual(self.state.run("docs", self.argv, True), 0)
        self.assertEqual(len(Path(".campusos/count").read_text()), 3)
        progress.with_suffix(".go").write_text("source")
        self.assertEqual(self.run_step(), 4)

    def test_age_and_lock(self):
        self.run_step()
        with self.state.writer():
            with self.assertRaises(RuntimeError):
                with TaskState("scope", "v1.2-dev").writer():
                    self.fail("concurrent writer allowed")
        payload = json.loads(self.state.path.read_text())
        payload["checks"]["full-go"]["at"] = 1
        self.state.path.write_text(json.dumps(payload))
        self.assertEqual(self.run_step(), 2)

    def test_refuse_unsafe_paths_or_phases(self):
        for task, stage in [("../other", "v1.2-dev"), ("ok", "../stage")]:
            with self.assertRaises(ValueError):
                TaskState(task, stage)
        with self.state.writer():
            with self.assertRaises(ValueError):
                self.state.checkpoint("save this secret")
        Path(".gitignore").unlink()
        with self.assertRaises(ValueError):
            self.run_step()

    @unittest.skipIf(os.name == "nt", "symlinks may need Windows developer mode")
    def test_refuse_symlink_parent(self):
        Path("other").mkdir()
        Path(".campusos").symlink_to("other")
        with self.assertRaises(ValueError):
            self.run_step()
        self.assertFalse(Path("other/agent").exists())
