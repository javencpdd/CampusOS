# CampusOS Docker 开发 Skill 使用说明

> 更新时间：2027-01-01

[技能索引](README.md) · [操作决策表](../sources/campusos-docker-development/references/docker-development-contract.md) · [开发站操作手册](../../docs-site/deployment/docker-development.md) · [正式部署](../../docs/help/模块化部署.md)

`$campusos-docker-development` 负责 Docker 开发站的启动、排障和功能验收。主开发技能统一安排测试与进度。普通咨询无需启动 Docker，排障默认只读。

## 检查正在运行的站点

在仓库根执行以下命令。Windows 可将 `python3` 换为 `py -3`。已使用独立站点目录时，保持启动时的 `CAMPUSOS_DEV_HOME`。

```bash
# 查看当前服务、回环端口、API 就绪和论坛注册状态
python3 -I -B skills/sources/campusos-docker-development/scripts/check_dev.py

# 要求注册表单必须提供邮箱验证，状态不符时返回失败
python3 -I -B skills/sources/campusos-docker-development/scripts/check_dev.py --expect-registration email
```

脚本复用开发启动器的配置校验，读取 Compose 服务列表并核对端口归属。只向本机回环地址请求 `/readyz` 和论坛代理的 `/api/registration`。不登录、不发码、不重启服务，不打印密钥或原始日志。

未指定预期时，`unavailable` 表示邮件服务未就绪、当前无法注册，站点本身可能运行正常。可选预期还包括 `email`（验证邮箱）、`open`（免邮箱）和 `closed`（主动暂停）。检查通过返回 0，站点检查失败或预期不符返回 1。页面交互和真实收信需要分别确认。

## 常见任务

```text
使用 $campusos-docker-development 只读检查我访问的论坛为什么没有邮箱输入框，核对当前端口、注册方式和页面提示。
```

```text
使用 $campusos-docker-development 分析 go mod download 长时间未完成的原因，评估本机依赖缓存能否用于 api-local。
```

已挂载的源码通常由 Vite 或开发 API 自动更新。普通设置用 `config` 和 `up`，镜像构建输入变化才需要 `rebuild`。运行中的 API 可自动应用迁移，改动前务必核对源码挂载和数据库归属。隔离演练使用独立目录、项目名、端口、卷和临时凭据。

## 验证技能脚本

`make skill-check` 同时运行开发流程和 Docker 技能的隔离脚本单测。只验证本技能时可执行以下命令，无需启动开发站。

```bash
python3 -I -B -m unittest discover -s skills/sources/campusos-docker-development/scripts -p 'test_*.py'
```
