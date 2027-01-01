---
updatedAt: '2027-01-01'
---

# Docker 部署

面向已核验的 Linux amd64 运行包。只做源码开发请使用[独立开发站](/deployment/docker-development)。生产实例使用新项目目录、独立命名卷和受保护的设置。不要复用开发环境或旧站点的数据库。

先在[Linux 部署](/deployment/release)完成第 1 节，保留 `RUNTIME`、`MANIFEST`、`REVISION`。双端网页与 API 由同一站点提供。管理员插件、Windows 客户端和个人工具分别交付。恢复前核对[数据目录](/operations/data-layout)和[备份说明](/operations/recovery)。

<!--@include: ../../docs/help/模块化部署.md#docker-->
