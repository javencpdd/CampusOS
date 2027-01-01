---
name: campusos-docker-development
description: 处理 CampusOS 的 Bash 和 PowerShell Docker 开发站首配、端口、热更新、缓存与构建停滞问题。检查容器健康但页面功能异常、邮件注册或模型配置未生效，以及 compose.dev.yml、开发镜像和启动器变更。按影响范围执行只读诊断或隔离验收。
---

# CampusOS Docker 开发站

> 更新时间：2027-01-01

仅适用于 `compose.dev.yml` 管理的 Linux 开发容器。发布包、生产站和恢复流程见[部署手册](../../../docs/help/模块化部署.md)。主开发技能统一安排验证和进度记录。本技能只补充 Docker 专项证据。

## 选择操作

- **L0 咨询与排查**。解释命令时只读[开发指南](../../../docs-site/deployment/docker-development.md)及相关源码。排查在运行的开发站时，确认 Docker 上下文、目标项目和用户实际访问地址。按需执行下方只读检查。禁止为诊断隐式启动、重建、写库或清理资源。
- **L1 轻量修改**。说明、示例和局部文案只核对命令与链接。用户操作改变时再更新对应指南，快速开始变化才改 README。
- **L2 常规开发**。核对工作区，按[操作表](references/docker-development-contract.md)选择热更新、`up` 或 `rebuild`。变化涉及开发启动器、镜像或挂载时运行 `make docker-dev-test`。启动器改动还要检查对应 Bash 语法、PowerShell 解析及可用平台上的实际执行。
- **L3 高风险或跨端改造**。权限、迁移、凭据隔离或跨端行为改变时，使用独立开发站验证成功和失败路径。涉及发布配置或开发与发布共用逻辑时追加 `make docker-deploy-check`，把其余回归交给主开发技能统一安排。

**动手前确认数据归属。** 运行中的开发 API 会监听挂载的源码和迁移，重编译后可自动应用待执行迁移。修改迁移前先确认监听该工作树的所有实例。存在共享数据或归属不明时在独立源码副本和临时项目中验证。禁止接入生产数据库、重置已有卷、展示密钥或更改全局代理。

## 只读诊断与验收

从仓库根运行，Windows 可将 `python3` 换成 `py -3`。

```bash
python3 -I -B skills/sources/campusos-docker-development/scripts/check_dev.py
```

1. **容器**。脚本复用启动器校验当前 `CAMPUSOS_DEV_HOME` 或默认项目，检查 Compose 配置、5 个服务和端口归属。需要定位异常时单独看目标服务的近期日志，只报告脱敏摘要。涉及迁移才执行 `status`。
2. **服务**。脚本只向本机发布的 API 请求 `/readyz`，通过论坛实际端口请求 `/api/registration`。不跟随重定向。禁止把容器内的 `127.0.0.1` 当作宿主机。
3. **生效配置**。按[状态表](references/docker-development-contract.md#注册与邮件)判断注册方式。验收指定状态时使用 `--expect-registration`。用户反馈的端口或代理与本机不同时，单独核实其实际入口，不把本机结果套到其他站点。
4. **用户操作**。涉及界面时在目标地址检查真实页面、关键操作和异常提示。写入、发码、切换策略及模型调用用隔离站和模拟服务。区分容器可用、页面行为、模拟投递和真实收信。报告已测平台、端口、实际结果、未覆盖项及临时资源清理情况。

构建迟滞、缓存回收、管理端插件与模型、局域网及临时项目操作见[开发站约定](references/docker-development-contract.md)。继续上次任务前先查运行中的构建和测试，避免重复启动。
