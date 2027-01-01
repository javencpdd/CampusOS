# 旧应用源码与离线迁移参考

2026-12-31 在切换默认入口前从 `djw-update` 的工作树采集。基准提交 `be7904559962d5fc3d0afe5627ec4af61b24163c` 不含全部文件。索引记录 2876 项，含当时 426 项未跟踪文件。[逐文件路径与校验值](sources.json)和[分卷校验值](SHA256SUMS)供独立复核。

| 本机分卷 | 数量 | 离线用途 |
| --- | ---: | --- |
| `application.zip` | 1507 | 原服务、入口、模块、依赖清单与配置样例 |
| `browser.zip` | 306 | 原根目录 Web、Admin 源码与测试 |
| `legacy-extensions.zip` | 168 | 旧插件、示例、SDK |
| `migration-tools.zip` | 515 | 旧 SQL、ER 图、迁移和部署脚本、CI |
| `shared-cli.zip` | 380 | 当时旧管理命令也引用的共用迁移链和 Go 依赖 |

本机分卷保存在 `backups/source/legacy/v1.2.323/`，不随版本库、站点安装包和站点备份复制。异机阅读需要单独保管分卷。按实际依赖核对和解压后，已从新目录重新构建旧服务和管理命令。源码不包含现有站点的环境、账号、数据库、文件目录和依赖缓存。旧二进制未作为源码收录。

```bash
python3 archive/verify.py --index archive/legacy/v1.2.323 backups/source/legacy/v1.2.323
python3 archive/verify.py --index archive/legacy/v1.2.323 backups/source/legacy/v1.2.323 --restore /tmp/campusos-legacy-reference
```

第二条命令需要新目录，不能覆盖现有文件。历史记录所写的旧相对路径均从还原目录的根查找。旧脚本只能用于独立的离线副本，禁止连接当前运行库。对照[现行数据库入口](../../../migrations/README.md)及[成员插件与模型参考](../../windows-client/v1.2.321/README.md)。
