#!/usr/bin/env python3
"""Check the Admin schema catalog and generate the offline reference.

Only the table/owner mapping is extracted from migrations. PostgreSQL is the
authority on effective columns, constraints, and indexes (make database-check).
"""
import argparse
from collections import Counter, defaultdict
import json
from pathlib import Path
import re
import sys

MIGRATIONS = Path("migrations/modular")
CATALOG = Path("apps/admin/src/features/architecture/catalog")
GUIDE = Path("docs/architecture/数据库目录.md")
ER_GUIDE = Path("docs/architecture/数据库ER图.md")
TABLE = re.compile(r"^CREATE TABLE ([a-z][a-z0-9_]*\.[a-z][a-z0-9_]*)\s*\(", re.MULTILINE)


def collect(root):
    chain = []
    owners = {}
    for step, file in enumerate(sorted((root / MIGRATIONS).glob("*.sql")), 1):
        if not re.fullmatch(f"{step:06d}_[a-z0-9_]+[.]sql", file.name):
            raise ValueError(f"unexpected migration order or name {file.name}")
        names = TABLE.findall(file.read_text(encoding="utf8"))
        for name in names:
            if name in owners:
                raise ValueError(f"duplicate table {name}")
            owners[name] = file.name
        chain.append({"file": file.name, "tables": names})
    if not owners:
        raise ValueError("no schema definitions")
    view = {}
    for file in sorted((root / CATALOG / "domains").glob("*.json")):
        items = json.loads(file.read_text(encoding="utf8"))
        for item in items:
            name = file.stem + "." + item["name"]
            if name in view or not item["title"].strip() or not item["purpose"].strip():
                raise ValueError("duplicate or incomplete table " + name)
            if not isinstance(item.get("references", {}), dict) or not isinstance(item.get("indexes", []), list):
                raise ValueError(f"invalid references or indexes in {name}")
            fields = item["fields"]
            if not fields or len(set(fields)) != len(fields):
                raise ValueError("missing or repeated columns in " + name)
            if owners.get(name) != item.get("migration"):
                raise ValueError(f"{name} was created in {owners.get(name)}")
            view[name] = item
    if set(view) != set(owners):
        raise ValueError("catalog and SQL disagree on " + ", ".join(sorted(set(view) ^ set(owners))))
    for name, item in view.items():
        for field, reference in item.get("references", {}).items():
            parent, _, column = reference.rpartition(".")
            if field not in item["fields"] or column not in view.get(parent, {}).get("fields", []):
                raise ValueError(f"unknown foreign key endpoint {name}.{field} -> {reference}")
    return chain, view


def render(chain, tables):
    owners = Counter(name.split(".")[0] for name in tables)
    lines = ["# 数据库目录", "",
             f"当前链含 {len(chain)} 个迁移、{len(owners)} 个模式和 {len(tables)} 张表。"
             "本页由 `make database-er` 生成。字段与外键的实际定义通过 `make database-check` 对照 PostgreSQL 复验。",
             "", f"[数据库 ER 图]({ER_GUIDE.name}) · [安装与回退](../../migrations/README.md) · "
             "[管理端目录](../../apps/admin/src/features/architecture/catalog/domains/)",
             "", "外键列只列出数据库约束。跨业务域通过 API 核对的对象关系不当作物理外键。下方序号链接到相应建表迁移。"]
    for owner, count in sorted(owners.items()):
        lines += ["", f"## {owner}（{count} 张表）", "",
                  "| 表与建表序号 | 用途 | 字段 | 显式索引 | 外键 |", "| --- | --- | --- | --- | --- |"]
        for name, table in sorted(tables.items()):
            if not name.startswith(owner + "."):
                continue
            refs = [f"{a} → {b}" for a, b in table.get("references", {}).items()]
            migration = table["migration"]
            code = lambda parts: "、".join(f"`{x}`" for x in parts) or "无"
            lines.append(f"| `{name}` [{migration[:6]}](../../migrations/modular/{migration}) "
                         f"| {table['title']}。{table['purpose'].replace('|', '｜')} | {code(table['fields'])} "
                         f"| {code(table.get('indexes', []))} | {code(refs)} |")
    return "\n".join(lines) + "\n"


def render_er(chain, tables):
    schemas = defaultdict(list)
    for name in sorted(tables):
        schemas[name.split(".", 1)[0]].append(name)

    references = sum(len(table.get("references", {})) for table in tables.values())
    lines = [
        "# 数据库 ER 图", "",
        f"当前迁移截至 `{chain[-1]['file'][:6]}`，覆盖 {len(schemas)} 个 schema、"
        f"{len(tables)} 张表和 {references} 个外键列。运行 `make database-er` 可随数据库目录一起更新。",
        "",
        "每个框是一张表。箭头从含外键的表指向被引用的表，线上标出源字段和目标字段。"
        "同一对表之间的外键列合在一条线上显示，具体约束组合以迁移 SQL 为准。",
        "",
        "跨业务模块通过 API 核对的归属关系请参阅存储边界。"
        "遇到不渲染 Mermaid 的阅读器，可以在数据库目录的外键列查看相同信息。",
        "",
        f"[字段、索引与迁移]({GUIDE.name}) · [数据存储与备份边界](数据存储与备份边界.md)",
        "",
        "[账号、会话与设备](#identity) · [论坛帖子](#community) · [个人文档](#documents) · "
        "[文件](#assets) · [管理插件](#extensions) · [管理模型](#inference)",
        "",
        " · ".join(f"[`{schema}`](#{schema})" for schema in schemas),
    ]
    for schema, names in schemas.items():
        edges = defaultdict(list)
        for source in names:
            for field, reference in sorted(tables[source].get("references", {}).items()):
                target, column = reference.rsplit(".", 1)
                edges[source, target].append(f"{field} → {column}")

        nodes = sorted(set(names) | {target for _, target in edges})
        ids = {name: f"t{index}" for index, name in enumerate(nodes, 1)}
        lines += ["", f"## {schema}", "", "```mermaid", "flowchart LR"]
        for name in nodes:
            lines.append(f'    {ids[name]}["{name}"]')
        for (source, target), labels in sorted(edges.items()):
            label = "<br/>".join(labels)
            lines.append(f'    {ids[source]} -->|"{label}"| {ids[target]}')
        lines.append("```")

    return "\n".join(lines) + "\n"


def run(root, write=False):
    chain, tables = collect(root)
    generated = {CATALOG / "migrations.json": json.dumps(chain, ensure_ascii=False, indent=2) + "\n",
                 GUIDE: render(chain, tables),
                 ER_GUIDE: render_er(chain, tables)}
    for name, expected in generated.items():
        target = root / name
        if write:
            target.write_text(expected, encoding="utf8", newline="\n")
        elif not target.is_file() or target.read_text(encoding="utf8") != expected:
            raise ValueError(f"{name} is stale. Run make database-er")
    return {"migration_count": len(chain), "latest_migration": chain[-1]["file"][:6],
            "schema_tables": sorted(tables), "explicit_foreign_keys": sum(len(t.get("references", {})) for t in tables.values()),
            "fields": sum(len(t["fields"]) for t in tables.values())}


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--root", type=Path, default=Path.cwd())
    parser.add_argument("--write", action="store_true")
    parser.add_argument("--json", action="store_true")
    args = parser.parse_args()
    try:
        result = run(args.root.resolve(), args.write)
    except (ValueError, KeyError, OSError, TypeError) as exc:
        print(f"Catalog validation failed: {exc}", file=sys.stderr)
        return 1
    if args.json:
        print(json.dumps(result, ensure_ascii=False, indent=2))
    else:
        print(f"{result['migration_count']} migrations, {len(result['schema_tables'])} tables, "
              f"{result['fields']} columns, {result['explicit_foreign_keys']} reference columns")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
