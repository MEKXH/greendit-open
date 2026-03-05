-- 000004_add_bot_support.up.sql
-- 添加 AI 聊天机器人支持：用户 bot 标记、评论 bot 回复字段、交互记录表

-- ========== users 表扩展 ==========
ALTER TABLE users ADD COLUMN IF NOT EXISTS is_bot BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE users ADD COLUMN IF NOT EXISTS bot_provider VARCHAR(50);

CREATE INDEX IF NOT EXISTS idx_users_is_bot ON users (id) WHERE is_bot = TRUE AND deleted_at IS NULL;

-- ========== comments 表扩展 ==========
ALTER TABLE comments ADD COLUMN IF NOT EXISTS is_bot_reply BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE comments ADD COLUMN IF NOT EXISTS trigger_comment_id BIGINT;
ALTER TABLE comments ADD COLUMN IF NOT EXISTS ai_provider VARCHAR(50);
ALTER TABLE comments ADD COLUMN IF NOT EXISTS ai_model VARCHAR(100);
ALTER TABLE comments ADD COLUMN IF NOT EXISTS ai_tokens_used INTEGER NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_comments_is_bot_reply ON comments (is_bot_reply) WHERE is_bot_reply = TRUE;
CREATE INDEX IF NOT EXISTS idx_comments_trigger_comment_id ON comments (trigger_comment_id) WHERE trigger_comment_id IS NOT NULL;

-- ========== bot_interactions 交互记录表 ==========
CREATE TABLE IF NOT EXISTS bot_interactions (
    id BIGSERIAL PRIMARY KEY,
    bot_user_id BIGINT NOT NULL,
    trigger_user_id BIGINT NOT NULL,
    post_id BIGINT NOT NULL,
    trigger_comment_id BIGINT NOT NULL,
    bot_reply_id BIGINT,
    ai_provider VARCHAR(50) NOT NULL,
    ai_model VARCHAR(100) NOT NULL,
    tokens_used INTEGER NOT NULL DEFAULT 0,
    processing_time_ms INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_bot_interactions_status
    ON bot_interactions (status, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_bot_interactions_bot_user
    ON bot_interactions (bot_user_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_bot_interactions_trigger_user
    ON bot_interactions (trigger_user_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_bot_interactions_deleted_at ON bot_interactions (deleted_at);
