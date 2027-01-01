# Docker 开发站约定

> 更新于 2027-01-01

## 日常操作

在仓库根按系统选用 `./scripts/docker-dev.sh` 或 `.\scripts\docker-dev.ps1`，两者调用 [docker_dev.py](../../../../scripts/docker_dev.py)。无参数会执行 `up`。排障应明确指定命令。依赖和配置字段见[开发指南](../../../../docs-site/deployment/docker-development.md)。

| 情况 | 操作与边界 |
| --- | --- |
| 首次准备 | `setup` 在新目录创建设置和独立凭据。Bash 的 `setup --start` 与 PowerShell 的 `setup -Start` 都会进入重建流程，已有站点也一样 |
| 站点首次管理 | `admin-init operator 管理员`，仅在目标站点终端交互输入初始密码 |
| 日常排查 | `config` 校验设置，`ps` 查看容器，`logs api` 等只看相关日志。`status` 在运行中的 API 容器内编译管理工具并核对实例结构 |
| 已挂载的浏览器源码、样式或文档 | Vite 自动更新。共用帮助片段、示例清单、新目录先核对 [Compose 只读挂载](../../../../compose.dev.yml) |
| 已挂载的 Go 源码、模块清单或迁移 | [API 监听器](../../../../deploy/docker/dev-api.sh)在编译成功后停旧进程，执行 `instance init` 再启动服务。编译失败时旧版本可能仍健康。检查新行为和迁移状态 |
| 开发端口、服务环境变量、管理配置或挂载 | 先 `config` 再 `up`。后者使用已有镜像，应用设置后复核实际服务和页面 |
| Go 模块依赖、锁文件、工作区、Vite 配置、基础镜像或镜像内的启动脚本 | 按 [Dockerfile.dev](../../../../deploy/docker/Dockerfile.dev) 核对构建输入。`build` 只构建，`rebuild` 构建并启动 |
| 暂停本项目 | `down` 移除本项目容器和网络，保留数据卷。仅在任务授权范围内执行 |

临时演练先选用全新的 `CAMPUSOS_DEV_HOME`，运行 `setup` 后在启动前设置唯一的 `campusos-site-<name>` 项目名和四个未被占用的端口。仅换目录仍会复用默认项目名。确认网络、卷和镜像标签与已有项目互不重叠。数据库不发布宿主端口。试验携带源码或迁移变更时也要隔离挂载的源码目录。

## 注册与邮件

[只读诊断脚本](../scripts/check_dev.py)只支持本机 Unix 套接字或 Windows 本机命名管道。用 `127.0.0.1` 访问已核对的发布端口。不读取容器日志或输出原始响应。若 Docker 上下文、端口归属或服务状态异常，按失败步骤单独核查。

| 脚本结果 | 论坛代理返回的 `open / emailRequired` | 登录页应显示 |
| --- | --- | --- |
| `email` | true / true | 打开注册后有邮箱、发送验证码和验证码输入框 |
| `unavailable` | false / true | 暂时无法注册、邮件服务提示和重新检查。已有用户仍可登录 |
| `open` | true / false | 允许免邮箱注册 |
| `closed` | false / false | 本站已暂停注册 |

公开接口只能判断是否要求邮箱和邮件服务是否就绪。所有者在 `/admin/registration` 核对未配置、投递任务停用、网关不可达等原因。检查网关后等待短时缓存刷新，再点「刷新状态」和「重新检查」。邮件服务就绪仅说明网关可连接。真实收信需获授权后用测试邮箱另行验证。

- 开发站默认为 `CAMPUSOS_REGISTRATION=managed`，跟随后台策略。新站默认验证邮箱。部署显式指定 `open`、`email` 或 `closed` 会锁定后台选项。请勿为消除诊断提示擅自改成免邮箱注册。
- `management.env` 只由 API 加载。使用一行一个原始值的格式。禁止执行该文件、展示原文、读取无关环境文件或在命令行传密钥。网关、令牌、队列密钥以及后台投递要求见[邮件设置](../../../../docs-site/deployment/docker-development.md)。
- 测试管理包只登记测试公钥，私钥单独保管。管理模型使用[本机模拟服务](../../../../docs-site/deployment/docker-development.md#使用本机示例)。`up` 后另开终端执行 `model-mock`，重建 API 容器后需重新启动模拟服务。核对授权、预览和撤销。
- 仅在明确需要的可信测试网络按[连接与排错](../../../../docs-site/deployment/docker-development.md#连接与排错)临时开放指定界面。先检查 `lan-check` 列出的绑定，再 `up` 并核对实际可达性。明文调试仅用测试数据，完成后还原设置。API 维持回环绑定。

## 长时间构建与缓存

1. 先看正在运行的命令、最后有进展的构建层和错误。区分基础镜像拉取、Go 模块下载或校验、Node 依赖安装、Go 编译和容器健康等待。切勿同时再开一次重建。
2. `go mod download && go mod verify` 长时间无进展时，先核对构建环境的模块代理和网络。对照 `go.mod` 和开发镜像确认本机 Go 工具链。可在临时目录用仅对该进程生效的 `GOWORK=off`、`GOPROXY=off`、`GOTOOLCHAIN=local` 执行 `go mod vendor -o <临时目录>/vendor` 核对本机依赖完整性。检查后清理本次临时目录。
3. 本机依赖可用且允许更改当前开发站构建方式时，在该项目的 `settings.env` 选择 `CAMPUSOS_DEV_GO_STAGE=api-local` 再 `rebuild`。启动器临时生成 vendor。基础镜像和 Node 依赖仍可能需要联网。勿删除正在使用的 `build/dev-cache/vendor`，勿更改系统代理或 Docker 守护进程配置。
4. 清理前按目录和所属项目统计大小、占用者及可释放空间。区分宿主机 Go 编译缓存、Docker 的 `gocache` 卷、Go 模块下载缓存、前端产物与共享构建层。按用户授权优先处理可再生成且闲置的产物，尽量保留依赖缓存。不要执行全局清理或整目录删除 `.cache`、`.campusos`。
5. 保护站点的 PostgreSQL 卷、原件、备份、配置和密钥。临时项目结束后按创建清单逐项核对并清理本次资源，保留既有项目。报告实际释放空间及保留原因。
