-- 000001_init.down.sql
-- 回滚初始数据库结构：按依赖关系倒序删除所有表和索引

-- 先删除高级索引（避免 DROP TABLE 时因部分索引引起的依赖问题）
DROP INDEX IF EXISTS idx_tags_usage_count;
DROP INDEX IF EXISTS idx_tags_name_unique;
DROP INDEX IF EXISTS idx_community_subscriptions_notification;
DROP INDEX IF EXISTS idx_community_subscriptions_community;
DROP INDEX IF EXISTS idx_community_subscriptions_user;
DROP INDEX IF EXISTS idx_unique_community_subscription;
DROP INDEX IF EXISTS idx_follows_following;
DROP INDEX IF EXISTS idx_follows_follower;
DROP INDEX IF EXISTS idx_unique_follow_relationship;
DROP INDEX IF EXISTS idx_messages_conversation;
DROP INDEX IF EXISTS idx_users_karma_active;
DROP INDEX IF EXISTS idx_comments_post_score;
DROP INDEX IF EXISTS idx_posts_community_active;
DROP INDEX IF EXISTS idx_posts_hot_score;
DROP INDEX IF EXISTS idx_unique_user_comment_vote;
DROP INDEX IF EXISTS idx_unique_user_post_vote;

-- 按外键依赖倒序删除表
DROP TABLE IF EXISTS saved_posts;
DROP TABLE IF EXISTS notifications;
DROP TABLE IF EXISTS refresh_tokens;
DROP TABLE IF EXISTS conversations;
DROP TABLE IF EXISTS message_attachments;
DROP TABLE IF EXISTS messages;
DROP TABLE IF EXISTS community_subscriptions;
DROP TABLE IF EXISTS follows;
DROP TABLE IF EXISTS votes;
DROP TABLE IF EXISTS comments;
DROP TABLE IF EXISTS post_tags;
DROP TABLE IF EXISTS content_blocks;
DROP TABLE IF EXISTS posts;
DROP TABLE IF EXISTS tags;
DROP TABLE IF EXISTS community_moderators;
DROP TABLE IF EXISTS communities;
DROP TABLE IF EXISTS users;
