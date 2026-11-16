-- Never remove operator-created grants or any backup/policy files.
DO $$ BEGIN
 IF EXISTS(SELECT 1 FROM admin_role_permissions WHERE permission_code LIKE 'platform.database_backup.%' AND (role_id<>'security_admin' OR created_by<>'system:migration-37'))
 OR EXISTS(SELECT 1 FROM role_permissions r JOIN permission_definitions p ON p.id=r.permission_id WHERE p.code LIKE 'platform.database_backup.%') THEN
  RAISE EXCEPTION 'database backup permission has non-seed references';
 END IF;
END $$;
DELETE FROM admin_role_permissions WHERE permission_code IN ('platform.database_backup.read','platform.database_backup.manage','platform.database_backup.export');
DELETE FROM permission_definitions WHERE code IN ('platform.database_backup.read','platform.database_backup.manage','platform.database_backup.export');
