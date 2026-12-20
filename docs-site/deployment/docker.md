# Docker 单主机部署与迁移

> 最新更新时间：2026-12-20；当前源码与默认部署镜像统一使用 `v1.1.0-dev`（`v1.1-dev`）；插件重构尚未构成 Final 发布声明。

CampusOS 提供经过仓库门禁检查的单主机 Docker Compose 交付。宿主机不需要安装 Go、Node.js、
PostgreSQL、Redis 或 NATS，只需要 Git、Docker 和 Compose v2。

完整部署栈和独立 API 组件通过 Compose 注入运行配置，并固定 `CAMPUSOS_SKIP_DOTENV=true`。

## 版本号与运行方式

未宣布正式发布前，源码中的应用版本、部署模板的 `CAMPUSOS_IMAGE_TAG` 默认值和镜像元数据统一为
`v1.1.0-dev`（镜像 tag 不带前缀 `v`：`1.1.0-dev`）。版本号相同表示来自同一开发阶段，**不表示**
已经完成正式发布验收。历史版本 `v0.13.0` 仅用于追溯，不再作为当前模板默认值。

版本号不是运行模式开关：开发栈挂载工作区并热重载，可使用本地测试配置；本页的单主机部署栈构建
固定镜像，更新源码需重新构建镜像。`CAMPUSOS_ENV=production` 还会校验非开发密钥、禁止 fake 邮件
投递并启用安全 Cookie。联网部署需要配置 SMTP、TLS、备份与恢复流程，不能仅因 tag 一致就把开发
配置用于生产。已有 `.env.docker` 不会因模板修改而自动覆盖；如仍写着旧 tag，需自行将其中的
`CAMPUSOS_IMAGE_TAG` 改为 `1.1.0-dev` 后执行部署更新。

## 支持边界

| 宿主平台 | 支持方式 |
| --- | --- |
| Windows 10/11 x64 | Docker Desktop，启用 WSL2 和 Linux Containers |
| Linux x64/arm64 | Docker Engine 与 `docker compose` v2 |
| 原生 Windows Containers | 不支持；CampusOS 镜像是 Linux 容器 |
| 多节点、高可用集群 | 不属于 v0.13；当前合同是单主机、单 API 实例 |

“跨平台”表示同一套 Linux 容器可在受支持的 Windows 或 Linux Docker 宿主上运行，不表示兼容所有历史
Windows 版本、32 位主机或没有 Compose v2 的环境。仓库本轮真实整栈证据来自 Linux `amd64`；
Windows Docker Desktop 和 Linux `arm64` 发布前仍应在目标 Runner 执行本页验收清单。

## 交付组成

`compose.deploy.yml` 启动：

- PostgreSQL、Redis、NATS；
- CampusOS API；
- 用户前台、管理后台和官方文档三个 Nginx 容器；
- 可选 pgAdmin；
- 仅恢复时显式运行的 maintenance 容器。

同一组服务还提供独立 Compose 文件：

| 组件 | 独立配置 | 镜像 |
| --- | --- | --- |
| PostgreSQL/Redis/NATS | `deploy/docker/components/compose.infra.yml` | 上游固定主版本镜像 |
| API | `deploy/docker/components/compose.api.yml` | `campusos-api:<tag>` |
| 用户前台 | `deploy/docker/components/compose.web.yml` | `campusos-web:<tag>` |
| 管理后台 | `deploy/docker/components/compose.admin.yml` | `campusos-admin:<tag>` |
| 官方文档 | `deploy/docker/components/compose.docs.yml` | `campusos-docs:<tag>` |

根 `compose.deploy.yml` 通过 `extends` 复用这些服务定义，因此一键配置与独立配置不会维护两份实现。

PostgreSQL、Redis、NATS 和 CampusOS `data/` 使用由脚本显式创建的外部命名卷。API 以 UID `10001`
的非 root 用户运行，不挂载 Docker socket、不使用 privileged 模式；`campusos_backend` 创建为
Docker internal 网络，仅 edge 网络承载 Web/Admin 到 API 的代理通信。Web/Admin 的 `/api` 由各自
Nginx 反向代理到 API。

## 首次启动

### Linux

```bash
./scripts/docker-deploy.sh init
./scripts/docker-deploy.sh config
./scripts/docker-deploy.sh up
```

### Windows PowerShell

```powershell
Set-ExecutionPolicy -Scope Process Bypass
.\scripts\docker-deploy.ps1 init
.\scripts\docker-deploy.ps1 config
.\scripts\docker-deploy.ps1 up
```

`init` 从 `deploy/docker/.env.example` 生成 `.env.docker`，并为数据库、JWT、Challenge、Session 和 MFA
创建独立随机密钥。该文件被 Git 忽略；不要提交、发送到聊天或放入镜像。

默认地址：

| 服务 | 地址 |
| --- | --- |
| 用户前台 | `http://localhost:3000` |
| 管理后台 | `http://localhost:3001` |
| 官方文档 | `http://localhost:3002` |
| API 健康检查 | `http://127.0.0.1:8080/api/v1/health` |

当前管理端没有固定邮箱/密码的默认超级用户。`.env.docker` 中旧 `AUTH_BOOTSTRAP_ADMIN_SECRET` 仅用于用户域兼容引导/本地恢复，不会创建独立 `admin_accounts`。第一位管理域安全管理员须按[初始管理员安全](bootstrap-security.md)使用独立初始化配置和请求证明显式创建，随后关闭初始化并配置 MFA。

## 联网前配置

至少检查 `.env.docker`：

```dotenv
CAMPUSOS_ENV=production
HTTP_BIND=127.0.0.1
API_BIND=127.0.0.1
EMAIL_PROVIDER=smtp
EMAIL_SMTP_HOST=smtp.example.edu
EMAIL_SMTP_PORT=587
EMAIL_SMTP_USERNAME=...
EMAIL_SMTP_PASSWORD=...
EMAIL_SMTP_FROM=...
PUBLIC_WEB_URL=https://community.example.edu
PUBLIC_DOCS_URL=https://docs.example.edu
```

Compose 不自动签发 TLS 证书。正式环境应在外层使用 Caddy、Nginx、Traefik 或云负载均衡器终止 TLS，
只将必要的 Web/Admin/Docs 入口暴露到可信网络。API、PostgreSQL、Redis、NATS 和 pgAdmin 默认不应直接
暴露到公网。

## 常用操作

Linux：

```bash
./scripts/docker-deploy.sh ps
./scripts/docker-deploy.sh logs api
./scripts/docker-deploy.sh backup
./scripts/docker-deploy.sh down
```

Windows：

```powershell
.\scripts\docker-deploy.ps1 ps
.\scripts\docker-deploy.ps1 logs -Service api
.\scripts\docker-deploy.ps1 backup
.\scripts\docker-deploy.ps1 down
```

`down` 只停止并删除容器；供一键栈和分组件栈共用的外部网络及外部命名卷都会保留。不要把
`docker compose down -v` 当作日常停止命令。

## 分开构建和启动

先初始化共享密钥和五份组件配置：

```bash
./scripts/docker-component.sh init
```

Windows：

```powershell
.\scripts\docker-component.ps1 init
```

配置分两层：

- `.env.docker`：数据库密码、JWT、Challenge、Session、MFA、SMTP 等跨组件共享值；
- `.env.components/infra.env`、`api.env`、`web.env`、`admin.env`、`docs.env`：组件自己的端口、网络、
  数据卷和公开 URL 覆盖。

不要在五个文件中复制不同的数据库密码。API 与 PostgreSQL 必须读取同一个 `.env.docker`。

按顺序独立启动：

```bash
./scripts/docker-component.sh up infra
./scripts/docker-component.sh up api
./scripts/docker-component.sh up web
./scripts/docker-component.sh up admin
./scripts/docker-component.sh up docs
```

PowerShell：

```powershell
.\scripts\docker-component.ps1 up -Component infra
.\scripts\docker-component.ps1 up -Component api
.\scripts\docker-component.ps1 up -Component web
.\scripts\docker-component.ps1 up -Component admin
.\scripts\docker-component.ps1 up -Component docs
```

只构建一个镜像：

```bash
./scripts/docker-component.sh build api
./scripts/docker-component.sh build web
./scripts/docker-component.sh build admin
./scripts/docker-component.sh build docs
```

前端可以先启动，但 API 尚未健康时 `/api` 会返回代理错误。建议使用
`infra -> api -> web/admin/docs` 的顺序。停止时可以反向执行 `down`；独立停止 Docs 不影响 API，
停止某个前端也不会停止其他前端。

组件通过固定的 Compose 外部网络名和数据卷名协作。脚本会幂等创建 internal 的
`campusos_backend`、普通 edge 网络 `campusos_edge` 以及所需外部命名卷；如果同名 backend 已存在但
不是 internal，启动会拒绝继续，避免数据库隔离在不知情时降级。一键栈与分组件栈默认复用
`campusos_*` 命名卷，所以切换启动方式不会创建一套空数据库。修改网络或卷名时，必须让相关组件使用一致值。

同一时间只能有一个 PostgreSQL 容器挂载生产数据库卷。需要整实例备份或恢复时，先按
`docs -> admin -> web -> api -> infra` 停止分组件栈，再使用同一网络/卷配置启动总编排并执行
`docker-deploy.* backup|restore`；完成后可以再切回分组件模式。不要同时启动总编排 infra 和独立 infra。

## 更新版本

1. 先执行 `backup` 并把归档复制到另一块磁盘。
2. 保存当前 `.env.docker` 的受控副本。
3. 获取经过审查的新源码或发行包。
4. 执行 `build`，再执行 `up`。
5. 检查健康、登录、MFA、邮件、插件和关键内容。

API 启动时会等待 PostgreSQL 并执行尚未应用的向前 migration。不要修改已经执行过的历史 migration，
也不要在没有恢复演练时直接降级数据库。

## 备份

```bash
./scripts/docker-deploy.sh backup
```

```powershell
.\scripts\docker-deploy.ps1 backup
```

命令先停止 API/Web/Admin，在同 UID 的非 root 维护容器中生成当前 v3 归档，结束后保持停止。预构建镜像须先准备；备份/恢复不自动构建或拉取。归档保存在仓库根目录 `backups/`，包含：

- PostgreSQL 逻辑备份；
- 归一化到固定 `modules/` 与 `data/*` 布局的插件数据、模块数据、资源包和个人空间文件；
- 校验和及元数据。

API 镜像中的 `pg_dump` 主版本与 PostgreSQL 16 锁定一致。Linux/Unix 宿主上的归档会设置为 `0600`；
Windows 依赖当前用户目录 ACL，仍应把 `backups/` 视为敏感目录。归档不包含 `.env.docker`。Redis 与
NATS 是可重建运行状态，不作为跨主机权威备份。

## 恢复与迁移到新主机

迁移时需要两类材料：

1. `backups/campusos-backup-*.tar.gz`；
2. 原主机的 `.env.docker`，通过受控加密渠道单独传输。

保留原密钥才能继续解密既有 MFA 数据和受保护配置。CampusOS Session、Access Token、Refresh Token
不是可重新使用的恢复凭据；当前 v3 恢复会自动废止旧会话/机器凭据并建立新认证代次，复核后重新登录。

在新主机准备相同运行版本的预构建镜像和 migration/checksum；新空库先显式初始化当前迁移。把可信 v3 归档放入 `backups/`，密钥文件独立限制读取权限，然后执行：

```bash
./scripts/docker-deploy.sh restore backups/campusos-backup-20260729T000000Z.tar.gz --confirm
```

Windows：

```powershell
.\scripts\docker-deploy.ps1 restore `
  -Archive .\backups\campusos-backup-20260729T000000Z.tar.gz `
  -Confirm
```

恢复入口先严格校验归档。如果旧 API 正在运行，会先停止 API/Web/Admin 并产生安全备份；随后恢复受管数据和 SQL、轮换实例认证代次、废止旧凭据并暂停插件/出站。恢复后保持隔离，不自动重开整栈。可信本地运维应在相同维护镜像/数据卷中执行 `campusosctl recovery status`，依据独立撤权记录纠正账号/角色/授权，再按该次精确盘点 SHA 执行 `recovery review --confirm-offline`，最后显式启动。陈旧盘点、缺标记或 DB/文件不一致都拒绝启动。

完整命令与边界见[备份、恢复与版本验收](../operations/recovery.md)。仅支持同版本 v3；旧 v1/v2 不能直接开服。普通备份不包含部署密钥或容器镜像，仍须分别保管。Windows入口保持同一合同，实机验收按用户要求延期；不能把Linux结果视为Windows证据。

## 验收清单

```bash
curl -fsS http://127.0.0.1:8080/api/v1/health
```

随后人工确认：

1. 用户前台、管理后台和文档站可以打开。
2. 管理员能够重新登录并完成 MFA。
3. 历史帖子、图片、课表、插件和风格包可以读取。
4. 注册邮件能通过真实 SMTP 投递。
5. 管理端可靠任务没有持续增长的 pending/dead 异常。
6. 备份归档在另一环境完成过恢复演练。

## 常见问题

**Windows 上脚本无法执行**

使用 PowerShell 脚本。它会创建一键栈和分组件栈共用的外部网络及外部命名卷，其中
`campusos_backend` 使用 internal 隔离；直接执行原始 Compose 前也必须按同一属性创建
`campusos_backend` 和 `campusos_edge`。

**端口被占用**

修改 `.env.docker` 中 `WEB_PORT`、`ADMIN_PORT`、`DOCS_PORT` 和 `API_PORT`。

**生产启动拒绝配置**

确认 `CAMPUSOS_ENV=production`，并使用 `init` 生成的非默认 JWT、Bootstrap、Challenge、Session 和 MFA
密钥。不要重新使用仓库开发示例值。

**需要继续修改源码**

部署栈不会绑定源码。请使用 [Docker 跨平台开发环境](/deployment/docker-development)。

## 2026-11-16 网关与数据保留

最新更新时间：2026-11-16（Asia/Shanghai）。正式Compose新增独立plugin-ui轻量网关，默认仅回环3003；内部API3004不发布。API的UI Origin和Parents默认适用于本机localhost，跨设备部署必须按[隔离界面配置](configuration.md#v5-插件与隔离界面)设置自己的通配DNS/TLS与精确父来源。独立组件支持plugin-ui；无需把PDF前端源码或依赖挂到网关。

容器日志统一轮转，API文件日志独立有界；资源预算可配置。数据库和文件继续分别保存在原命名卷，优化不触发删除或自动迁移。开发与部署的卷清单及备份区别见[数据治理](docker-development.md#数据卷清单与离线备份)。

## 管理端在线数据库备份

“系统与运维 → 数据库备份”支持默认仅手动、间隔和每日定时覆盖；正式栈把宿主 `backups/database/deploy/` 绑定到 API 的 `/app/backups/database`，开发使用独立的 `dev/` 目录。Bash/PowerShell 的正式与独立 API 组件 `up` 在 API 构建后自动准备这个专用私有目录给 UID 10001，不修改其他数据目录或递归改属主。直接 Compose 启动前须先运行同版本 `scripts/docker-backup-dir.sh` 或 `.ps1`。

这份数据库归档与上文 v3 整站包分开，不含附件和部署密钥，也不能通过普通 `restore` 命令导入。数据库归档只恢复到未迁移的空库，并沿用授权隔离与本地复核；完整流程见[数据库覆盖备份](../operations/recovery.md#管理端手动与定时覆盖数据库备份)。删除容器/命名卷保留宿主备份目录，但宿主目录或硬盘丢失仍需独立副本恢复。
