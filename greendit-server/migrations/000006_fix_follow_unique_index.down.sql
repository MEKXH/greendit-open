-- 000006_fix_follow_unique_index.down.sql
-- 回滚：恢复不兼容软删除的旧索引（仅用于回滚，不推荐在生产使用）

DROP INDEX IF EXISTS idx_unique_follow_relationship;
CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_follow ON follows (follower_id, following_id);
