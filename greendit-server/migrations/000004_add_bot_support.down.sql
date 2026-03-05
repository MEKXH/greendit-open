-- 000004_add_bot_support.down.sql
-- 回滚 AI 机器人支持

DROP TABLE IF EXISTS bot_interactions;

DROP INDEX IF EXISTS idx_comments_trigger_comment_id;
DROP INDEX IF EXISTS idx_comments_is_bot_reply;
ALTER TABLE comments DROP COLUMN IF EXISTS ai_tokens_used;
ALTER TABLE comments DROP COLUMN IF EXISTS ai_model;
ALTER TABLE comments DROP COLUMN IF EXISTS ai_provider;
ALTER TABLE comments DROP COLUMN IF EXISTS trigger_comment_id;
ALTER TABLE comments DROP COLUMN IF EXISTS is_bot_reply;

DROP INDEX IF EXISTS idx_users_is_bot;
ALTER TABLE users DROP COLUMN IF EXISTS bot_provider;
ALTER TABLE users DROP COLUMN IF EXISTS is_bot;
