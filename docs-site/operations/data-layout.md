---
updatedAt: '2027-01-01'
---

# 数据目录

一个站点包括一份程序、一套 PostgreSQL 16 数据库、一个可选的私有原件目录和独立的运行设置。请把它们和离线备份分开管理。

| 内容 | 原生部署 | Docker 发布实例 |
| --- | --- | --- |
| 程序与网页 | `/opt/campusos/releases/<修订>/`，由 `current` 指向 | 已核验的只读程序镜像 |
| 设置 | `/etc/campusos/instance.env` | 项目内 `stack.env`、`instance.env` 和 `secrets/` |
| 业务数据 | 由 `CAMPUSOS_DATABASE_URL` 指向的独立库 | 项目专属 `postgres` 卷 |
| 文件原件 | `CAMPUSOS_DATA_DIR`，默认部署示例为 `/var/lib/campusos` | `originals` 卷 |
| 备份 | 站点目录之外的独立存储 | 维护进程使用 `backups` 卷，再单独离机保存 |

## 数据和文件如何关联

数据库保存账号关系、帖子、授权、文档与每个版本的原件引用。磁盘文件采用服务器分配的键，显示名称不决定路径。启用原件后，`objects/.volume-id` 绑定当前实例。发现卷不匹配时应核对数据库和挂载路径，不能直接改写标识。

站点管理端的「数据架构」用于核对领域表、字段及外键，「原件与容量」用于核对存储。停写后可运行 `campusosctl instance assets check`。不要按文件名删除对象。

## 哪些内容需要另外保管

站点外部凭据、程序校验信息和备份摘要独立保存。开发站的 `deploy/docker/.site-dev/` 有单独的配置。Windows 资料在当前 Windows 用户的本机目录。服务器的[离线备份](/operations/recovery)无法还原个人电脑的草稿或模型连接。
