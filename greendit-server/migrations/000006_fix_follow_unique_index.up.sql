-- 000006_fix_follow_unique_index.up.sql
-- 修复关注表唯一索引：GORM AutoMigrate 创建的旧索引不兼容软删除
-- 旧索引缺少 WHERE deleted_at IS NULL 条件，导致取关后重新关注时 duplicate key 错误

DROP INDEX IF EXISTS idx_unique_follow;

-- 幂等保障：CREATE IF NOT EXISTS 不会重复创建
CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_follow_relationship
    ON follows (follower_id, following_id) WHERE deleted_at IS NULL;
