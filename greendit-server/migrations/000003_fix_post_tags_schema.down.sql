-- 000003_fix_post_tags_schema.down.sql
-- 回滚 post_tags 审计字段修复

DROP INDEX IF EXISTS idx_post_tags_unique;
CREATE UNIQUE INDEX idx_post_tags_unique ON post_tags (post_id, tag_id);

ALTER TABLE post_tags DROP COLUMN IF EXISTS deleted_at;
ALTER TABLE post_tags DROP COLUMN IF EXISTS updated_at;
