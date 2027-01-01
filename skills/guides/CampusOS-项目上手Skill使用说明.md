# CampusOS 项目上手 Skill 使用说明

> 2027-01-01（Asia/Shanghai）
> Skill：`campusos-project-onboarding`
> 运行版本 `v1.1.0-dev`，开发阶段 `v1.2-dev`，新规划分为 A、B、C 三阶段。

## 1. 什么时候使用

在新 Agent 接手项目、上下文压缩后继续开发、审查版本完成度或准备修改架构前，先使用该 Skill。它会先
建立当前版本、三端边界、迁移链、文档权威性和验证命令的共同上下文，避免从旧 v0.5/v0.6 文档开始工作。

推荐提示：

```text
Use $campusos-project-onboarding to understand the current CampusOS project status before working.
```

或者：

```text
先使用 campusos-project-onboarding 核对当前 CampusOS 基线，再处理这个任务。
```

## 2. Skill 结构

```text
skills/sources/campusos-project-onboarding/
├── SKILL.md
├── agents/openai.yaml
├── references/current-project-status.md
└── scripts/
    ├── context_snapshot.sh
    └── project_context.py
```

| 文件 | 作用 |
| --- | --- |
| `SKILL.md` | 定义上手步骤、必读文件和按影响选择的验证 |
| `current-project-status.md` | 当前计划、架构入口、验证环境和历史阶段 |
| `context_snapshot.sh` | 只读输出工作树、计划权威入口、最新进度、migration、Help/Skill 和关键目录 |
| `project_context.py` | 与两个开发任务检查脚本共享计划和进度读取逻辑 |
| `openai.yaml` | Skill 的界面元数据 |

## 3. 当前快照覆盖什么

- Go 模块化单体、浏览器双端、个人 API、Windows 独立交付。
- 管理规则与个人插件、站点模型与个人模型、静态风格包各自的执行范围。
- PostgreSQL 迁移清单、当前计划、同阶段最新进度和关键代码路径。
- 原生开发、Docker 开发、临时 PostgreSQL 和独立发布检查。
- Windows 真机验收、签名状态以及与已完成交叉验证的区别。
- Help 文档与当前计划入口。

快照不是代码事实的替代品。具体任务仍要读取所属模块、Port、migration、路由和测试。

## 4. 运行动态快照

```bash
./skills/sources/campusos-project-onboarding/scripts/context_snapshot.sh
```

脚本只读 [项目状态](../../config/project-status.json)，根据 `plan` 展示[架构规划入口](../../docs/plan/README.md)。上手快照列出当前阶段最近 30 份编号进度，日常检查仅列最近 5 份。续做先按[开发流程](CampusOS-dev流程Skill使用说明.md#中断后继续)核对本地记录和运行中的命令。
A、B、C 三阶段的目标与验收由[实施路线](../../docs/plan/04-实施路线与验收.md)说明，实测结果见[验收索引](../../docs/evidence/README.md)，改造前资料见[还原说明](../../archive/legacy/v1.2.367/README.md)。

## 5. 推荐工作顺序

```text
campusos-project-onboarding
  -> 确认 Core / Feature / Plugin / Resource 归属
  -> 读取所属代码、migration、前端和当前文档
  -> 使用 campusos-dev-nocommit 或 campusos-dev-workflow
  -> Docker 问题使用 campusos-docker-development
  -> WebUI 问题使用 campusos-webui-regression
  -> 按影响运行测试、构建、架构和发布门禁
  -> 更新唯一权威文档和进度证据
```

开始修改前必须运行：

```bash
git status --short
```

不要覆盖其他开发者的改动，也不要把计划中的能力描述成已实现。

## 6. 维护与验证

以下变化需要同步该 Skill：

| 变化 | 更新位置 |
| --- | --- |
| 发布版本或版本路线变化 | `current-project-status.md`、计划总结链接 |
| 新增领域、跨域流程或目录迁移 | 物理布局和实际入口 |
| 新增 migration | migration 基线 |
| Docker/端口/启动方式变化 | Run Modes |
| 完成原受控限制 | Important Boundaries |
| 文档入口变化 | Documentation Authority |

验证：

```bash
bash -n skills/sources/campusos-project-onboarding/scripts/context_snapshot.sh
./skills/sources/campusos-project-onboarding/scripts/context_snapshot.sh
python <skill-creator目录>/scripts/quick_validate.py skills/sources/campusos-project-onboarding
git diff --check
```

仓库副本是版本化事实源，`.agents/skills/campusos-project-onboarding/` 是可提交的发现桥接。clone 后从仓库内
启动 Codex 即可直接调用，不需要安装到用户目录；若已打开的会话未刷新，重启 Codex 一次。
