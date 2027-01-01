---
updatedAt: '2027-01-01'
---

# 环境配置

服务从进程环境读取配置。原生站点用受保护的 `/etc/campusos/instance.env`，Docker 发布实例由 `prepare.py` 生成专用设置。开发环境使用单独的配置目录。以下默认值对应直接运行源码构建的服务，部署模板会覆盖其中一部分。

<!--@include: ../../docs/help/模块化实例开发.md#settings-->

## 可选能力

| 功能 | 配置与授权 |
| --- | --- |
| 成员注册 | 默认验证邮箱。未配置邮件服务时暂停注册，详见[注册与邮件服务](/operations/integrations#注册与邮件服务) |
| 管理插件 | `CAMPUSOS_ADMIN_EXTENSION_KEYS` 只登记可信发布者公钥。[导入后按版块审批](/plugins/package-import) |
| 管理模型 | `CAMPUSOS_MODEL_CATALOG` 和单独的 `CAMPUSOS_MODEL_TOKEN_*`。由管理员确认目标与场景，详见[模型接入](/guide/managed-ai) |
| 个人 API | 新站默认关闭。站点所有者在「个人 API」启用，成员自己[创建设备](/guide/permission-configuration) |
| 外部连接 | `CAMPUSOS_MACHINE_CATALOG`、`CAMPUSOS_WEBHOOK_CATALOG` 和 `CAMPUSOS_MAIL_RELAY` 分开配置。见[外部连接](/operations/integrations) |

## 部署时检查

正式入口使用 HTTPS 和安全 Cookie，反向代理将 `/`、`/admin/` 和 `/api/` 交给同一实例。个人 API 请求不能由代理补入 Cookie。不要让日志、构建系统或前端环境变量接触用户凭证、模型密钥及完整数据库连接串。

迁移或改动数据目录前阅读[备份与恢复](/operations/recovery)。数据目录、发布目录、备份目录分别管理。
