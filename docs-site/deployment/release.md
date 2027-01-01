---
updatedAt: '2027-01-01'
---

# Linux 部署

适用于 Linux amd64、PostgreSQL 16 和新建的独立站点。用 `make package` 从源码构建候选。开发机已有完整依赖缓存时可以执行 `make package RELEASE_FLAGS=--offline`。运行站点无需 Go、Node 或桌面运行库。

从可信交付方接收压缩包与校验信息。可以先在隔离环境用 `make release-check RELEASE_DIR="$DIST" RELEASE_CHECKSUM="$CHECKSUM"` 验证运行、恢复和浏览器界面。生产主机只需已核验的运行包。

<!--@include: ../../docs/help/模块化部署.md#verify-->

如选择容器，完成上述步骤后转到 [Docker 部署](/deployment/docker)。以下为原生服务。切换前先阅读[环境配置](/deployment/configuration)和[恢复流程](/operations/recovery)。

<!--@include: ../../docs/help/模块化部署.md#linux-->
