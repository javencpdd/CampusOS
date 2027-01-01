---
updatedAt: '2027-01-01'
---

# 三端架构

论坛与管理端各有一套浏览器应用，共用一个 Go 服务。Windows 应用和用户自编的工具通过独立个人 API 访问站点。个人插件只运行在用户电脑，后台插件只处理被批准的治理规则。

```text
apps/web      ── 成员会话 ──┐
apps/admin    ── 后台会话 ──┤   cmd/server
apps/windows  ── 个人令牌 ──┼─→ internal/app → 领域用例 → PostgreSQL、私有原件
独立机器工具    ── 机器授权 ──┘
```

## 从源码定位功能

| 目录 | 负责什么 |
| --- | --- |
| `cmd/server`、`cmd/campusosctl` | 站点进程入口、初始化和离线维护 |
| `internal/app`、`internal/transport/http/registry` | 装配依赖和受众路由，生成接口清单 |
| `internal/domains` | 身份、社区、文件、文档、通知、知识、模型和各项业务规则 |
| `internal/flows` | 跨域流程，如举报审核、提示、活动 |
| `internal/extensions` | 管理插件包和有限规则执行 |
| `internal/operations`、`migrations/modular` | 初始化、恢复、结构迁移和运维 |
| `apps/web/src/features`、`apps/admin/src/features` | 用户端与管理端各自的页面、模型和组件 |
| `apps/windows/src` | 桌面界面、论坛请求、凭据库、插件代理、执行器与个人模型 |
| `contracts`、`sdk`、`plugins` | 公共合同、开发工具和分端插件示例 |
| `deploy`、`tests`、`tools` | 按目标分开的部署、验证与构建工具 |

## 业务数据如何变化

写请求先核对当前用户、受众、操作范围和对象修订。领域用例负责自己数据的变更，必要时在同一事务内记录命令结果、审计和待消费事件。通知等后续处理可独立重试。阅读时重新检查权限，避免从过期的索引或通知读回已撤回内容。

一个站点有独立的数据库和私有原件目录。管理台「数据架构」可查表、字段和依赖。服务启动检查结构版本，变更使用显式的离线命令。参见[数据目录](/operations/data-layout)。

## 故障时保留的能力

没有外部模型、插件或 Windows 客户端时，站点仍提供基础论坛。配置无效的管理插件停止提供提示，审核员仍能人工处理案件。个人插件隔离检查失败时，桌面端禁止运行插件，阅读与编辑独立可用。
