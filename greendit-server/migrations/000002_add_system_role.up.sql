-- 000002_add_system_role.up.sql
-- 添加系统角色字段，替代简单的 is_admin 布尔标记
-- 支持更灵活的角色体系：user / admin / moderator 等

ALTER TABLE users ADD COLUMN IF NOT EXISTS system_role VARCHAR(20) NOT NULL DEFAULT 'user';

-- 将已有管理员标记迁移到 system_role 字段
UPDATE users SET system_role = 'admin'
    WHERE system_role = 'user'
    AND EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'users' AND column_name = 'is_admin'
    );

CREATE INDEX IF NOT EXISTS idx_users_system_role ON users (system_role);
