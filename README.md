# CampusOS

CampusOS 是一个用 **Go 和 PostgreSQL** 构建的开源校园论坛。成员可以发帖讨论、分享资料、整理个人文档和装扮主页。管理员在独立后台管理版块、处理举报、编辑风格包和配置站点插件与 AI 模型。

> 更新于 2027-01-01 · 项目处于 `v1.2-dev` 开发阶段，服务运行时显示 `v1.1.0-dev`。当前构建尚未正式发布。
>
> [界面预览](#界面预览) · [快速开始](#快速开始) · [项目目录](#项目目录) · [项目文档](docs/README.md) · [开发进度](docs/进度/README.md) · [MIT 许可](LICENSE)

## 界面预览

「春日校园」把版块、最新帖子和常用工具分成三栏。以下截图使用测试站点的示例数据，点击可查看原图。

[![春日校园风格的论坛首页，展示版块、最新帖子和快捷入口](docs/images/readme/forum-home.png)](docs/images/readme/forum-home.png)

| 后台 · 风格编辑器 | 后台 · 管理插件 |
| --- | --- |
| [![风格编辑器中的双栏布局设置与社区首页预览](docs/images/readme/admin-theme-editor.png)](docs/images/readme/admin-theme-editor.png) | [![管理插件列表中的积压复核插件已在校园生活版块启用](docs/images/readme/admin-plugins.png)](docs/images/readme/admin-plugins.png) |

<details>
<summary>查看手机浏览器中的论坛、帖子和个人主页</summary>

| 深夜自习室 | 帖子详情 | 夏日明信片 |
| --- | --- | --- |
| [![深夜自习室风格的论坛首页，使用深色模式](docs/images/readme/mobile-forum.png)](docs/images/readme/mobile-forum.png) | [![周末校园旧书交换会的帖子正文和讨论区](docs/images/readme/mobile-post.png)](docs/images/readme/mobile-post.png) | [![夏日明信片风格的成员主页，展示留言、兴趣和简介](docs/images/readme/mobile-profile.png)](docs/images/readme/mobile-profile.png) |

</details>

## 当前状态

- 默认入口为 `cmd/server`。Go 服务统一提供论坛 `/`、后台 `/admin/` 和 `/api/`，依赖 PostgreSQL 16 与私有原件目录。浏览器两端分别构建。
- 后台可安装[已签名的管理包](contracts/admin-plugins/README.md)，按版块审批、启用举报提示。运维可登记[管理模型](contracts/inference/admin/README.md)，管理员手动确认后试用。两者默认关闭。阅读、发帖和检索无需外部模型。用 `make admin-kit` 导出[管理插件开发包](tools/adminpack/README.md)，可离线编写、试算和签名。
- [个人 API v1](contracts/http/examples/personal-v1/README.md) 提供 27 项操作。成员可按设备授权读取校园内容，管理本人的帖子、文件、文档和资料。`make personal-kit` 导出[独立工具开发包](tools/personalapi/README.md)，含 Python 模拟站点与 .NET SDK。
- [Windows 11 x64 客户端](apps/windows/README.md)独立提供个人插件和模型。交叉构建和实库服务测试已通过，仍待真机验收和签名，暂无正式安装包。开发者可使用 `make windows-kit` 导出[独立验收源码](tools/windowskit/README.md)。
- [编写个人插件](sdk/windows-plugins/README.md)可使用 `make plugin-kit` 导出的[开发包](tools/windowskit/author.md)。打包无需导入设备密钥或编译桌面应用。
- **新建站点请使用空数据库和新的文件目录。** [旧版应用](archive/legacy/v1.2.323/README.md)的数据库与当前版本不兼容，请勿在原库执行初始化。已使用[当前迁移脚本](migrations/modular/README.md)的站点，升级前请暂停写入，按[备份与恢复指南](docs/help/模块化备份与恢复.md)在独立环境验证备份可以还原。

## 快速开始

本机需要 Docker Engine 或 Docker Desktop、Compose v2 和 Python 3.10 及以上版本。Python 用于运行[开发环境脚本](scripts/docker_dev.py)。默认由 [Docker 镜像](deploy/docker/Dockerfile.dev)提供 Go 1.25 和 Node.js 22，本机无需另装这两项。

开发站只绑定本机。在项目根目录按终端类型选择一组命令，逐行执行。

**Linux 或 WSL（Bash）**

```bash
# 初始化并启动本地开发站。
./scripts/docker-dev.sh setup --start

# 创建首个后台账号。operator 是登录名，管理员是显示名。
# 按终端提示输入密码。
./scripts/docker-dev.sh admin-init operator 管理员
```

**Windows（PowerShell）**

```powershell
# 初始化并启动本地开发站。
.\scripts\docker-dev.ps1 setup -Start

# 创建首个后台账号。operator 是登录名，管理员是显示名。
# 按终端提示输入密码。
.\scripts\docker-dev.ps1 admin-init operator 管理员
```

| 入口 | 默认本机地址 |
| --- | --- |
| 论坛 | [127.0.0.1:3000/](http://127.0.0.1:3000/) |
| 后台 | [127.0.0.1:3001/admin/](http://127.0.0.1:3001/admin/) |
| 文档 | [127.0.0.1:3002/](http://127.0.0.1:3002/) |
| 就绪检查 | [127.0.0.1:18100/readyz](http://127.0.0.1:18100/readyz) |

**成员注册默认要求验证邮箱。** 未配置或无法连接[邮件网关](docs-site/deployment/docker-development.md#启用邮箱验证)时，论坛提示暂时无法注册。首个管理员仍可登录[后台注册设置](http://127.0.0.1:3001/admin/registration)查看状态和调整注册方式。

`setup` 创建独立的 `deploy/docker/.site-dev/`，不读取旧 `.env.dev.local`。修改设置后执行 `up`，修改依赖、构建配置或开发镜像后执行 `rebuild`。`down` 保留卷。Go 代理不可达时可使用[本机模块缓存](docs-site/deployment/docker-development.md)。开发设置不可直接用于生产。

## 项目目录

| 目录 | 主要功能与源码入口 |
| --- | --- |
| [`apps/web`](apps/web) | 论坛前端（Vue 3 + TypeScript），含[社区](apps/web/src/features/community)、[文档](apps/web/src/features/documents)和[个人空间](apps/web/src/features/space) |
| [`apps/admin`](apps/admin) | 管理后台（Vue 3 + TypeScript），含[站点外观](apps/admin/src/features/appearance)、[管理插件](apps/admin/src/features/extensions)和[管理模型](apps/admin/src/features/inference) |
| [`apps/windows`](apps/windows) | Windows 客户端（C# + .NET 10），含[桌面界面](apps/windows/src/Desktop)、[个人插件](apps/windows/src/Plugins)和[个人模型](apps/windows/src/Models) |
| [`packages`](packages) | 浏览器两端共享的 UI 组件、请求客户端、[风格引擎](packages/theme-engine)和[布局引擎](packages/layout-engine) |
| [`resources`](resources) | [官方风格包](resources/themes)按[论坛](resources/themes/web)、[管理后台](resources/themes/admin)和[个人空间](resources/themes/personal-space)分别存放 |
| [`cmd`](cmd) | Go 程序入口，含[站点服务](cmd/server)、[运维命令](cmd/campusosctl)和 [MCP 连接器](cmd/campusos-mcp) |
| [`internal`](internal) | Go 服务实现，含 [HTTP 路由](internal/transport/http)、[业务模块](internal/domains)、[跨模块流程](internal/flows)和[管理插件运行环境](internal/extensions) |
| [`migrations`](migrations) | PostgreSQL 表结构与迁移脚本，当前版本使用 [`modular`](migrations/modular) 目录 |
| [`contracts`](contracts)、[`sdk`](sdk) | HTTP、插件、事件和模型协议，以及[个人 API 开发包](sdk/personal-api)等配套工具 |
| [`plugins`](plugins) | 两套独立示例，后台使用[举报提示](plugins/admin/review-hints)，Windows 客户端使用[按标签收集帖子](plugins/windows/tag-digest) |
| [`deploy`](deploy)、[`scripts`](scripts) | Linux、Docker 和 Windows 部署文件，开发环境启动与检查脚本 |
| [`tools`](tools)、[`tests`](tests) | 代码生成与打包工具、[集成测试](tests/integration)、[浏览器测试](tests/browser)和[视觉验收](tests/visual) |
| [`docs`](docs)、[`docs-site`](docs-site)、[`skills`](skills) | 工程文档、公开文档站源码和开发协作指南 |

要修改具体功能，可在[源码布局与测试对照表](docs/architecture/源码物理布局与重构路线.md)查找对应的实现目录和验证命令。

## 文档

[使用指南](docs/help/README.md) · [本机源码开发](docs/help/模块化实例开发.md) · [Linux 与 Docker 部署](docs/help/模块化部署.md) · [数据表与外键](docs/architecture/数据库目录.md) · [HTTP 合同](contracts/http/README.md) · [风格包](docs/help/模块化风格包.md) · [实施路线](docs/plan/04-实施路线与验收.md) · [技能指南](skills/README.md)

## 开发与贡献

使用 Go 1.25、Node.js 22.22.2 和 pnpm 8.15.9。在仓库根运行 `make install build`。`make check` 会使用 Docker 创建独立测试库并启动真实浏览器，需要通过 `CAMPUSOS_BROWSER` 指定 Chrome 可执行文件。`make package` 生成 Linux amd64 制品和可复现源码。机器客户端使用 `make mcp` 单独构建。

`make source-kits` 生成[四份独立源码包](docs/plan/02-源码与部署布局.md)和 `build/source-kits.sha256`。在 `build/` 目录执行 `sha256sum --check source-kits.sha256` 可逐项核对。使用 `make access-visual` 和 `make visual` 生成[操作与风格图册](tests/visual/README.md)，分别打开 `build/access-review.html` 和 `build/theme-review.html` 即可离线查看。
