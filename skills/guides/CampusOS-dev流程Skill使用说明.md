# CampusOS 开发流程 Skill 使用说明

> 更新时间：2027-01-01（Asia/Shanghai）

## 选择入口

| 使用意图 | 技能 | Git 行为 |
| --- | --- | --- |
| 开发、修复、文档、继续上次任务 | [campusos-dev-nocommit](../sources/campusos-dev-nocommit/SKILL.md) | 保留已有工作，不暂存、不提交、不推送 |
| 用户明确要求本地提交 | [campusos-dev-workflow](../sources/campusos-dev-workflow/SKILL.md) | 核对范围并只提交授权内容，不自动推送 |

两个入口共用[开发流程与验证矩阵](../sources/campusos-dev-nocommit/references/campusos-versioned-dev.md)及[检查程序](../sources/campusos-dev-nocommit/scripts/check_task.py)。检查程序本身永远不执行提交或推送。同名个人技能可能指向旧版本，仓库内使用 `.agents/skills/` 指向的 `skills/sources/`。脚本仅提示发现同名目录，不读其内容，也不替换个人安装。

`config/project-status.json` 的 `plan` 指向[统一规划](../../docs/plan/README.md)，`development_stage` 选择[进度目录](../../docs/进度/README.md)。实际运行版本另查当前制品。主开发技能统一安排本任务的检查、验证证据和交付，按需引用 [Docker](CampusOS-Docker开发Skill使用说明.md)、[界面回归](CampusOS-WebUI回归Skill使用说明.md)、[数据库](CampusOS-数据架构同步Skill使用说明.md)、[文档](CampusOS-README更新Skill使用说明.md)及[技能同步](CampusOS-仓库Skill映射与直用说明.md)。

## 分级与范围

| 等级 | 示例 | 要做的检查与记录 |
| --- | --- | --- |
| L0 只读 | 解释命令、查看状态、分析架构 | 查看所需证据，保留工作区和服务现状，不新建记录 |
| L1 轻量 | 命令注释、README、局部 CSS | 差异、换行与相关文档或页面检查。按需记录 |
| L2 常规 | 单领域修复、启动器或技能脚本改动 | 对应包、构建、用户路径和专项测试。一项独立交付一份进度 |
| L3 核心 | 认证、授权、迁移、跨端、发布 | 定向测试后运行受影响系统全量回归及隔离演练，记录失败路径、回退和未覆盖项 |

`--plan` 预览，`--level L0` 只读。`--level L1` 至 `L3` 指定最低等级。路径规则不能识别所有业务风险，权限、共同依赖和关键行为须人工核对，必要时提高等级。进度文档不因换会话或多次复测重复编号，同一进行中任务按日期补充结论。新的独立交付按最大数字后缀加一，同步索引和上海日期。

### 日常使用

Linux 和 Git Bash 在仓库根执行。示例中的路径需要替换成本任务确有改动的文件或目录。

```bash
check=skills/sources/campusos-dev-nocommit/scripts/check_task.sh

# 查看当前工作树的分级与拟执行命令，不跑测试
"$check" --plan

# 工作区还有其他任务时，按路径选定范围再执行
"$check" --scope README.md --plan
"$check" --scope README.md

# 跨端修改可以多次指定范围，并显式提高等级
"$check" --scope apps/web/src/features/identity --scope internal/domains/identity --level L3 --plan
```

Windows PowerShell 可直接使用同一个 Python 入口。预览只需要 Git 和 Python 3.10 以上版本。执行测试还需具备对应的 Make、Bash、Go、Node 或 Docker 环境。

```powershell
$check = 'skills/sources/campusos-dev-nocommit/scripts/check_task.py'
py -3 -I -B -X utf8 $check --scope README.md --plan
```

兼容旧参数 `check_task.sh [仓库路径] [vX.Y-dev]`，也可以单独传入阶段。默认覆盖所有暂存、未暂存、删除和未跟踪改动。`--scope` 为仓库相对路径，支持重复传入，禁止通配符、越界和未命中。它只决定检查项目，基础检查和验证输入仍看整个工作树。不要借此遗漏同一任务的变更。

- `CAMPUSOS_SKILL_RUN_GO=auto` 按影响选择。轻量文档不会触发全量 Go 回归。`true` 强制增加 `make test`，`false` 明确跳过该项，仍会执行必要的定向 Go、架构或浏览器目标。跳过的必验项须明确说明。只读与预览始终不启动测试。
- `make skill-check` 在临时仓库和模拟环境验证两个开发入口、续做检查与 Docker 诊断，已纳入 `make check`。变更技能还须同步桥接及核对技能格式。
- 脚本列出的检查完成后，仍需按用户场景核对实际功能。运行环境、交互验收和未自动覆盖的专项测试由主流程补齐。

## 中断后继续

先查看用户目标、工作树、未退出的命令和上次结果。对需要跨会话的任务，选定一个无敏感信息的短标识，首字符为小写字母，后续仅小写字母、数字和连字符，最多 40 个字符。下面示例以技能改动为范围。

```bash
check=skills/sources/campusos-dev-nocommit/scripts/check_task.sh

# 开始实现前可选记录任务，后续沿用同一标识
"$check" --task v1-2-372 --checkpoint implement
"$check" --task v1-2-372 --scope skills --scope .agents/skills

# 中断恢复时先查看最近记录，再核对本任务与当前工作区
"$check" --resume
"$check" --resume --task v1-2-372

# 确认同一任务、外部环境与产物仍有效后，复用未失效的成功项
"$check" --task v1-2-372 --scope skills --scope .agents/skills --reuse

# 用户目标、专项验收和文档都已复核后标记完成
"$check" --task v1-2-372 --checkpoint done
```

- 未指定 `--task` 时不保存检查点。指定后在已忽略的 `.campusos/agent/` 按阶段和标识互斥写入。只记录检查名、时间、阶段、状态和摘要，不保存命令原文、环境变量值或日志。`verify` 表示执行检查，`review` 表示等待复核。`unfinished` 需核对进程，`failed`、`interrupted` 和 `stale` 需处理后复验。
- 显式 `--reuse` 才允许复用。相同任务、分支、HEAD、命令、相关工具环境、暂存区和 Git 可见输入摘要全部匹配，且成功结果小于 24 小时才可复用。仅补写 `docs/进度/` 下的 Markdown 时，文档检查失效，Go、项目和技能检查仍可复用。基础检查每次执行。输入变动或无法核实的证据不复用。
- 记录不覆盖 Git 忽略的部署设置、外部服务、已删除的构建产物或真实用户页面。更换环境、要求全新回归或需要重新生成产物时去掉 `--reuse`，再按专项技能验收。
