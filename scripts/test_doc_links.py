"""Documentation navigation and date checks using an isolated checkout."""
import importlib.util
import json
import re
from pathlib import Path
import subprocess
import sys
import tempfile
import unittest


ROOT = Path(__file__).resolve().parents[1]


def load_script(filename):
    spec = importlib.util.spec_from_file_location(filename.stem, filename)
    module = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(module)
    return module


docs = load_script(ROOT / "scripts/check-doc-links.py")
bridges = load_script(ROOT / "skills/sources/campusos-skill-repository-sync/scripts/sync_skill_bridges.py")


class LinkTests(unittest.TestCase):
    def test_local_and_cross_page_fragments(self):
        page = ROOT / "docs/README.md"
        self.assertEqual(docs.resolve(page, "#标题"), page)
        self.assertEqual(docs.resolve(page, "plan/README.md#实施记录"), ROOT / "docs/plan/README.md")
        self.assertEqual(docs.normalize_target("guide.md#%E6%97%A5%E6%9C%9F"), "guide.md#日期")

    def test_anchors_ignore_examples_and_disambiguate_headings(self):
        sample = """# [My API](guide.md) 与 `SDK`
## 设置
### 设置
<a id="details"></a>
```md
# 示例
```
"""
        self.assertEqual(docs.markdown_anchors(sample), {"my-api-与-sdk", "设置", "设置-1", "details"})


class PortalTests(unittest.TestCase):
    def test_fenced_example_is_not_a_navigation_link(self):
        audit = ROOT / "skills/sources/campusos-readme-update/scripts/audit_readme_structure.py"
        with tempfile.TemporaryDirectory() as tmp:
            root = Path(tmp)
            (root / "README.md").write_text(
                "# 站点\n## 当前状态\n## 快速开始\n## 文档\n[入口](docs/README.md)\n", encoding="utf-8"
            )
            (root / "docs").mkdir()
            (root / "docs/note.md").write_text("# 笔记", encoding="utf-8")
            portal = root / "docs/README.md"
            portal.write_text("[首页](../README.md)\n```md\n[笔记](note.md)\n```\n", encoding="utf-8")
            command = [sys.executable, "-B", str(audit), "--root", tmp, "--require-all-docs", "--json"]
            audit_result = subprocess.run(command, capture_output=True, check=False)
            self.assertEqual(audit_result.returncode, 1)
            self.assertIn("note.md", json.loads(audit_result.stdout)["errors"][0])
            portal.write_text("[首页](../README.md)\n[笔记](note.md)\n", encoding="utf-8")
            subprocess.run(command, capture_output=True, check=True)


class ProgressTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.folder = Path(tmp.name)
        self.stage = "v1.2-dev"
        (self.folder / self.stage).mkdir()
        self.record = self.folder / self.stage / "v1.2.1-dev.md"
        self.record.write_text("# 进度\n\n> 2026-12-31 · 测试\n", encoding="utf-8")
        self.row = "| 2026-12-31 | [记录](v1.2-dev/v1.2.1-dev.md) | 测试 |\n"

    def errors(self, rows, updated="2027-01-01"):
        index = f"# 进度\n\n> 更新于 {updated}\n\n{rows}"
        (self.folder / "README.md").write_text(index, encoding="utf-8")
        return docs.progress_errors(self.folder, self.stage)

    def test_historical_day_can_precede_index_day(self):
        self.assertEqual(self.errors(self.row), [])

    def test_missing_or_duplicate_record(self):
        for rows in ("", self.row * 2):
            with self.subTest(rows=rows):
                self.assertIn("expected one", self.errors(rows)[0])

    def test_wrong_date_and_stale_index(self):
        self.assertIn("differs", self.errors(self.row.replace("2026-12-31", "2027-01-01"))[0])
        self.assertIn("predates", self.errors(self.row, "2026-12-30")[0])

    def test_invalid_calendar_date(self):
        self.record.write_text("> 2026-02-29\n", encoding="utf-8")
        self.assertIn("YYYY-MM-DD", self.errors(self.row)[0])
        self.assertIn("invalid", self.errors(self.row, "2027-02-30")[-1])


class PlanContractTests(unittest.TestCase):
    """Keep the operations in the two implementation chapters aligned with the site."""

    def operations(self, chapter, prefix):
        text = (ROOT / "docs/plan" / chapter).read_text(encoding="utf-8")
        paths = re.findall(r"`(GET|PUT|POST|PATCH|DELETE) (/[^\s`?]+)(?:\?[^`]*)?`", text)
        return {(method, path if path.startswith("/api/") else prefix + path) for method, path in paths}

    def contract(self, name, *prefixes):
        spec = json.loads((ROOT / f"contracts/http/{name}.openapi.json").read_text(encoding="utf-8"))
        return {
            (method.upper(), path)
            for path, actions in spec["paths"].items()
            if not prefixes or path.startswith(prefixes)
            for method in actions if method in {"get", "put", "post", "patch", "delete"}
        }

    def test_personal_api_and_device_management(self):
        expected = (
            self.contract("personal-v1")
            | self.contract("web", "/api/account/devices")
            | self.contract("admin", "/api/admin/personal-access")
        )
        self.assertSetEqual(expected, self.operations("03-数据与交互合同.md", "/api/personal/v1"))

    def test_admin_plugins_and_models(self):
        expected = self.contract("admin", "/api/admin/extensions", "/api/admin/review/queue/hints", "/api/admin/inference")
        self.assertSetEqual(expected, self.operations("05-管理端插件与模型.md", "/api/admin"))


class BridgeDateTests(unittest.TestCase):
    def setUp(self):
        tmp = tempfile.TemporaryDirectory()
        self.addCleanup(tmp.cleanup)
        self.root = Path(tmp.name)
        self.source = self.root / "skills/sources/example/SKILL.md"
        self.source.parent.mkdir(parents=True)
        self.bridge = self.root / ".agents/skills/example/SKILL.md"

    def source_date(self, day):
        header = "---\nname: example\ndescription: Fixture\n---\n\n# Example\n\n"
        self.source.write_text(header + day + "\n", encoding="utf-8")

    def test_copy_source_day_and_detect_drift(self):
        self.source_date("> 更新时间：2026-12-31（Asia/Shanghai）")
        self.assertEqual(bridges.synchronize(self.root, True), [])
        self.assertIn("> 更新时间：2026-12-31\n", self.bridge.read_text(encoding="utf-8"))
        self.source_date("> 更新时间：2027-01-01")
        self.assertIn("stale bridge", bridges.synchronize(self.root, False)[0])
        self.assertEqual(bridges.synchronize(self.root, True), [])
        self.assertEqual(bridges.synchronize(self.root, False), [])

    def test_ambiguous_dates_are_rejected_before_writing(self):
        for day in ("", "> 更新时间：2027-02-29", "> 更新时间：2027-01-01\n> 更新时间：2027-01-02"):
            with self.subTest(day=day):
                self.source_date(day)
                self.assertTrue(bridges.synchronize(self.root, True))
                self.assertFalse(self.bridge.exists())
