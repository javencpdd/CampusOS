"""Exercise both entry points without invoking Go, pnpm or Docker."""
import os
from pathlib import Path
import shutil
import subprocess
import sys
import tempfile
import unittest

from impact import plan_checks

HERE = Path(__file__).resolve().parent
SCRIPT = HERE / "check_task.py"
BASH = HERE / "check_task.sh"
COMMIT_BASH = HERE.parents[1] / "campusos-dev-workflow/scripts/check_task.sh"


class PlanTests(unittest.TestCase):
    def test_empty_readonly_and_docs_avoid_go(self):
        self.assertEqual(plan_checks(set()).level, "L0")
        self.assertEqual(plan_checks({"go.mod"}, "L0", "true").steps, {})
        docs = plan_checks({"README.md", "docs/指南.md", "internal/domains/identity/README.md"})
        self.assertEqual(docs.level, "L1")
        self.assertEqual(set(docs.steps), {"docs"})
        self.assertNotIn("docs-browser", docs.steps["docs"])
        self.assertIn("docs-browser", plan_checks({"docs-site/guide/intro.md"}).steps["docs"])

    def test_local_changes_avoid_full_suite(self):
        path = {"internal/domains/community/internal/domain/threads.go"}
        self.assertEqual(plan_checks(path).level, "L2")
        self.assertNotIn("full-go", plan_checks(path).steps)
        self.assertIn("full-go", plan_checks(path, "L3").steps)
        css = plan_checks({"apps/admin/src/theme.css"})
        self.assertEqual(css.level, "L1")
        self.assertEqual(css.steps["project"], ["make", "ui-test", "admin-build"])

    def test_high_risk_and_shared_prerequisites(self):
        for paths in [{"internal/domains/identity/internal/usecase/accounts.go"},
                      {"internal/domains/a/a.go", "internal/domains/b/b.go"},
                      {"apps/web/src/App.vue", "internal/domains/a/item.go"},
                      {"migrations/modular/add.sql"}]:
            with self.subTest(paths=paths):
                plan = plan_checks(paths, "L1")
                self.assertEqual(plan.level, "L3")
                self.assertEqual(plan.steps["full-go"], ["make", "test"])
                targets = plan.steps["project"]
                self.assertIn("browser", targets)
                self.assertNotIn("web-build", targets)
                self.assertNotIn("admin-build", targets)
                self.assertNotIn("contracts-check", targets)
        self.assertIn("lineages", targets)
        self.assertIn("database-check", targets)
        self.assertIn("visual", plan_checks({"resources/themes/test/index.css"}).steps["project"])

    def test_go_overrides(self):
        self.assertIn("full-go", plan_checks({"README.md"}, run_go="true").steps)
        skip = plan_checks({"go.mod"}, run_go="false")
        self.assertNotIn("full-go", skip.steps)
        self.assertIn("跳过", " ".join(skip.notes))
        with self.assertRaises(ValueError):
            plan_checks({"README.md"}, run_go="sometimes")

    def test_specialists(self):
        self.assertEqual(plan_checks({"compose.dev.yml"}).steps["project"], ["make", "docker-dev-test"])
        self.assertIn("docker-deploy-check", plan_checks({"deploy/docker/modular/init-db.sh"}).steps["project"])
        skills = plan_checks({"skills/sources/one/scripts/check.py"})
        self.assertEqual(skills.level, "L2")
        self.assertEqual(set(skills.steps), {"skills", "docs"})
        plugin = plan_checks({"plugins/admin/review-hints/manifest.json"})
        self.assertIn("./tools/adminpack/...", plugin.steps["focused-go"])
        self.assertIn("admin-kit-check", plugin.steps["project"])
        self.assertIn("qqbot-check", plan_checks({"integrations/napcat-campusos/config.js"}).steps["docs"])


class EntrypointTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.env = {k: v for k, v in os.environ.items() if not k.startswith("GIT_")}
        self.env.update(CAMPUSOS_SKILL_RUN_GO="auto", CODEX_HOME=tmp.name,
                        GIT_CONFIG_NOSYSTEM="1", GIT_CONFIG_GLOBAL=os.devnull)
        subprocess.run(["git", "init", "-q"], cwd=self.root, check=True, env=self.env)
        self.write("config/project-status.json", '{"development_stage":"v3.7-dev","plan":"docs/plan.md"}')
        self.write("docs/plan.md")
        self.write(".gitignore", ".campusos/\n")
        self.write("README.md")
        self.write("internal/domains/community/rule.go")
        subprocess.run(["git", "add", "."], cwd=self.root, env=self.env, check=True)
        self.write("docs/说明 文档.md")
        self.write("internal/domains/identity/auth.go")
        self.write("scripts/check-line-endings.py", "print('checked line endings')\n")
        self.write("Makefile", "docs-links readme-check version-check:\n\t@echo 'checked $@'\n"
                   "test:\n\t@echo 'unexpected full test'\n\t@exit 1\n")

    def write(self, name, data=""):
        path = self.root / name
        path.parent.mkdir(parents=True, exist_ok=True)
        path.write_text(data, encoding="utf-8")

    def call(self, *args, entry=SCRIPT, expected=0):
        prefix = ["bash"] if entry.suffix == ".sh" else [sys.executable, "-I", "-B", "-X", "utf8"]
        result = subprocess.run([*prefix, str(entry), str(self.root), *args], env=self.env,
                                capture_output=True, encoding="utf-8")
        self.assertEqual(result.returncode, expected, result.stdout + result.stderr)
        return result.stdout

    def test_scoped_plan_includes_staged_unstaged_deleted_and_untracked(self):
        self.assertIn("L3", self.call("--plan"))
        self.assertIn("L1", self.call("--plan", "--scope", "README.md", "--scope", "docs/说明 文档.md"))
        plan = self.call("--plan", "--scope", "internal/domains/community")
        self.assertIn("bash scripts/with-test-postgres.sh go test", plan)
        self.assertIn("./internal/domains/community/...", plan)
        (self.root / "internal/domains/community/rule.go").unlink()
        self.assertIn("L2", self.call("--plan", "--scope", "internal/domains/community"))
        for invalid in ["../", "unknown", "docs/*", ":(top)", "/tmp"]:
            self.call("--plan", "--scope", invalid, expected=2)
        self.call("--reuse", expected=2)
        self.call("--checkpoint", "done", "--task", "skills", "--level", "L0", expected=2)
        self.assertFalse((self.root / ".campusos").exists())

    def test_integration_change_alone_runs_isolated_target(self):
        self.write("tests/integration/http/profile_test.go")
        plan = self.call("--scope", "tests/integration", "--plan")
        self.assertIn("bash scripts/with-test-postgres.sh go test", plan)
        self.assertIn("./tests/integration/http/...", plan)
        self.assertNotIn("make test", plan)

    def test_full_suite_avoids_repeating_integration_and_nested_packages(self):
        self.write("tests/integration/http/profile_test.go")
        self.write("internal/connectors/relay.go")
        self.write("internal/connectors/mail/health.go")
        plan = self.call("--plan")
        self.assertIn("make test", plan)
        self.assertIn("./internal/connectors/...", plan)
        self.assertNotIn("./internal/connectors/mail/...", plan)
        self.assertNotIn("./tests/integration/http/...", plan)

    def test_no_write_or_execution_for_inquiry(self):
        self.env["CAMPUSOS_SKILL_RUN_GO"] = "true"
        output = self.call("--level", "L0", "--task", "read-only")
        self.assertNotIn("checked line endings", output)
        self.assertIn("v3.7-dev", output)
        self.call("--resume")
        self.assertFalse((self.root / ".campusos").exists())

    @unittest.skipUnless(shutil.which("bash") and shutil.which("make"), "Bash and make needed")
    def test_both_shell_entries_execute_only_scoped_checks_and_resume(self):
        self.write("skills/campusos-dev-nocommit/SKILL.md")
        args = ["v3.7-dev", "--scope", "README.md", "--task", "docs"]
        first = self.call(*args, entry=BASH)
        self.assertIn("checked docs-links", first)
        self.assertIn("review", self.call("--resume", "--task", "docs"))
        again = self.call(*args, "--reuse", entry=COMMIT_BASH)
        self.assertIn("checked line endings", again)
        self.assertIn("docs: reused", again)
        self.assertNotIn("checked docs-links", again)
        self.write("docs/说明 文档.md", "changed\n")
        self.assertIn("checked docs-links", self.call(*args, "--reuse", entry=BASH))
        self.assertNotIn("unexpected full test", first + again)
        # The commit-capable entry is also a read-only validator for Git.
        self.assertNotEqual(subprocess.run(["git", "rev-parse", "--verify", "-q", "HEAD"],
                                           cwd=self.root, env=self.env, capture_output=True).returncode, 0)
