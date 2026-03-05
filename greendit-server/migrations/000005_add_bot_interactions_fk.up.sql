-- 000005_add_bot_interactions_fk.up.sql
-- 为 bot_interactions 表添加外键约束，确保引用完整性

ALTER TABLE bot_interactions
    ADD CONSTRAINT fk_bot_interactions_bot_user
    FOREIGN KEY (bot_user_id) REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE bot_interactions
    ADD CONSTRAINT fk_bot_interactions_trigger_user
    FOREIGN KEY (trigger_user_id) REFERENCES users(id) ON DELETE CASCADE;

ALTER TABLE bot_interactions
    ADD CONSTRAINT fk_bot_interactions_post
    FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE;

ALTER TABLE bot_interactions
    ADD CONSTRAINT fk_bot_interactions_trigger_comment
    FOREIGN KEY (trigger_comment_id) REFERENCES comments(id) ON DELETE CASCADE;

ALTER TABLE bot_interactions
    ADD CONSTRAINT fk_bot_interactions_bot_reply
    FOREIGN KEY (bot_reply_id) REFERENCES comments(id) ON DELETE SET NULL;

-- comments.trigger_comment_id 自引用外键
ALTER TABLE comments
    ADD CONSTRAINT fk_comments_trigger_comment
    FOREIGN KEY (trigger_comment_id) REFERENCES comments(id) ON DELETE SET NULL;
