# 旧版资源目录

> 更新于 2027-01-01 · [当前实例的数据位置](../docs/architecture/数据存储与备份边界.md)

此目录可能留有旧实例的资源、插件或本机文件。不要直接清空，也不要按旧示例向这里复制包。核对正在使用的实例及挂载路径后再做数据维护。

- 实例使用独立的 PostgreSQL 数据库和 `CAMPUSOS_DATA_DIR` 指定的私有对象目录。按[配置说明](../docs/architecture/配置与运行边界.md)确认实际位置，按[备份与恢复](../docs/help/模块化备份与恢复.md)协调停写、备份和核对。
- 站点外观按[风格包指南](../docs/help/模块化风格包.md)导入。站点所有者在管理端核验并批准[管理插件](../contracts/admin-plugins/README.md)。
- [个人插件](../contracts/windows-plugins/README.md)由成员在 Windows 客户端处理。站点对象卷不保存个人插件和个人模型密钥。

六份旧示例说明见[文档封存索引](../archive/legacy/v1.2.367/README.md)。
