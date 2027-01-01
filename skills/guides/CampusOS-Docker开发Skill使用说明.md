# CampusOS Docker 开发 Skill 使用说明

> 更新时间：2027-01-01

[技能索引](README.md) · [开发站操作手册](../../docs-site/deployment/docker-development.md) · [发布实例](../../docs/help/模块化部署.md)

使用 `$campusos-docker-development` 核对开发站的安装、调试、重建、端口和健康状态。Bash 和 PowerShell 启动器共用 `scripts/docker_dev.py`。模板和开发镜像位于 `deploy/docker/`，依赖图由 `compose.dev.yml` 定义。

| 变更 | 操作 |
| --- | --- |
| 首次创建 | `setup`，按需启动独立项目。不得复用旧站数据库 |
| 修改浏览器源码或文档 | Vite 热更新。外部共用片段须在文档服务中显式只读挂载 |
| 修改 Go 源码 | 开发 API 重新构建，成功后才切换 |
| 开发端口、管理插件公钥、模拟模型 | 私有设置目录中的 `settings.env` 和 `management.env`，执行 `config`、`up` |
| 修改构建输入、依赖或工作区清单 | `rebuild` |
| 保留数据停止开发站 | `down` |

运行 `make docker-dev-test docker-deploy-check` 验证命令和挂载。使用独立命名项目、回环端口、临时凭据做真实演练。确认管理凭据不会进入网页、文档服务或 Compose 输出。不要在排错时打印凭据或重置其他项目的卷。
