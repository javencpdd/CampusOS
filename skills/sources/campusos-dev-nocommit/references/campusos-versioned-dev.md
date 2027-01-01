# 共用开发与验收流程

> 更新时间：2027-01-01（Asia/Shanghai）

供两个开发入口使用。当前仓库 `config/project-status.json` 的 `plan` 指向[架构计划](../../../../docs/plan/README.md)，`development_stage` 选择进度目录。用户指定阶段时跟随其范围。实际运行版本以项目版本配置及正在使用的制品为准。

## 任务与中断恢复

1. 咨询只查相关证据。实现前运行 `git status -sb`、`git branch --show-current`，核对 `git diff`、`git diff --cached` 和未跟踪文件。保留用户修改及其他任务的暂存内容，不根据工作树中所有改动推断用户范围。
2. 继续工作时先读取用户最后目标和[进度索引](../../../../docs/进度/README.md)。检查已有会话、进程、测试退出码和构建产物。用 `--resume` 查看最近五个本地检查点，再用 `--resume --task <id>` 复核所选任务。若状态为 `unfinished`，先确认进程是否仍在执行并收取结果；没有完成证据时补验。不要终止其他任务的进程。
3. 从[实施路线](../../../../docs/plan/04-实施路线与验收.md)核对尚未验收的目标和依赖。对照[源码地图](../../../../docs/architecture/源码物理布局与重构路线.md)与实际实现。按需查看[模块归属](../../../../docs/plan/01-业务与模块边界.md)、[目标目录](../../../../docs/plan/02-源码与部署布局.md)、[数据与接口](../../../../docs/plan/03-数据与交互合同.md)、[管理端扩展](../../../../docs/plan/05-管理端插件与模型.md)或[Windows 客户端](../../../../docs/plan/06-Windows客户端.md)。历史验收仅适用于对应版本。
4. 按需要使用简短、非敏感的本地任务标识，例如 `v1-2-372`。开工可记 `--checkpoint implement`，执行检查时自动记录 `verify` 和 `review`。人工验收及记录完成后再记 `--checkpoint done`。编号、阶段或缓存均不能替代实际证据。记录丢失时可直接从工作树和进度继续。

## 验证矩阵

先按任务影响决定最低等级，运行[检查脚本](../scripts/check_task.py)的 `--plan`。未指定 `--scope` 时汇总全部暂存、未暂存、删除和未跟踪路径。存在其他任务的修改时显式指定本次范围。检查所用的是实际工作树，隔离其他改动的影响应使用独立副本。脚本根据路径给出起点，人工核对语义、受影响测试及用户提出的验收要求。

| 影响 | 先做 | 扩大范围的条件 |
| --- | --- | --- |
| L0 解释、状态、只读排障 | 核对相关文件或运行结果 | 用户要求修改后重新分级 |
| L1 注释、文案、局部 CSS | 文档链接、相关构建或页面检查 | 交互或共享布局变化升级。公开文档运行 `make docs-browser qqbot-check` |
| L2 单一 Go 领域 | 定向包测试及 `make architecture-check`。依赖数据库的测试必须由 `scripts/with-test-postgres.sh` 提供临时 PostgreSQL | 本地模块调整一般不跑全仓 Go。涉及身份、权限、隔离、跨域或关键配置按 L3 |
| L2 Web/Admin | 按受影响端构建、`make ui-test`、定向浏览器验证 | 共享交互、跨端或权限用 `make ui-test browser`。风格包加 `theme-test visual`，复查窄屏、桌面及不同主题 |
| L2 技能、Docker、工作流 | 技能运行 `make skill-check`、同步桥接并核验规范目录和生成目录。开发栈用 `make docker-dev-test`。工作流解析 YAML 并审查触发器、权限和实际命令 | 按 [Docker 专项](../../campusos-docker-development/SKILL.md)复核实际入口和隔离演练。发布与共享部署逻辑加 `make docker-deploy-check` |
| L3 站点核心 | 定向测试后 `make test`、`make architecture-check ui-test browser`，覆盖授权成功与拒绝路径。管理插件和模型使用模拟服务 | 有迁移时加 `database-check lineages`、数据架构核对、隔离升级和所需恢复演练。禁止操作共享库 |
| L3 个人 API 与桌面 | 个人协议和 SDK 执行 `make personal-check`。客户端执行 `make windows-check desktop-integration` | 面向交付时另做开发包、签名、安装、升级、回退及 Windows 标准用户交互验收 |

- 每次修改执行 `git diff --check`、`git diff --cached --check`、`python3 scripts/check-line-endings.py --include-untracked`。纯咨询、预览和恢复查询只读。对未自动覆盖的修改另选专项检查，记录无法执行的原因。
- 合并同轮 Make 目标。`architecture-check` 已依赖 `contracts-check`，`browser` 和 `visual` 共用两端构建。`make browser visual` 仍会分别执行浏览器验收和图册生成。依赖、生成代码、测试环境和构建产物变化后重新评估结果。使用仓库磁盘缓存 `.cache/go-build` 或沿用已指定的 `GOCACHE`。
- 仅在同一任务中显式 `--reuse`。上次通过、24 小时以内、命令和输入指纹相同才复用。只改 `docs/进度/` 下的 Markdown 会使文档结果过期，其他检查仍可复用。执行时源码变化必须重验。实际站点状态、被忽略的本地设置、缓存产物、外部依赖、真实收信和 Windows 交互结果须单独核对。用户要求重新验证、环境变化或输出缺失时直接复跑，不带 `--reuse`。基础检查始终重跑。

## 进度与交付

- L0 不写文件。L1 默认在回复中说明验证。有持续影响的文档变更、用户或专项明确要求的记录依其范围办理。
- L2、L3 每项独立交付保持一份记录。同一功能的连续修复、复验或中断续做，在仍进行中的同一份记录追加日期和结果。已归档或已经独立验收的事实保留原样。不要让每个专项重复新建。
- 新任务在 `docs/进度/<stage>/` 查最大数字后缀加一，空目录从 0 开始。写入前复查并发占号。例如 `v1.2-dev/v1.2.372-dev.md`。正文首行标题、下一段 `> YYYY-MM-DD · 摘要`，依次写本次目标、完成内容、修改文件、验证结果、后续任务。索引只登记一行，日期与正文一致，按上海日期更新。
- 记录可复现命令、环境、实际结果、已复用项、未验收原因及必要回退步骤。避免写入密钥、原始敏感日志和用户内容。提交与推送权限按用户明确请求及当前开发入口执行，检查脚本不执行这类操作。
