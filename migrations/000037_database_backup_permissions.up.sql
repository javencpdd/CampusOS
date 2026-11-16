-- Database snapshots are an independent Admin-only operational capability.
-- Policy/status are private deployment files, not plugin/User configuration.
INSERT INTO permission_definitions(id,code,domain,resource,action,description,risk_level,allowed_scope_types,audit_level) VALUES
 (900000000000003701,'platform.database_backup.read','platform','database_backup','read','读取数据库备份策略和状态（无表内容）','medium','["global"]','standard'),
 (900000000000003702,'platform.database_backup.manage','platform','database_backup','manage','管理数据库手动和定时覆盖备份','high','["global"]','required'),
 (900000000000003703,'platform.database_backup.export','platform','database_backup','export','导出含全部表数据的数据库备份','high','["global"]','required');
INSERT INTO admin_role_permissions(role_id,permission_code,created_by) VALUES
 ('security_admin','platform.database_backup.read','system:migration-37'),
 ('security_admin','platform.database_backup.manage','system:migration-37'),
 ('security_admin','platform.database_backup.export','system:migration-37');
