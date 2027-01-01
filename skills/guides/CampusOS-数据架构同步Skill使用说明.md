# CampusOS 数据架构同步 Skill 使用说明

> 更新时间：2027-01-01

[技能索引](README.md) · [迁移链](../../migrations/modular/README.md) · [数据库目录](../../docs/architecture/数据库目录.md) · [存储与备份](../../docs/architecture/数据存储与备份边界.md)

使用 `$campusos-data-architecture-sync` 维护实际 PostgreSQL 结构、后台 `/admin/architecture` 和离线参考。该页面展示源码内核对过的表、字段与外键，无须读取运行实例中的用户数据。

1. 用 `python3 -B skills/sources/campusos-data-architecture-sync/scripts/check_architecture_sync.py --root .` 检查现状。该命令只比较仓库文件。
2. 检查 `migrations/modular/*.sql`、领域模型和持久化层。新结构追加六位序号迁移。复核锁、索引、已有数据、修复方式和恢复点。
3. 按模式维护 `apps/admin/src/features/architecture/catalog/domains/<schema>.json`。表名、中文用途、首次建表迁移、字段顺序、显式索引与真实外键必须匹配。跨领域逻辑引用在相应设计文档说明。
4. 执行 `make database-er` 生成 `migrations.json` 和离线目录。运行 `make database-check lineages architecture-check`，在临时 PostgreSQL 核对实际结构和重复初始化。
5. 修改页面后运行 `make admin-build ui-test browser`。涉及数据目录或备份边界时同步操作说明，使用隔离候选演练升级与恢复。禁止将真实凭据或表内容写入页面和验收记录。
