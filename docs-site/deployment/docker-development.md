---
updatedAt: '2027-01-01'
---

# Docker 跨平台开发

安装 Docker Engine 或 Docker Desktop、Compose v2 和 Python 3.10 以上版本。使用 Linux 容器。在仓库根执行命令。Windows 入口是 `.\scripts\docker-dev.ps1`，Linux 入口是 `./scripts/docker-dev.sh`，参数由同一个 Python 程序处理。

## 新建站点

```bash
./scripts/docker-dev.sh setup --start
./scripts/docker-dev.sh admin-init operator 管理员
./scripts/docker-dev.sh status
```

```powershell
.\scripts\docker-dev.ps1 setup -Start
.\scripts\docker-dev.ps1 admin-init operator 管理员
.\scripts\docker-dev.ps1 status
```

在终端输入初始密码。两组命令只需选一组。已安装的站点再次执行 `setup` 不会覆盖凭据。开发站默认要求新成员验证邮箱。网关未就绪时暂停注册，管理员仍可初始化并登录。默认地址为 [论坛](http://127.0.0.1:3000/)、[后台](http://127.0.0.1:3001/admin/)、[文档](http://127.0.0.1:3002/) 和 [API 就绪检查](http://127.0.0.1:18100/readyz)。

`setup` 使用 `deploy/docker/.env.dev.example` 在 `deploy/docker/.site-dev/` 内创建 `settings.env`、`management.env` 和两份随机数据库秘密。妥善保管目录。不得提交、上传或复制给不受信任者。默认项目名是 `campusos-site-dev`，使用独立的 PostgreSQL、原件和编译缓存卷。不会加载仓库根 `.env` 或旧 `.env.dev.local`。请勿把旧数据库或数据卷接入新开发站。

## 日常迭代

| 命令 | 作用 |
| --- | --- |
| `config`、`ps`、`logs api` | 校验设置、查看服务、读取最近日志 |
| `up` | 使用已构建的镜像启动或应用端口等设置 |
| `build`、`rebuild` | 构建依赖，后者还会启动服务。修改锁文件、Vite 配置、工作区或镜像定义后使用 |
| `status` | 检查实例迁移与结构 |
| `down` | 停止该项目并保留卷 |

浏览器源码和文档目录只读挂载，Vite 负责热更新。文档的更新日期随 Markdown 源文件提供，预览容器无需挂载 Git 历史。API 监听 Go 文件及迁移变更，构建成功后才停止旧进程。仅开发站自动应用本链待执行迁移。生产站请使用独立的部署和备份流程。

## 在开发站测试后台插件与模型

`management.env` 只通过开发 API 容器的只读挂载传给服务器。使用本机临时材料，避免在开发站使用生产密钥。早期开发站没有此文件时按未配置处理，可从 `deploy/docker/management.env.example` 复制到开发站设置目录。

1. 按[管理包演练](/plugins/manifest)生成测试包，把 `public.env` 里完整的 `CAMPUSOS_ADMIN_EXTENSION_KEYS=…` 公钥配置行复制到 `management.env`，签名私钥留在独立目录。
2. 测试[管理模型](/guide/managed-ai)时将 `CAMPUSOS_MODEL_CATALOG` 设置为单行 JSON。凭据按引用写入独立的 `CAMPUSOS_MODEL_TOKEN_CHAT` 等字段。使用开发 API 容器实际可达的测试网关。容器中的 `127.0.0.1` 仅指当前容器的网络空间。
3. 使用 UTF-8 文本，一行一个 `名称=原始值`，无需外层引号，不支持变量替换。不要把值放进命令行、网页或源码。`config` 校验设置，`up` 让修改生效，核对后台来源后再批准。首次切换到新版启动器请运行 `rebuild`。
4. 停用测试能力时移除对应配置并再次运行 `up`。确认原公钥被撤销、目标不再可用。重新登记同一公钥仍需重新审批。

### 使用本机示例

在独立开发站的设置目录里编辑 `management.env`。用本机 Python 运行下面的命令，将输出的完整单行 JSON 粘贴到 `CAMPUSOS_MODEL_CATALOG=` 之后，无需密钥。文件中同名设置只能保留一条。

```bash
python3 -I -B contracts/inference/admin/mock_provider.py --catalog
```

先运行 `./scripts/docker-dev.sh up`，再在单独终端运行 `./scripts/docker-dev.sh model-mock`。Windows 对应命令为 `.\scripts\docker-dev.ps1 up` 和 `.\scripts\docker-dev.ps1 model-mock`，可使用 `py -3` 替代 `python3`。示例仅在 API 容器内监听 `127.0.0.1:18423`。它不会随开发站自动启动，重新创建 API 容器后需手动再运行一次。

按[试用步骤](/guide/managed-ai#无需密钥的开发站演练)核对预览、取消和固定响应。退出时在模拟终端按 Ctrl+C。删除临时目录配置并重新运行 `up`。原生开发站请参考仓库的 `contracts/inference/admin/README.md`。

## 启用邮箱验证

开发站不会随容器启动真实邮件网关。先登录[后台注册设置](http://127.0.0.1:3001/admin/registration)，核对「注册必须验证邮箱」和邮件状态。默认情况下，未配置或无法连接网关时，登录页会提示「暂时无法注册」。

1. 单独启动支持按投递编号去重的[事务邮件网关](/operations/integrations#注册与邮件服务)。开发时使用测试网关和测试邮箱。API 容器内的回环地址可用 HTTP，访问容器外的网关请使用 HTTPS。
2. 在 `deploy/docker/.site-dev/management.env` 中设置 `CAMPUSOS_MAIL_RELAY`，并提供其引用的 `CAMPUSOS_MAIL_TOKEN_*` 和独立的 `CAMPUSOS_MAIL_SEAL_*`。每项占一行。保留默认的 `CAMPUSOS_REGISTRATION=managed`，让后台管理注册方式。
3. 首次切换到支持邮件配置的开发镜像时运行 `rebuild`。之后改动 `management.env`，执行 `./scripts/docker-dev.sh up` 或 `.\scripts\docker-dev.ps1 up` 使其生效。
4. 后台点击「刷新状态」。看到「邮件网关可连接」和「注册已开放」后，在论坛登录页点击「重新检查」再打开「注册账号」。注册表单会有邮箱输入框和「发送验证码」按钮。验证成功将自动绑定找回邮箱。

若只需在隔离开发站测试普通发帖，站点所有者可以在「注册设置」明确选择「允许免邮箱注册」并确认。测试结束后切回邮箱验证。此前显式配置的 `open`、`email` 或 `closed` 会锁定后台设置。

## 连接与排错

- Go 镜像内访问模块代理超时时，如果本机已有 Go 1.25 和完整模块缓存，执行 `setup` 后把 `settings.env` 中的 `CAMPUSOS_DEV_GO_STAGE` 改为 `api-local`，执行 `rebuild`。构建使用临时 `go mod vendor` 目录，关闭外部 Go 代理。Node 首次安装仍需下载前端依赖。
- 数据库不发布宿主端口，API 固定本机回环。需要短期局域网调试时，仅在可信网络使用无真实数据的开发站，同时设置 `CAMPUSOS_DEV_ALLOW_LAN=true` 和目标界面的 `CAMPUSOS_DEV_WEB_BIND`、`CAMPUSOS_DEV_ADMIN_BIND` 或 `CAMPUSOS_DEV_DOCS_BIND` 为 `0.0.0.0`。运行 `lan-check` 和 `up`。论坛和后台代理均能访问 API，明文开发站不要输入真实密码或令牌。
- 端口冲突时单独调整四项端口。不要通过删除卷修复启动问题。主机 Docker Hub 认证和网络问题与站点模型配置无关。
