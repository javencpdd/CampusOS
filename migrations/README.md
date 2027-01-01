# 数据库安装与迁移

[唯一迁移链](modular/README.md)由 Go 服务和命令共同嵌入。使用独立 PostgreSQL 16 数据库和私有原件目录。`make server-build` 后，在目标实例独立的环境中运行下列命令。

```bash
build/site/bin/campusosctl instance init
build/site/bin/campusosctl instance status
```

`init` 持有独占维护锁，仅接受空库或校验通过的同链实例。服务启动不会迁移。新增迁移按六位前缀顺序追加，历史文件不可改写。迁移后更新 `apps/admin/src/features/architecture/catalog/domains/` 中的表、字段、索引、外键和中文释义。运行 `make database-check lineages` 在独立 PostgreSQL 验证结构、幂等、漂移及外部库拒绝。

需要保留同链数据时先停写，将数据库、原件和清单一起备份，在隔离实例恢复、复核并完成交接。升级前确认程序与迁移匹配。恢复及批准流程见[部署资料](../docs/README.md)。程序回退只允许同一数据库结构。已经产生新写入时先保全增量。

旧 `public.users` 等安装库与本链不兼容，`init` 将拒绝它们。旧安装 SQL 和工具只供[离线核对](../archive/legacy/v1.2.323/README.md)。禁止在原库直接执行清理或向前迁移。不要向新站导入旧登录会话、授权、代签密钥或密文配置。
