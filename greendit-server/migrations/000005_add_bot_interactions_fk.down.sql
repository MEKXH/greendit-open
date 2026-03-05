-- 000005_add_bot_interactions_fk.down.sql
-- 回滚外键约束

ALTER TABLE comments DROP CONSTRAINT IF EXISTS fk_comments_trigger_comment;
ALTER TABLE bot_interactions DROP CONSTRAINT IF EXISTS fk_bot_interactions_bot_reply;
ALTER TABLE bot_interactions DROP CONSTRAINT IF EXISTS fk_bot_interactions_trigger_comment;
ALTER TABLE bot_interactions DROP CONSTRAINT IF EXISTS fk_bot_interactions_post;
ALTER TABLE bot_interactions DROP CONSTRAINT IF EXISTS fk_bot_interactions_trigger_user;
ALTER TABLE bot_interactions DROP CONSTRAINT IF EXISTS fk_bot_interactions_bot_user;
