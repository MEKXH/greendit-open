-- 000003_fix_post_tags_schema.up.sql
-- 修复 post_tags 表缺失的审计字段，确保 GORM 软删除和关联查询正常

ALTER TABLE post_tags ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW();
ALTER TABLE post_tags ADD COLUMN IF NOT EXISTS deleted_at TIMESTAMPTZ;

-- 重建唯一索引，增加软删除条件
DROP INDEX IF EXISTS idx_post_tags_unique;
CREATE UNIQUE INDEX idx_post_tags_unique ON post_tags (post_id, tag_id) WHERE deleted_at IS NULL;
