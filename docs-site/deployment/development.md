---
updatedAt: '2027-01-01'
---

# 本机源码开发

需要 Go 1.25、Node.js 22.22.2、pnpm 8.15.9、Python 3.10+ 和 PostgreSQL 16。使用 Bash 运行以下命令。只想快速搭建论坛可使用[Docker 开发站](/deployment/docker-development)。

## 准备依赖

```bash
make install
(cd docs-site && pnpm install --frozen-lockfile)
make contracts-check
make build
```

`build/site/bin/` 下有 `server` 和 `campusosctl`。两个浏览器应用分别在 `apps/web/dist`、`apps/admin/dist`。机器工具、Windows 客户端和文档站单独构建。

## 启动一个新站点

创建独立的 UTF-8 空库，为服务账号授予该库的所有权。通过受保护的环境设置 `CAMPUSOS_DATABASE_URL`。若启用原件存储，将 `CAMPUSOS_DATA_DIR` 指向新的私有绝对目录。不能使用旧实例或共享数据。详见[环境配置](/deployment/configuration)。

```bash
export CAMPUSOS_WEB_DIST="$PWD/apps/web/dist"
export CAMPUSOS_ADMIN_DIST="$PWD/apps/admin/dist"
build/site/bin/campusosctl instance init
build/site/bin/campusosctl instance status
build/site/bin/campusosctl instance admin-init --login owner --name 校园管理员
build/site/bin/server
```

首个管理员只初始化一次，密码在交互终端输入。打开 [论坛](http://127.0.0.1:18100/) 和 [管理端](http://127.0.0.1:18100/admin/)。在管理端建立开放版块，进入「注册设置」核对[邮箱验证与邮件服务](/operations/integrations#注册与邮件服务)，再用普通成员账号验证发帖。开发时可在独立终端分别运行 `make web-dev`、`make admin-dev` 和 `make docs-dev`，以各终端实际地址为准。

## 验证

`make test` 和 `make browser` 使用 Docker 创建临时 PostgreSQL，浏览器检查还需用 `CAMPUSOS_BROWSER` 指定 Chrome 可执行文件。不要把测试数据库变量配置给日常运行的服务。完整检查见[开发与验证](/contributing/workflow)。
