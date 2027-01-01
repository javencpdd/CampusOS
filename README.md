# CampusOS

CampusOS 是一个开源校园论坛。成员可以发帖讨论、分享资料、维护个人文档和主页。站点所有者在独立后台管理版块、处理举报、配置主题、管理插件和模型。

> 更新于 2027-01-01 · 运行标识 `v1.1.0-dev`，开发阶段 `v1.2-dev`。开发构建尚未正式发布。
>
> [项目文档](docs/README.md) · [使用指南](docs/help/README.md) · [架构与目录](docs/architecture/源码物理布局与重构路线.md) · [实施路线](docs/plan/04-实施路线与验收.md) · [开发进度](docs/进度/README.md)

## 当前状态

- 默认入口为 `cmd/server`。Go 服务统一提供论坛 `/`、后台 `/admin/` 和 `/api/`，依赖 PostgreSQL 16 与私有原件目录。浏览器两端分别构建。
- 后台可安装[已签名的管理包](contracts/admin-plugins/README.md)，按版块审批、启用举报提示。运维可登记[管理模型](contracts/inference/admin/README.md)，管理员手动确认后试用。两者默认关闭。阅读、发帖和检索无需外部模型。用 `make admin-kit` 导出[管理插件开发包](tools/adminpack/README.md)，可离线编写、试算和签名。
- [个人 API v1](contracts/http/examples/personal-v1/README.md) 提供 27 项操作。成员可按设备授权读取校园内容，管理本人的帖子、文件、文档和资料。`make personal-kit` 导出[独立工具开发包](tools/personalapi/README.md)，含 Python 模拟站点与 .NET SDK。
- [Windows 11 x64 客户端](apps/windows/README.md)独立提供个人插件和模型。交叉构建和实库服务测试已通过，仍待真机验收和签名，暂无正式安装包。开发者可使用 `make windows-kit` 导出[独立验收源码](tools/windowskit/README.md)。
- [编写个人插件](sdk/windows-plugins/README.md)可使用 `make plugin-kit` 导出的[开发包](tools/windowskit/author.md)。打包无需导入设备密钥或编译桌面应用。
- **旧安装库不得原地初始化。** 新装使用独立库和新目录。已有同链站点先按[备份恢复](docs/help/模块化备份与恢复.md)核对可恢复副本，再安排停写升级。旧应用参考见[封存索引](archive/legacy/v1.2.323/README.md)。

## 快速开始

准备 Docker Engine 或 Docker Desktop、Compose v2 和 Python 3.10 以上版本。首次构建会安装依赖。开发站只绑定本机，默认允许注册。以下两组命令任选一组，创建新站并建立第一个后台账号。密码在终端输入。

```bash
./scripts/docker-dev.sh setup --start
./scripts/docker-dev.sh admin-init operator 管理员
```

```powershell
.\scripts\docker-dev.ps1 setup -Start
.\scripts\docker-dev.ps1 admin-init operator 管理员
```

| 入口 | 默认本机地址 |
| --- | --- |
| 论坛 | http://127.0.0.1:3000/ |
| 后台 | http://127.0.0.1:3001/admin/ |
| 文档 | http://127.0.0.1:3002/ |
| 就绪检查 | http://127.0.0.1:18100/readyz |

`setup` 创建独立的 `deploy/docker/.site-dev/`，不读取旧 `.env.dev.local`。修改设置后执行 `up`，修改依赖、构建配置或开发镜像后执行 `rebuild`。`down` 保留卷。Go 代理不可达时可使用[本机模块缓存](docs-site/deployment/docker-development.md)。开发设置不可直接用于生产。

## 仓库结构

| 目录 | 内容 |
| --- | --- |
| `apps/web`、`apps/admin`、`packages` | 浏览器界面、分端请求客户端、风格与共享 UI |
| `apps/windows`、`deploy/windows` | Windows 客户端、插件执行器、模型连接与安装工具 |
| `cmd`、`internal`、`migrations/modular` | 进程入口、业务域、流程、运行平台、唯一迁移链 |
| `contracts`、`sdk`、`plugins`、`resources/themes` | 接口协议、开发工具、两类插件示例和风格包 |
| `tools`、`tests`、`deploy` | 生成与打包、集成及浏览器验证、部署模板 |
| `docs`、`docs-site`、`skills` | 工程资料、站点说明与协作流程 |

## 文档

[本机源码开发](docs/help/模块化实例开发.md) · [Linux 与 Docker 部署](docs/help/模块化部署.md) · [数据表与外键](docs/architecture/数据库目录.md) · [HTTP 合同](contracts/http/README.md) · [风格包](docs/help/模块化风格包.md) · [技能指南](skills/README.md)

## 开发与贡献

使用 Go 1.25、Node.js 22.22.2 和 pnpm 8.15.9。在仓库根运行 `make install build`。`make check` 会使用 Docker 创建独立测试库并启动真实浏览器，需要通过 `CAMPUSOS_BROWSER` 指定 Chrome 可执行文件。`make package` 生成 Linux amd64 制品和可复现源码。机器客户端使用 `make mcp` 单独构建。

`make source-kits` 生成[四份独立源码包](docs/plan/02-源码与部署布局.md)和 `build/source-kits.sha256`。在 `build/` 目录执行 `sha256sum --check source-kits.sha256` 可逐项核对。使用 `make access-visual` 和 `make visual` 生成[操作与风格图册](tests/visual/README.md)，分别打开 `build/access-review.html` 和 `build/theme-review.html` 即可离线查看。
