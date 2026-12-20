# Docker 跨平台开发环境

> 最新更新时间：2026-12-20（Asia/Shanghai）

这套开发环境让 Windows 和 Linux 开发者只安装 Git、Docker 与 Compose v2，就能修改并运行 CampusOS。
Go、Node.js、pnpm、PostgreSQL、Redis 和 NATS 都在 Linux 容器中，不依赖 Ubuntu 22.04 宿主。

Docker 开发 API 固定使用 PostgreSQL；数据库连接失败会停止启动，保留数据卷后修复连接再启动。原生开发/测试的 `CAMPUSOS_DATABASE_PROFILE=memory` 不适用于这套 Docker 编排。

开发 API 和维护入口使用 Compose 注入的部署环境，显式设置 `CAMPUSOS_SKIP_DOTENV=true`。Docker API 从该环境解析数据库，仓库中的根 `.env` 用于原生模式。已有容器运行 `docker-dev.* up` 重新应用配置。

## 与部署栈的区别

独立管理端 MFA 默认开启。部署者可在 `.env.dev.local` 设置 `AUTH_ADMIN_MFA_REQUIRED=false` 关闭二次验证要求，改值后执行 `up`，不需要重新构建。关闭不跳过密码、会话、角色/资源权限、CSRF 和审计；生产或局域网建议保留 `true`。后台 MFA 页面展示实际生效状态，开启时提供 TOTP 认证器绑定与 6 位验证码引导，详见[管理员初始化与安全配置](./bootstrap-security.md)。

## 开发与部署栈对照

| 项目 | `compose.dev.yml` | `compose.deploy.yml` |
| --- | --- | --- |
| 用途 | 修改源码、热更新、测试 | 单主机运行和迁移 |
| 源码 | 绑定挂载 | 构建进不可变镜像 |
| Web/Admin/Docs | Vite/VitePress 开发服务器 | Nginx 静态产物 |
| API | 源码变化后轮询重编译 | 已编译二进制 |
| 数据 | 开发数据库命名卷，`data/` 来自工作区 | 全部运行数据使用命名卷 |
| 密钥 | 固定的 loopback 开发值 | `.env.docker` 随机生成 |

不要把开发 Compose 用于公网或共享生产环境。

## 准备宿主机

两种 Docker 方式都不会替你获取或长期保存源码。先在宿主机执行 `git clone`，再用 VS Code、JetBrains
IDE 或其他编辑器修改这份工作区。开发 Compose 的挂载关系是：

| 宿主目录 | 容器目录 | 用途 |
| --- | --- | --- |
| 仓库根目录 | `/workspace` | API、migration、module、插件、资源和 `data/` |
| `web/` | `/workspace/web` | 用户前台 HMR |
| `admin/` | `/workspace/admin` | 管理端 HMR |
| `docs-site/` | `/workspace/docs-site` | 官方文档 HMR |

容器不会把改动同步回 GitHub；Git 分支、提交和推送仍在宿主工作区完成。`docker-dev.* shell` 主要用于诊断，
不要只在容器可写层保存源码，因为重建容器后该层会消失。

### Windows

1. 安装 Git；管理员 PowerShell 可用 `wsl --install --no-distribution` 启用 WSL 2，按提示重启。
2. 安装并启动 Docker Desktop，在设置中启用 WSL2 backend 和 Linux Containers。
3. 给仓库所在磁盘开启文件共享。
4. 用 `docker context show` 确认当前为 `desktop-linux`，再运行 `docker info`。
5. 推荐把仓库克隆到 WSL2 文件系统以获得更快的绑定挂载。

### Linux

安装 Docker Engine 和 Compose v2，并让当前用户有权访问 Docker daemon。发行版可以是 Ubuntu、Debian、
Fedora、RHEL、Arch 等；项目不依赖 Ubuntu 22.04 的宿主库。

检查：

```bash
docker version
docker compose version
git version
```

## 首次配置和启动

Linux：

```bash
./scripts/docker-dev.sh setup
# 编辑 deploy/docker/.env.dev.local
./scripts/docker-dev.sh setup --start
```

Windows PowerShell：

```powershell
Set-ExecutionPolicy -Scope Process Bypass
.\scripts\docker-dev.ps1 setup
# 编辑 deploy/docker/.env.dev.local
.\scripts\docker-dev.ps1 setup -Start
```

第一次 `setup` 生成受 Git 忽略的 `deploy/docker/.env.dev.local`，不会启动容器。填写后再次执行：

- 如果根 `.env` 已存在，只按白名单导入数据库账号、JWT/认证和 `EMAIL_*`，不导入旧 DSN/端口且不打印值；
- 检查所有宿主端口合法且不冲突；
- 强制开发栈使用 `127.0.0.1`，避免固定开发凭据暴露到网络；
- 校验 `fake`/`smtp` Provider 和 SMTP 必填字段；
- 执行 Compose 静态配置检查；
- 不显示 SMTP 密码。

默认 `EMAIL_PROVIDER=fake` 可以运行系统，但不会发送或打印验证码。需要从页面完成注册、密码找回或邮箱
绑定时，应配置 SMTP；只开发 API 或使用预置开发管理员时可以保留 `fake`。
自动导入只是一次兼容迁移；创建后以 `.env.dev.local` 为两种共享开发模式的配置事实源。

已有 `.env.dev.local` 会被完整保留，后续 `setup` 不会用新版 `.env.dev.example` 覆盖它，包括模板新增的注释。因此旧配置文件的说明可能少于模板；配置值仍只修改 `.env.dev.local`，需要时将模板中的字段说明同步到对应项。仅补注释无需重启或执行 `up`。

插件 Secret 换加密密钥时，在本地配置中同时设置 `CAMPUSOS_SECRET_ACTIVE_KEY_ID` 和 `CAMPUSOS_SECRET_ENCRYPTION_KEYS`；后者用 `key-id:32字节hex或Base64`、逗号分隔列出当前及仍被旧密文引用的密钥。新写入只用 active ID，后台默认关闭，旧行需运维命令或显式开启 Worker 才会重加密；缺少旧 ID 时读取拒绝。改动配置后运行 `docker-dev.* up` 使 API 容器重新读取环境，勿把密钥写入插件包或前端。未设置这两个变量时仍使用旧的单密钥配置。

显式设置 `CAMPUSOS_SECRET_ROTATION_ENABLED=true` 可启用后台活跃行重封装，默认关闭；`CAMPUSOS_SECRET_ROTATION_INTERVAL` 默认 `5m`（1s–24h）。它需要 PostgreSQL 和完整旧读 Keyring，首次处理等待一个周期，每轮最多 25 插件、每插件 100 行；坏密文插件记录失败并继续其他插件，租约/审计基础设施故障停止 Worker，修复后重启。历史/撤销行及旧备份仍需旧 key，退钥前使用宿主 `campusosctl secret inspect-key --key-id ID` 核对全表引用与恢复需求；零快照不证明备份无引用。修改配置后运行 `docker-dev.* up` 应用到 API 进程。

后续启动直接使用：

```bash
./scripts/docker-dev.sh up
```

PowerShell：

```powershell
.\scripts\docker-dev.ps1 up
```

修改 `.env.dev.local` 后必须重新执行上述 `up`。日常 `up` 使用 `docker compose up -d --no-build`，只按新配置
创建或更新容器，不触发 Docker Hub 镜像构建；仅执行 `docker restart` 不会重新读取环境文件。普通端口、SMTP、JWT 等项目配置不需要
重启 Docker Desktop，只有修改 Docker Desktop 自身代理、DNS 或引擎设置时才需要重启 Desktop。

### `/api/v1/health` 与健康检查间隔

开发日志中每 5 秒出现一次 `GET /api/v1/health`，通常来自 API 容器内部的 Docker healthcheck，而不是 3001
管理端页面轮询。这个接口只表示 API 进程可响应；它不会替代数据库、Redis 或 NATS 的独立健康状态。

如需降低或提高开发栈 API 健康探针频率，在 `deploy/docker/.env.dev.local` 设置 Compose 时长值：

```dotenv
# 例如 5s、30s 或 1m；默认 5s
CAMPUSOS_DEV_API_HEALTHCHECK_INTERVAL=30s
```

随后运行 `./scripts/docker-dev.sh up` 或 `.\scripts\docker-dev.ps1 up` 应用运行时配置；无需 `rebuild` 或重启
Docker Desktop。不要用 `CAMPUSOS_DEV_POLL_INTERVAL` 调整它：后者只控制 API 源码热重载扫描频率。

`POSTGRES_DB`、`POSTGRES_USER`、`POSTGRES_PASSWORD` 是 PostgreSQL 首次初始化变量；已有数据卷不会因为
重建容器自动修改数据库内部账号。不要为了让配置“生效”直接删除数据卷，应先备份并按数据库迁移流程处理。

也可以在任意平台使用已经生成的配置直接调用标准 Compose：

```bash
docker compose \
  --env-file deploy/docker/.env.dev.local \
  -f compose.dev.yml \
  up -d --no-build --wait --wait-timeout 600
```

首次 `setup --start` 或显式 `rebuild` 会下载 Go module 与三个前端的锁定依赖，后续使用 Docker 构建缓存和命名卷。
Linux/POSIX 启动脚本会把当前宿主 UID/GID 传入 API、Web、Admin 和 Docs；Windows 脚本使用
Docker Desktop/WSL2 常见的 `1000:1000`。应用进程因此不会用 root 所有权写入绑定源码。
Corepack 缓存固定在镜像内并锁定 pnpm `8.15.9`，运行期不会因切换用户而下载“最新 pnpm”。

### 可信局域网访问

默认所有端口只监听 `127.0.0.1`。需要让同一可信局域网内的设备访问 Web、Admin 和 Docs 时，在
`deploy/docker/.env.dev.local` 设置：

```dotenv
CAMPUSOS_DEV_BIND=127.0.0.1
CAMPUSOS_DEV_ALLOW_LAN=true
CAMPUSOS_DEV_WEB_BIND=0.0.0.0
CAMPUSOS_DEV_ADMIN_BIND=0.0.0.0
CAMPUSOS_DEV_DOCS_BIND=0.0.0.0
# Web/Admin 在局域网中使用隔离插件预览时必须同时公开此网关。
CAMPUSOS_DEV_PLUGIN_UI_BIND=0.0.0.0
```

启动后自动诊断 Compose 发布、容器健康、LAN IPv4、HTTP/API Proxy 和宿主网络/防火墙提示：

```powershell
.\scripts\docker-dev.ps1 lan-check
```

Linux、WSL2 或 Git Bash 使用 `./scripts/docker-dev.sh lan-check`。Windows 会读取活动网卡、网络类别和项目
防火墙规则；Linux 会优先读取默认路由网卡的 IPv4/子网，并根据 UFW、firewalld 或 nftables/iptables 给出
防火墙提示。两端都会列出 Web/Admin/Docs URL 和插件 UI 网关健康检查，并检查API实际配置中的隔离域名、DNS/HTTP与精确父Origin；3003的IP健康检查通过不代表`*.localhost`适合远程浏览器。同时生成供另一台局域网主机执行的 Windows
`Test-NetConnection` 与 Linux/macOS `curl`、`nc` 命令。`LOCAL READY` 只证明开发机自身通过 LAN 地址访问
正常；只有另一台主机实测才能发现宿主入站策略或路由器 AP/客户端隔离。

不要把 `CAMPUSOS_DEV_BIND` 改为 `0.0.0.0`。它继续控制 API、PostgreSQL、Redis、NATS 和 pgAdmin，
启动器也会拒绝非 loopback 值。浏览器通过 Web/Admin 的同源 Vite 代理访问 API，因此无需暴露 8080。
Admin 中指向 Web/Docs 的本地 companion URL 会自动换成浏览器正在访问的局域网主机名。

修改后运行 `docker-dev.* up` 即可无构建地应用端口、绑定和 API 的插件 Origin/Parents 配置，不需要先 `down`；只有依赖、Dockerfile 或容器入口变化才需要 `rebuild`。

Windows 如需添加规则，应在管理员 PowerShell 中先确认网络可信，再将接口、本地地址、远端子网与端口全部限定。下面地址仅为示例，必须替换为实际值；不要为了开发自动把 Public 网络改成 Private，也不要开放 API/数据库端口：

```powershell
$lanInterface = 'WLAN'
$lanAddress = '192.168.1.20'
$lanSubnet = '192.168.1.0/24'
$ruleName = "CampusOS-Dev-UI-LAN-$lanAddress"
New-NetFirewallRule `
  -Name $ruleName `
  -DisplayName 'CampusOS Dev UI (WLAN subnet only)' `
  -Direction Inbound `
  -Action Allow `
  -Enabled True `
  -Protocol TCP `
  -LocalPort 3000,3001,3002,3003 `
  -Profile Public,Private `
  -InterfaceAlias $lanInterface `
  -LocalAddress $lanAddress `
  -RemoteAddress $lanSubnet `
  -EdgeTraversalPolicy Block
```

`lan-check` 会读取自有 `CampusOS-Dev-UI-LAN-*` 或历史命名规则的实际过滤器，不能仅以“存在同名规则”当作安全证据。DHCP 地址、接口或子网改变后需要重新核对配置与规则。

Linux 同样可能被宿主防火墙拦截。Ubuntu/Debian 用 `sudo ufw status`，Fedora/RHEL 用
`sudo firewall-cmd --get-active-zones` 和 `sudo firewall-cmd --list-ports` 检查；其他发行版检查
nftables/iptables。若需放行，只允许可信 LAN 子网访问 TCP 3000–3003，不要直接创建面向任意来源的规则。

脚本会自动输出应使用的开发机 IPv4；局域网设备分别访问
`http://<开发机IPv4>:3000`、`:3001`、`:3002`。其中 `:3003` 是只服务已校验不可变插件产物的跨 Origin 网关；普通用户不需要直接打开它，但远程浏览器加载 PDF 等隔离插件时必须能连接该端口。v5 UI Origin 由显式配置生成，不能使用 Docker 内部 `api` 名称。远程设备须使用指向开发机的专用通配 DNS 域，设置 `CAMPUSOS_PLUGIN_UI_DOMAIN`、`CAMPUSOS_PLUGIN_UI_SCHEME` 和精确的 `CAMPUSOS_PLUGIN_UI_PARENTS` 后运行 `up`；默认 `*.localhost` 仅适用于开发机浏览器。若仍无法连接，检查 Windows 当前网络类别或 Linux
防火墙、路由器/AP 客户端隔离，以及两台设备是否处于可互访网段。不要配置公网端口转发；Admin 3001
只应在可信测试网络短期开放。没有自有通配 DNS 时，经部署者同意可临时使用 [sslip.io 的嵌入 IP 子域解析](https://sslip.io/)，例如开发机 `192.168.1.20` 使用 `CAMPUSOS_PLUGIN_UI_DOMAIN=192.168.1.20.sslip.io`，Parents 明确包含 `http://192.168.1.20:3000`、`:3001` 及仍需使用的 localhost Origin。这只用于开发，依赖设备 DNS/网络策略，不是生产 TLS 或公共服务方案。

本机 `lan-check` 通过不等于远端已经通过。最后须从第二台设备验证三端页面、通配子域的 `:3003/health`、个人文档与文章附件的 PDF 预览，并确认直接访问开发机 `:8080` 失败；同时记录设备/浏览器和结果，不提交密码、Token 或租约凭据。

关闭局域网访问时把四个 UI bind 和 opt-in 恢复为模板默认值。Windows 如创建过规则，只删除刚创建并核对的精确 Name，不使用通配删除：

```powershell
Get-NetFirewallRule -Name $ruleName -ErrorAction Stop
Remove-NetFirewallRule -Name $ruleName
```

| 服务 | 地址 |
| --- | --- |
| 用户前台 | `http://localhost:3000` |
| 管理后台 | `http://localhost:3001` |
| 官方文档 | `http://localhost:3002` |
| API | `http://localhost:8080/api/v1` |
| PostgreSQL | `127.0.0.1:55432` |
| Redis | `127.0.0.1:56379` |
| NATS | `127.0.0.1:54222` |

历史用户域开发兼容账号（不是当前管理端账号）：

```text
邮箱：admin@campusos.local
密码：Admin@123456
```

上面的历史兼容账号属于用户域。当前管理端使用独立 `admin_accounts`，空管理域首次启动默认创建 `admin / admin`；在3001登录后可点击“修改密码”，后续重启不覆盖已有密码。额外管理员通过 `python3 scripts/bootstrap-admin.py` 新增，不改已有账号和系统配置，详见[初始管理员安全](bootstrap-security.md)。

### 基础镜像清单返回401

若 `setup --start` / `setup -Start` 在 `load metadata for docker.io/library/node` 阶段失败，并显示对 `registry-1.docker.io` 的清单 `HEAD` 请求返回 `401 Unauthorized`，先单独验证当前基础镜像：

```bash
docker pull node:22-bookworm-slim
docker pull golang:1.25-bookworm
```

这一步使用Docker镜像仓库链路，与项目SMTP、JWT及管理员初始化凭证无关。未认证请求的401可能只是正常的令牌挑战；需获取对应仓库的令牌后重发请求，见[Docker Registry认证说明](https://docs.docker.com/reference/api/registry/auth/)。不能仅凭401就判定Docker账号密码错误；若拉取明确报告登录凭据无效，再核对自己的Docker Hub登录。

若单独拉取成功，重新运行 `docker-dev.* build` 完成镜像构建，再执行 `docker-dev.* up`。若仍失败，先检查代理程序、认证端点与镜像仓库是否都可达。Linux Docker Engine使用daemon自己的代理；仅在当前Shell执行 `source sh/proxy.sh on` 不会改写已启动daemon的环境，配置方法见[Docker daemon代理文档](https://docs.docker.com/engine/daemon/proxy/)。Windows Docker Desktop按下节检查其代理设置。保留现有卷和构建缓存，无须为此删除数据或禁用BuildKit。

### Windows Docker Hub 代理

如果构建出现：

```text
failed to fetch oauth token
Post "https://auth.docker.io/token"
```

这是 Docker Hub 网络、DNS 或代理故障，不是 CampusOS Dockerfile 错误。先确认 Windows 系统代理或
Docker Desktop “Settings → Resources → Proxies”中的代理可用。例如代理监听
`127.0.0.1:7897` 时，保持代理程序运行，并让 Docker Desktop/Containers proxy 使用 System proxy
或对应的手工 HTTP/HTTPS proxy。

仓库提供两个平台入口。Bash 脚本适用于 Linux、WSL2 和 Git Bash，必须使用 `source` 才能让环境变量留在
当前 Shell；它还会修改 Git 全局代理和带标记的 SSH 配置：

```bash
source sh/proxy.sh on
source sh/proxy.sh status
source sh/proxy.sh off
```

Windows 原生 PowerShell 使用专用脚本。命令开头的 `. ` 是 dot-source 语法，不能省略；`-SystemProxy`
会在被 Git 忽略的 `.campusos/run/proxy-windows-state.json` 中保存旧值，再修改 Windows 当前用户 WinINET
代理，`off` 会恢复原来的 Git/系统配置。脚本不会改 Windows OpenSSH 配置：

```powershell
. .\sh\proxy.ps1 on
. .\sh\proxy.ps1 on -SystemProxy
.\sh\proxy.ps1 status
.\sh\proxy.ps1 test
. .\sh\proxy.ps1 off
```

默认地址是 HTTP/mixed 代理 `127.0.0.1:7897`，可用 `-ProxyHost` 和 `-Port` 覆盖。只需要当前 Shell 和
Git 时不要传 `-SystemProxy`；Docker Desktop 使用 System proxy 时才需要它。

修改代理后重启 Docker Desktop，并用小镜像验证：

```powershell
docker desktop restart
docker pull hello-world:latest
```

只有小镜像成功拉取后才重新执行首次 `setup -Start` 或 `docker-dev.ps1 rebuild`。日常 `up` 不再强制构建，
不应仅因普通源码变化进入 Docker Hub 代理链路。`docker info` 显示
`http.docker.internal:3128` 属于 Docker Desktop 内部转发地址，不代表宿主代理端口丢失。不要把临时
Docker Hub CDN IP 固定到 Windows hosts。

## 与原生 `make dev-all` 无缝切换

完成 `docker-dev.* setup` 后，`deploy/docker/.env.dev.local` 同时成为完整 Docker 模式和共享基础设施模式的
开发配置。宿主机已经安装 Go、Node.js 与 pnpm 时，可切到原生应用进程：

```bash
STOP_EXISTING=true make dev-all
```

脚本会按以下顺序交接：

1. 停止 `campusos-dev` 项目中的 API、Web、Admin、Docs 和 Plugin UI 容器，但保留 PostgreSQL、Redis、NATS。
2. 从同一份 Docker 开发配置读取数据库映射端口、SMTP、JWT、Challenge、Session 和 MFA 设置。
3. 在同一个 PostgreSQL 容器中执行 migration。
4. 从宿主工作区启动 API 和三个前端，并记录 `.campusos/run/native-dev.pid`。

切回完整 Docker 模式时，在另一个终端执行：

```bash
./scripts/docker-dev.sh up
```

PowerShell 使用 `.\scripts\docker-dev.ps1 up`。启动器只会停止 PID 文件中已核验为
`scripts/start-dev.sh` 的 CampusOS 进程，不会按端口盲目终止任意程序。Windows 上从 WSL2 启动原生模式时，
建议也从同一个 WSL2 终端运行 Bash 版 Docker 启动器。

| 数据 | 两种模式是否共享 | 实现 |
| --- | --- | --- |
| PostgreSQL 业务事实 | 是 | 同一 `campusos-dev` PostgreSQL 容器和命名卷 |
| Redis/NATS 状态 | 是 | 同一基础设施容器和命名卷 |
| 用户文件、插件数据、模块数据和资源 | 是 | 两种 API 都读取宿主仓库的 `data/` |
| 源码 | 是 | 宿主工作区；Docker 模式使用 bind mount |
| Go/pnpm 构建缓存和 `node_modules` | 否，也不需要共享 | Docker 使用专用卷，原生模式使用宿主工具链 |

默认应用端口相同，因此这是单写入者的安全交接，不支持同时运行两套 API。直接调用标准
`docker compose up` 会绕过 PID 交接，应优先使用 `docker-dev.* up`。只有需要旧的独立
`docker-compose.yml` 基础设施时才运行：

```bash
CAMPUSOS_DEV_INFRA_MODE=legacy STOP_EXISTING=true make dev-all
```

Legacy 模式的数据不与 `campusos-dev` 命名卷共享。
如果升级前一直使用旧 `docker-compose.yml`，第一次切换不会自动合并两套 PostgreSQL；应先按
[备份与恢复](/operations/recovery) 导出并验证，再导入 `campusos-dev`，不要让两个 PostgreSQL 容器同时
挂载同一卷。

## 修改代码后会发生什么

统一判断规则如下：

| 改动范围 | 是否需要命令 | 加载方式 |
| --- | --- | --- |
| `cmd/`、`internal/`、`pkg/`、`sdk/`、`go.mod`、`go.sum` | 不需要 | API 轮询构建并自动重启成功的新二进制。 |
| 新 migration、`modules/**/*.yaml` | 不需要 | API 轮询检测，构建成功后执行向前 migration 并切换进程。 |
| Web/Admin 的 `.vue`、`.ts`、`.css` 等 | 不需要 | Vite HMR；浏览器保持当前页面或按 Vite 提示刷新。 |
| `docs-site/` 页面和主题源码 | 不需要 | VitePress 轮询重载。 |
| 仓库 `docs/`、README | 不需要 | 静态仓库文档没有运行时加载步骤。 |
| `.env.dev.local`、Compose 运行参数/端口/挂载 | 执行 `docker-dev.* up` | 不构建镜像；重新创建受影响容器并读取配置。 |
| 前端 `package.json`/lockfile、开发 Dockerfile、Compose 构建项、`dev-*.sh` | 执行 `docker-dev.* rebuild` | 显式重建镜像并启动，需要镜像源/依赖源可用。 |

容器未运行时可执行 `up`；完成 `git switch`、`git pull` 后先查看改动：普通源码只需热更新或 `up`，构建输入
变化才使用 `rebuild`。

```powershell
# Windows PowerShell
.\scripts\docker-dev.ps1 up
```

```bash
# Linux、WSL2、Git Bash
./scripts/docker-dev.sh up
```

`up` 内部使用 `docker compose up -d --no-build --wait`，因此已有镜像时不会访问 Docker Hub；`rebuild` 才对
API/Web/Admin/Docs 使用 `--build --force-recreate`。两者都无需先执行 `down`。`docker-dev.* build` 只构建镜像而不启动容器，`docker restart` 也不会
读取新的 Compose 环境配置。分支切换不会自动回滚已经执行的数据库 migration；
遇到不兼容的降级必须先备份，再按迁移/重置流程显式处理。

### Go 后端

`api` 容器每秒检查 Go 源码、migration 和 module descriptor：

1. 先构建新的候选二进制；
2. 再执行向前 migration；
3. 两者都成功后，优雅停止旧进程并启动新进程；
4. 构建或 migration 失败时保留上一次成功进程，并在日志中显示错误。

查看日志：

```bash
./scripts/docker-dev.sh logs api
```

Docker 开发进程的标准输出仍保留在 `docker compose logs`，同时由启动脚本追加到宿主仓库
`.campusos/logs/api.log`、`web.log`、`admin.log`、`docs.log`。Plugin UI 网关只提供静态、已校验产物，不写入用户文件内容。 因此管理后台“平台日志”在 Docker 模式也能
读取并 follow 实时输出；这不是 Docker 导致能力缺失，而是容器 stdout 与原生日志文件原先没有桥接。
修改 Compose 构建项或 `deploy/docker/dev-*.sh` 后需要重新构建/创建对应容器：

```bash
./scripts/docker-dev.sh rebuild
```

Windows 使用 `.\scripts\docker-dev.ps1 rebuild`。旧容器不会自动获得新的入口脚本；仅刷新浏览器无效。

### Web、Admin 与 Docs

三个前端使用独立 `node_modules` 卷和锁定依赖种子。源码通过绑定挂载进入容器，Vite/VitePress 使用轮询
监听，因此 Windows Docker Desktop 和 Linux 都能触发 HMR。

修改 `package.json` 或 `pnpm-lock.yaml` 后重新运行：

```bash
./scripts/docker-dev.sh rebuild
```

`rebuild` 自带 `--build`，会重建发生依赖变化的目标并重新播种依赖卷。

## 在没有宿主 Node.js 时增删依赖

以下示例会修改绑定挂载的 `web/package.json` 和 lockfile：

```bash
docker compose \
  --env-file deploy/docker/.env.dev.example \
  -f compose.dev.yml \
  run --rm --no-deps web \
  /usr/local/bin/campusos-dev-frontend pnpm add <package>
```

完成后再次执行 `docker-dev.sh rebuild` 或 PowerShell 的 `docker-dev.ps1 rebuild`。

## 手动迁移与校验

日常 `up` 自动应用正向迁移。需要查看或单独执行迁移时，已构建开发 API 镜像的项目可在 PostgreSQL 运行期间执行以下命令。

```powershell
.\scripts\docker-dev.ps1 migrate status
.\scripts\docker-dev.ps1 migrate check
.\scripts\docker-dev.ps1 migrate up
```

```bash
./scripts/docker-dev.sh migrate status
./scripts/docker-dev.sh migrate check
./scripts/docker-dev.sh migrate up
```

PowerShell 和仅安装 Docker 的 Bash 环境通过当前 Compose 项目的临时 API 容器运行迁移，并复用非 root 开发用户及 Go 缓存。Linux 原生应用与 Docker 基础设施混合运行时，Bash 仍可使用宿主维护 CLI 或 Go。两种路径均使用项目选中的数据库。`down` 回退一个已应用迁移，`reset` 仅适用于 development/test，并要求 `CAMPUSOS_RESET_CONFIRM` 等于当前库名。恢复边界见[备份与恢复](../operations/recovery.md)。

## 运行测试

全量 Go 测试：

```bash
./scripts/docker-dev.sh test
```

Windows：

```powershell
.\scripts\docker-dev.ps1 test
```

Git Bash 与 PowerShell 入口均在临时 API 容器内创建 `/tmp/campusos-go-test`，再由容器 shell 设置测试路径：这避免
Git Bash/MSYS 改写 Docker 参数，也不会在源码包目录创建被 Git 忽略的 `.campusos/` 测试数据。请直接使用上述脚本，
不要手工追加 `/workspace`、`/go-cache` 等容器绝对路径环境变量。

前端示例：

```bash
docker compose \
  --env-file deploy/docker/.env.dev.example \
  -f compose.dev.yml \
  run --rm --no-deps web \
  /usr/local/bin/campusos-dev-frontend pnpm test:component
```

完整发布门禁仍建议在仓库根目录执行 `make release-check`；Docker 开发栈不替代数据库恢复和浏览器发布验收。

## 进入容器

```bash
./scripts/docker-dev.sh shell
```

PowerShell：

```powershell
.\scripts\docker-dev.ps1 shell
```

工作区位于 `/workspace`。Go 和 pnpm 缓存保存在命名卷，不写入宿主 `node_modules`。
直接绕过脚本调用 Compose 时，非 `1000:1000` 的 Linux 开发者应显式传入
`CAMPUSOS_DEV_UID=$(id -u)` 和 `CAMPUSOS_DEV_GID=$(id -g)`。

## 停止与重置

只停止容器并保留数据库和依赖缓存：

```bash
./scripts/docker-dev.sh down
```

Windows：

```powershell
.\scripts\docker-dev.ps1 down
```

删除开发容器和开发命名卷：

```bash
./scripts/docker-dev.sh reset --confirm
```

Windows 对应：

```powershell
.\scripts\docker-dev.ps1 reset -Confirm
```

`down` 和 `reset` 都会先停止仍在运行的受管原生开发进程。`reset` 会删除开发 PostgreSQL、Redis、NATS
和依赖缓存卷，不会删除绑定挂载的源码；工作区 `data/` 仍需按项目规则单独备份和管理。

## Windows 注意事项

- `.gitattributes` 将普通文本、Shell、Dockerfile、YAML 和资源包固定为 UTF-8/LF；Windows 专用
  `.ps1`、`.bat`、`.cmd` 使用 CRLF，二进制文件不转换。
- 支持 EditorConfig 的编辑器会读取 `.editorconfig`。提交前运行
  `python scripts/check-line-endings.py --include-untracked`；需要修复时显式追加 `--fix`，脚本不会暂存。
- 不要在 Windows Containers 模式运行。
- Defender 或索引软件可能降低大型仓库绑定挂载速度；优先把仓库放在 WSL2 文件系统。
- PowerShell 脚本只在当前进程临时放宽执行策略，不要求永久修改系统策略。

## Linux 注意事项

- Fedora/RHEL 等启用 SELinux 的主机若拒绝绑定挂载，应按组织策略给仓库目录授予容器文件上下文，
  不要关闭 SELinux。
- rootless Docker 可以运行开发栈，但宿主端口和绑定挂载权限必须由当前用户拥有。
- 如果曾用旧开发镜像产生 root 所有的 `.vitepress/cache` 或 Vite 缓存，先把该缓存归还给当前用户，
  再重建开发镜像；当前脚本不会继续产生 root 所有文件。
- ARM64 主机依赖上游镜像提供对应架构；CampusOS Go 二进制会按 BuildKit 的目标架构编译。

## 常见问题

**API 显示 VCS ownership 错误**

开发构建已使用 `-buildvcs=false`，避免宿主 Git UID 与容器 UID 不同造成失败。若仍出现该错误，确认使用的是
当前 `compose.dev.yml` 和开发镜像。

**页面打开但 `/api` 失败**

Vite 在容器内必须使用 `CAMPUSOS_API_PROXY_TARGET=http://api:8080`。不要把该值改回容器内的
`localhost:8080`。

**修改代码没有刷新**

先运行 `docker-dev.* ps` 确认对应服务健康，再用 `docker-dev.* logs <service>`（服务名选择
`api`、`web`、`admin` 或 `docs`）查看监听或构建错误。
前端还需确认 `CHOKIDAR_USEPOLLING=true` 未被覆盖，并检查源码目录已授权给 Docker Desktop。若改的是环境、
依赖、Compose 构建项或容器入口脚本，执行 `docker-dev.* rebuild`；仅环境/端口/挂载变化执行 `up`，普通源码
不要用 `docker restart` 处理。

**默认端口冲突**

运行 `docker-dev.* setup` 生成本地配置并修改端口。向导会在启动前报告具体冲突项。

**首页首次打开连续刷新，或提示插件隔离界面暂不可用**

先区分两个请求来源。Vite日志若连续出现 `new dependencies optimized` 和 `optimized dependencies changed. reloading`，表示懒加载页面发现了新的组件依赖，触发开发服务器整页重载；它与每5秒一次的Docker健康探针无关。Web/Admin入口已加载完整Element Plus样式，因此组件解析器关闭重复的按组件样式注入，避免首次打开首页及预加载页面时连续重载。修改Vite配置会重启一次开发服务器，普通源码热更新继续生效。背景见[Vite 5依赖预构建说明](https://v5.vite.dev/config/dep-optimization-options)。

若 `/api/v1/plugin-v5/ui?parent_origin=...` 返回403，核对 `parent_origin` 是否精确出现在 `.env.dev.local` 的 `CAMPUSOS_PLUGIN_UI_PARENTS` 中。`localhost`、`127.0.0.1`、LAN IP和不同端口分别属于不同来源；仅设置 `CAMPUSOS_DEV_ALLOW_LAN=true` 和UI绑定，不会自动批准这些来源。例如使用开发机 `192.168.1.20:3000` 时，保留仍需使用的来源并补充：

```dotenv
CAMPUSOS_PLUGIN_UI_PARENTS="http://localhost:3000 http://localhost:3001 http://192.168.1.20:3000 http://192.168.1.20:3001"
```

改值后运行 `docker-dev.* up`，无需为此重新构建镜像。清单每4秒同步会更新页面上的插件状态，403本身不会触发整页刷新。不要将任意Host或通配符加入允许列表；远程加载真实插件资源还须满足前述通配DNS和3003网关可达条件。没有可用插件时，正常清单可以返回空数组，首页仍可使用。

### 隔离插件页显示 localhost 拒绝连接

本节更新时间：2026-11-15（Asia/Shanghai）。RSS 2.1.0 的 opaque 沙箱通过本站加载，不需要 3003 或通配域名；PDF 等仍使用独立子域的界面需要浏览器直接连接 3003 网关。另一台设备访问`http://192.168.1.20:3000`时，`<租约>.localhost`仍然指向那台设备自己。已加入正确Parents也不能解决这个地址问题。

在`deploy/docker/.env.dev.local`同时设置下列值，并将示例IP换成实际开发机地址。已有可信LAN许可保持；其余API和数据服务继续使用回环绑定：

```dotenv
CAMPUSOS_DEV_ALLOW_LAN=true
CAMPUSOS_DEV_PLUGIN_UI_BIND=0.0.0.0
CAMPUSOS_PLUGIN_UI_SCHEME=http
CAMPUSOS_PLUGIN_UI_DOMAIN=192.168.1.20.sslip.io
CAMPUSOS_PLUGIN_UI_PARENTS="http://localhost:3000 http://localhost:3001 http://192.168.1.20:3000 http://192.168.1.20:3001"
```

此例使用[sslip.io](https://sslip.io/)的嵌入IP解析，也可以使用自己的专用通配DNS。域名须在访问设备上解析到开发机；网络DNS策略可能限制此类解析。不要去掉每个租约的隔离子域，或将插件改为与Web/Admin同源。

执行`docker-dev.* up`应用，再执行`docker-dev.* lan-check`；Bash与PowerShell共用同一诊断。它会检查精确Parents、拒绝LAN使用localhost，并以隔离子域探测`/health`。配置变更会重新创建受影响的API/网关容器，旧租约随之失效；刷新用户页面后从插件中心重新打开。无需重新导入包或重新批准用途。远端设备仍须验证自己的DNS、3003入站连接和实际插件加载。

**发送验证码显示成功但没有邮件**

检查配置摘要是否显示 `Email provider: fake`。Fake Provider 不发送邮件；在
`deploy/docker/.env.dev.local` 中配置 `EMAIL_PROVIDER=smtp` 和 `EMAIL_SMTP_*` 后重新运行
`docker-dev.* setup --start`（PowerShell 使用 `setup -Start`），再申请新的验证码。旧 Fake 事件不会补发。

**Windows PowerShell 中输入 `sh` 后没有启动项目**

`sh` 只会尝试进入 POSIX Shell。PowerShell 的项目启动命令是
`.\scripts\docker-dev.ps1 setup -Start` 或 `.\scripts\docker-dev.ps1 up`；误进入 Shell 时使用
`exit` 或 `Ctrl+C` 返回。

## v1.2 v5 UI 网关

更新时间：2026-10-18（Asia/Shanghai）。插件 UI 只来自已签名、受管且当前获批的包。API 在内部 3004 监听资源请求，Node 网关在 3003 只代理有限 `/ui/<租约>/...` 静态资源，不挂载源码目录，不构建插件，不透传认证头。每个租约有独立子域，父页还限制 iframe 可导航的域。配置、SDK 挂载或容器入口变更需 `docker-dev.* rebuild`；本轮验收使用独占 PG16、原生 race 服务与相同 Node 网关，没有重启共享开发栈。

原生、Docker 和 LAN 的变量及通配 DNS/TLS 要求见[配置与端口](configuration.md#v5-插件与隔离界面)。默认父页面为 localhost:3000/3001，改用 127.0.0.1、LAN IP 或域名时须同步精确父 Origin。安装与批准不自动启用插件；真实后端 Runner 仍由 V12-05/06 实施。


## 管理后台编辑运行配置（2026-10-29）

标准 `.env.dev.local` 经 `docker-dev.* up` 注册后，可在管理端“系统与运维 → 运行配置”编辑常用运行项，选择仅保存或保存并重启 API。表单读取隐藏密钥；也可选择“打开配置文件”，验证当前管理员密码或MFA后编辑完整env，先应用到表单草稿，再确认保存。完整文件包含真实凭据，须私下编辑；上一份文件保存在私有 `.bak`，管理权限/验证/CSRF及必需意图审计通过后才写文件。API应用重启从同一文件读取白名单字段，解决容器环境快照的问题；数据库、端口、网络、挂载和主密钥仍走本机部署工具。未挂载Docker Socket、不重建镜像、不修改账号与业务数据；只在本次重启等待期间查询状态，不刷新整页。

自定义 `CAMPUSOS_DOCKER_DEV_ENV` 默认关闭编辑，避免改错标准文件；原生可显式设置 `CAMPUSOS_MANAGED_ENV_FILE`。升级已有标准开发容器执行一次 `./scripts/docker-dev.sh up` 或 `.\scripts\docker-dev.ps1 up`。Linux实际保存/重启已验证，Windows仍需目标实机证据。

## 构建输入与日志保留

更新时间：2026-11-16（Asia/Shanghai）。`.cache`、本地日志、运行数据不进入镜像上下文；API仅复制Go构建输入，前端修改不再使Go构建层失效。Go依赖与编译结果使用BuildKit缓存，开发依赖卷继续复用。

所有Compose入口使用`local`日志驱动，默认每份10MB、最多3份，可通过`CAMPUSOS_DOCKER_LOG_MAX_SIZE`及`CAMPUSOS_DOCKER_LOG_MAX_FILES`调整。开发文件日志另由容器内共享写入器限制：`CAMPUSOS_LOG_MAX_BYTES=10485760`、`CAMPUSOS_LOG_KEEP=3`，即活动文件加3份历史，stdout保留完整输出。首次接管已有超大日志时先保留为历史文件，随后按轮转顺序淘汰；不会清空数据库、业务审计或验收证据。配置和镜像需在`rebuild`后生效，不仅重启Docker守护进程。

## 数据卷清单与离线备份

更新时间：2026-11-16（Asia/Shanghai）。`make docker-up`/`docker-infra-up`统一启动开发基础设施，`docker-down`停止同一开发栈并保留数据。`docker-dev.* tools-up`仅按需启动回环5050的pgAdmin。旧根Compose只在显式legacy流程中使用，全部敏感端口限定回环。

`python3 scripts/docker-storage.py inventory`跨平台只读列出卷的用途、引用容器和物理位置；数据库、Redis/NATS、pgAdmin及未知卷均归为受保护数据，未挂载不等于可删除。开发文件在工作区data，数据库在campusos-dev_postgres-data；部署文件在campusos_campusos-data，数据库在campusos_postgres-data，不能只复制data便认为已备份全站。

开发离线备份使用与正式部署相同的v3校验合同。先运行`docker-dev.* shell`，在API容器中显式执行`go build -o bin/campusosctl ./cmd/campusosctl`，退出后运行`docker-dev.* backup`。入口检查预构建CLI及Python，停止当前开发应用和跟踪的原生写入者，保留PG，通过临时非root维护容器生成并校验backups归档；完成后应用保持停止，维护完成再运行up。Windows也在Linux容器中构建CLI，不使用Windows exe。密钥独立保管；恢复须使用[恢复复核协议](/operations/recovery)，不向当前库直接导入。

如需项目独立构建缓存，可显式创建构建器：

```bash
docker buildx create --name campusos-dev --driver docker-container --buildkitd-config deploy/docker/buildkitd.toml
python3 scripts/docker-storage.py cache-prune --builder campusos-dev
# 检查上一步输出后，通过 --apply 执行所选专用构建器的清理。
```

默认命令仅展示，保留最近使用的10小时缓存；提供的GC配置也限定专用构建器空间。工具拒绝default、desktop-linux等共享构建器，不实现卷删除。原共享引擎的镜像/缓存还可能属于ros1-slam，本次不自动回收；镜像创建时间也不是缓存最后使用时间。

## 轻量网关、轮询与资源预算

更新时间：2026-11-16（Asia/Shanghai）。通用plugin-ui镜像仅复制受限HTTP网关脚本，以10001用户、只读根目录、无额外能力运行，不安装pnpm/PDF依赖，不挂载源码或依赖卷。开发与正式Compose均提供此服务；生产另有独立组件入口。3003只服务已签名且当前有权访问的资产；API内部3004不发布到宿主，隔离域名、精确Parents及当前授权检查保持。生产跨主机须配置自己的通配DNS/TLS与精确父Origin；localhost默认仅用于本机，不宣称已验收公网TLS。

启动器在监视器预算充足的原生Linux默认文件事件，在Windows/WSL或inotify上限低于131072的Linux默认轮询；`CAMPUSOS_DEV_WATCH_POLLING=true/false`可显式覆盖，轮询间隔默认1000ms，可用`CAMPUSOS_DEV_WATCH_INTERVAL`调整。直接调用Compose不进行宿主检测。API先检查路径、大小、时间和inode元数据，仅变化时读取源码摘要；编译失败继续保留上次服务并重试，未变更不重复读取全部源码。Go测试文件仍纳入变化检查，不以统计信息替代包或资产安全校验。

`docker-dev.* core-up`可在新启动时只启动API、Web、网关及基础设施，不强制停止已运行的Admin/Docs。完整up保持原行为；tools-up单独开启pgAdmin。开发API默认6GiB/4CPU，为编译留余量；三个前端各1GiB，网关128MiB，PG1GiB，Redis/NATS各256MiB，均有PID上限。可用`CAMPUSOS_<SERVICE>_MEMORY/CPUS`调整；这些是初始运行预算，不是吞吐或容量保证。正式API默认2GiB/2CPU、静态前端各256MiB。NATS健康检查改为真实/healthz，不再只运行--help。

开发镜像显式安装PGDG PostgreSQL 16客户端，避免Debian默认15无法备份PG16；客户端主版本纳入Docker合同检查，备份入口也在停止写入者前核对实际服务端版本。PGDG源配置依据[PostgreSQL官方Debian说明](https://www.postgresql.org/download/linux/debian/)。

如使用专用构建器，在本地配置设置`CAMPUSOS_DOCKER_BUILDER=campusos-dev`后再build/rebuild；Bash和PowerShell均显式传入builder，不切换全局默认。共享引擎中已有缓存保留，不能据新GC模板声称已经释放磁盘。

当前开发机inotify上限65536，实测事件模式在Admin/Docs出现ENOSPC；保留原始失败日志后自动选择1000ms轮询，未修改宿主sysctl。显式设置false仍可覆盖自动选择，管理员应先确认监视器余量。构建输出、.cache及.campusos目录不参与前端监听。

### 在线数据库覆盖备份

独立 Admin 可在“系统与运维 → 数据库备份”选择手动/间隔/每日覆盖，默认仅手动。开发容器写入工作区 `backups/database/dev/`，独立于 PostgreSQL 命名卷；新备份校验成功后替换当前并保留上一份。只有数据库表结构与数据，附件/插件文件和部署密钥仍需独立备份。策略、审批失效暂停、限额及空库恢复见[备份恢复手册](../operations/recovery.md#管理端手动与定时覆盖数据库备份)。修改该目录的部署设置后通过 `docker-dev.* up` 应用，服务不挂载 Docker Socket。
