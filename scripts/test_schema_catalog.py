import json
from pathlib import Path
import tempfile
import unittest

from scripts import schema_catalog as catalog


class CatalogChecks(unittest.TestCase):
    def setUp(self):
        base = tempfile.TemporaryDirectory()
        self.addCleanup(base.cleanup)
        self.root = Path(base.name)
        files = self.root / catalog.MIGRATIONS
        files.mkdir(parents=True)
        (self.root / catalog.GUIDE).parent.mkdir(parents=True)
        (files / "000001_example.sql").write_text("CREATE TABLE demo.test (id int PRIMARY KEY);")
        (files / "000002_change.sql").write_text("ALTER TABLE demo.test ADD label text;")
        self.path = self.root / catalog.CATALOG / "domains/demo.json"
        self.path.parent.mkdir(parents=True)
        self.item = {"name": "test", "fields": ["id", "label"], "title": "表", "purpose": "目录测试",
                     "migration": "000001_example.sql"}
        self.path.write_text(json.dumps([self.item]))

    def test_generation_and_drift(self):
        self.assertEqual(catalog.run(self.root, True)["migration_count"], 2)
        self.assertEqual(catalog.run(self.root)["schema_tables"], ["demo.test"])
        (self.root / catalog.GUIDE).write_text("outdated")
        with self.assertRaisesRegex(ValueError, "stale"):
            catalog.run(self.root)

    def test_reject_incorrect_origin_and_keys(self):
        for override in [{"migration": "000002_change.sql"}, {"name": "missing"}, {"references": None},
                         {"references": {"id": "demo.test.missing"}}, {"fields": ["id", "id"]}]:
            self.path.write_text(json.dumps([dict(self.item, **override)]))
            with self.subTest(override=override), self.assertRaises(ValueError):
                catalog.collect(self.root)
