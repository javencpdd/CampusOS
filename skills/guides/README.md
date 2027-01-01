# CampusOS Skills 文档索引

> 2027-01-01

本目录集中保存项目 Skills 的调用、维护、验证和同步说明。Skill 规范源文件位于 `skills/sources/<skill-name>/`，
仓库级自动发现入口位于 `.agents/skills/`。从 GitHub clone 后不需要再复制到用户系统目录。

[现行计划](../../docs/plan/README.md)按管理端、个人 API、Windows 客户端分期。已实现的双端界面与空间外观位于模块化工作区。定位文件请先看[源码地图](../../docs/architecture/源码物理布局与重构路线.md)和[风格包说明](../../docs/help/模块化风格包.md)。

| Skill | 使用说明 | 作用 |
| --- | --- | --- |
| `campusos-readme-update` | [README 更新 Skill 使用说明](CampusOS-README更新Skill使用说明.md) | 保持根 README 精简，将详细内容路由到正确的 docs 分类并检查入口可达性。 |
| `campusos-project-onboarding` | [项目上手 Skill 使用说明](CampusOS-项目上手Skill使用说明.md) | 快速核对当前版本、模块、migration、文档和验证命令。 |
| `campusos-dev-nocommit` / `campusos-dev-workflow` | [开发流程 Skill 使用说明](CampusOS-dev流程Skill使用说明.md) | 分级验证，恢复中断任务并复用有效结果。两个入口共用检查，仅获授权时本地提交。 |
| `campusos-data-architecture-sync` | [数据架构同步 Skill 使用说明](CampusOS-数据架构同步Skill使用说明.md) | 检查 migration、系统表和管理端数据架构视图是否漂移。 |
| `campusos-docker-development` | [Docker 开发 Skill 使用说明](CampusOS-Docker开发Skill使用说明.md) | 只读检查服务和注册状态，选择热更新、应用设置或重建，处理构建停滞与缓存。 |
| `campusos-webui-regression` | [WebUI 回归 Skill 使用说明](CampusOS-WebUI回归Skill使用说明.md) | 从 Vue、HTTP、Go、PostgreSQL 和运行栈跨层定位 UI 问题。 |
| `campusos-skill-repository-sync` | [仓库 Skill 映射与直用说明](CampusOS-仓库Skill映射与直用说明.md) | 同步规范源文件、使用说明和 `.agents/skills` 可移植发现桥接。 |
| `senior-developer` | [高级开发工程师 Skill 使用说明](高级开发工程师专家包使用与接入说明.md) | 将“小步实现与验证”落实为 CampusOS 工作流，并提供与 `campusos-dev-nocommit` 按里程碑开展工作的可复制示例。 |
| `software-company` | [软件团队协作 Skill 使用说明](软件团队协作Skill使用说明.md) | 把产品、架构、工程、测试和交付视角按需组合，用于跨模块需求与重构的交接和验收。 |

## 维护时间

更新 `skills/sources/<名称>/SKILL.md` 时，按实际改动日期修改正文中的更新时间。用[仓库同步工具](CampusOS-仓库Skill映射与直用说明.md)重新生成发现入口。面向开发者的指南按各自内容单独更新。旧审计和临时笔记见[封存说明](../../archive/legacy/v1.2.367/README.md)。
