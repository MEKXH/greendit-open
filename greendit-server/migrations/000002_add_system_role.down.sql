-- 000002_add_system_role.down.sql
-- 回滚系统角色字段

DROP INDEX IF EXISTS idx_users_system_role;
ALTER TABLE users DROP COLUMN IF EXISTS system_role;
