# CampusOS 仓库 Skill 映射与直用说明

> 更新时间：2027-01-01

## 结论

CampusOS 的 Skill 不再依赖开发者手工复制到个人系统目录。规范源文件保存在 `skills/sources/`，仓库根目录
`.agents/skills/` 保存可提交的轻量发现桥接。开发者从 GitHub clone 后，在仓库内启动 Codex 即可直接调用。

## 为什么不用仓库符号链接

Codex 支持符号链接 Skill，但 Windows 的 Git 符号链接检出依赖开发者模式、权限和 `core.symlinks`。为了让
Windows 与 Linux clone 后行为一致，本仓库提交普通目录和桥接 `SKILL.md`；桥接只负责发现，实际说明仍从
`skills/sources/<skill-name>/` 读取，避免维护两份完整源文件。

## 目录

| 路径 | 作用 | 是否手工编辑 |
| --- | --- | --- |
| `skills/sources/<skill-name>/` | Skill 唯一规范源文件 | 是 |
| `skills/guides/` | 开发者使用说明 | 是 |
| `.agents/skills/<skill-name>/` | Codex 仓库级发现桥接 | 由同步脚本生成 |

## Clone 后使用

在仓库根目录或任意子目录启动 Codex，然后输入：

```text
$campusos-project-onboarding
```

也可以使用 `$campusos-dev-nocommit`、`$campusos-docker-development`、`$campusos-webui-regression` 等。
无需修改 `%USERPROFILE%\.codex\skills`、`%USERPROFILE%\.agents\skills`、`~/.codex/skills` 或
`~/.agents/skills`。如果一个已经打开的 Codex 会话没有刷新列表，重启一次 Codex。

## 维护

项目入口以 [项目状态](../../config/project-status.json) 为准，架构目标见[规划入口](../../docs/plan/README.md)。同步证据写入 `development_stage` 对应的进度目录。

修改规范源文件后执行：

```powershell
python .\skills\sources\campusos-skill-repository-sync\scripts\sync_skill_bridges.py --root . --write
python .\skills\sources\campusos-skill-repository-sync\scripts\sync_skill_bridges.py --root . --check
```

Linux：

```bash
python3 skills/sources/campusos-skill-repository-sync/scripts/sync_skill_bridges.py --root . --write
python3 skills/sources/campusos-skill-repository-sync/scripts/sync_skill_bridges.py --root . --check
```

规范源的正文中保留一行 `> 更新时间：YYYY-MM-DD`，使用北京时间的实际更新日期。同步脚本校验日期后原样传给发现入口。日期缺失、重复、无效或桥接目录多余时，检查会报错。脚本保留已有额外目录，无变化的文件不会重复写入。
