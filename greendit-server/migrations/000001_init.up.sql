-- 000001_init.up.sql
-- Greendit 初始数据库结构（PostgreSQL）
-- 包含所有基础表、外键约束和性能索引

-- ========== 用户表 ==========
CREATE TABLE IF NOT EXISTS users (
    id BIGSERIAL PRIMARY KEY,
    username VARCHAR(20) NOT NULL UNIQUE,
    email VARCHAR(255) NOT NULL UNIQUE,
    password TEXT NOT NULL,
    avatar VARCHAR(500),
    bio VARCHAR(500),
    karma INTEGER NOT NULL DEFAULT 0,
    online_status BOOLEAN NOT NULL DEFAULT true,
    post_count INTEGER NOT NULL DEFAULT 0,
    comment_count INTEGER NOT NULL DEFAULT 0,
    followers_count INTEGER NOT NULL DEFAULT 0,
    following_count INTEGER NOT NULL DEFAULT 0,
    subscribed_communities_count INTEGER NOT NULL DEFAULT 0,
    last_active_at TIMESTAMPTZ,
    language VARCHAR(10) NOT NULL DEFAULT 'zh-CN',
    age INTEGER,
    gender VARCHAR(50),
    address VARCHAR(200),
    birthday TIMESTAMPTZ,
    website VARCHAR(200),
    occupation VARCHAR(100),
    interests VARCHAR(500),
    is_verified BOOLEAN NOT NULL DEFAULT false,
    is_admin BOOLEAN NOT NULL DEFAULT false,
    is_banned BOOLEAN NOT NULL DEFAULT false,
    banned_until TIMESTAMPTZ,
    -- 隐私设置（嵌入式结构）
    is_profile_public BOOLEAN NOT NULL DEFAULT true,
    show_bio BOOLEAN NOT NULL DEFAULT true,
    show_online_status BOOLEAN NOT NULL DEFAULT true,
    show_email BOOLEAN NOT NULL DEFAULT true,
    show_created_at BOOLEAN NOT NULL DEFAULT false,
    show_age BOOLEAN NOT NULL DEFAULT true,
    show_gender BOOLEAN NOT NULL DEFAULT true,
    show_address BOOLEAN NOT NULL DEFAULT false,
    show_birthday BOOLEAN NOT NULL DEFAULT true,
    show_website BOOLEAN NOT NULL DEFAULT true,
    show_occupation BOOLEAN NOT NULL DEFAULT true,
    show_interests BOOLEAN NOT NULL DEFAULT true,
    is_posts_public BOOLEAN NOT NULL DEFAULT true,
    is_comments_public BOOLEAN NOT NULL DEFAULT true,
    is_saved_posts_public BOOLEAN NOT NULL DEFAULT true,
    is_vote_history_public BOOLEAN NOT NULL DEFAULT false,
    allow_private_messages BOOLEAN NOT NULL DEFAULT true,
    -- 通知设置（嵌入式结构）
    system_notifications BOOLEAN NOT NULL DEFAULT true,
    welcome_notifications BOOLEAN NOT NULL DEFAULT true,
    moderation_notifications BOOLEAN NOT NULL DEFAULT true,
    new_post_notifications BOOLEAN NOT NULL DEFAULT true,
    new_comment_notifications BOOLEAN NOT NULL DEFAULT true,
    post_vote_notifications BOOLEAN NOT NULL DEFAULT true,
    comment_vote_notifications BOOLEAN NOT NULL DEFAULT true,
    email_notifications BOOLEAN NOT NULL DEFAULT false,
    email_digest BOOLEAN NOT NULL DEFAULT false,
    email_frequency VARCHAR(20) NOT NULL DEFAULT 'daily',
    push_notifications BOOLEAN NOT NULL DEFAULT true,
    sound_enabled BOOLEAN NOT NULL DEFAULT true,
    vibration_enabled BOOLEAN NOT NULL DEFAULT true,
    quiet_hours_enabled BOOLEAN NOT NULL DEFAULT false,
    quiet_hours_start VARCHAR(10) NOT NULL DEFAULT '22:00',
    quiet_hours_end VARCHAR(10) NOT NULL DEFAULT '08:00',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_users_deleted_at ON users (deleted_at);
CREATE INDEX IF NOT EXISTS idx_users_karma ON users (karma);
CREATE INDEX IF NOT EXISTS idx_users_last_active_at ON users (last_active_at);
CREATE INDEX IF NOT EXISTS idx_users_age ON users (age);
CREATE INDEX IF NOT EXISTS idx_users_birthday ON users (birthday);
CREATE INDEX IF NOT EXISTS idx_users_is_banned ON users (is_banned);

-- ========== 社区表 ==========
CREATE TABLE IF NOT EXISTS communities (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL UNIQUE,
    title VARCHAR(100) NOT NULL,
    description TEXT,
    icon VARCHAR(500),
    banner VARCHAR(500),
    category VARCHAR(50),
    language VARCHAR(10) NOT NULL DEFAULT 'zh-CN',
    rules TEXT,
    guidelines TEXT,
    subscribers INTEGER NOT NULL DEFAULT 0,
    post_count INTEGER NOT NULL DEFAULT 0,
    is_private BOOLEAN NOT NULL DEFAULT false,
    is_archived BOOLEAN NOT NULL DEFAULT false,
    require_approval BOOLEAN NOT NULL DEFAULT false,
    owner_id BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_communities_owner FOREIGN KEY (owner_id) REFERENCES users (id)
);

CREATE INDEX IF NOT EXISTS idx_communities_deleted_at ON communities (deleted_at);
CREATE INDEX IF NOT EXISTS idx_communities_category ON communities (category);
CREATE INDEX IF NOT EXISTS idx_communities_subscribers ON communities (subscribers);
CREATE INDEX IF NOT EXISTS idx_communities_is_private ON communities (is_private);
CREATE INDEX IF NOT EXISTS idx_communities_owner_id ON communities (owner_id);

-- ========== 社区管理员表 ==========
CREATE TABLE IF NOT EXISTS community_moderators (
    id BIGSERIAL PRIMARY KEY,
    community_id BIGINT NOT NULL,
    user_id BIGINT NOT NULL,
    role VARCHAR(20) NOT NULL DEFAULT 'moderator',
    can_delete_posts BOOLEAN NOT NULL DEFAULT true,
    can_delete_comments BOOLEAN NOT NULL DEFAULT true,
    can_ban_users BOOLEAN NOT NULL DEFAULT false,
    can_edit_settings BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_community_moderators_community FOREIGN KEY (community_id) REFERENCES communities (id),
    CONSTRAINT fk_community_moderators_user FOREIGN KEY (user_id) REFERENCES users (id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_moderator ON community_moderators (community_id, user_id)
    WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_community_moderators_deleted_at ON community_moderators (deleted_at);

-- ========== 标签表 ==========
CREATE TABLE IF NOT EXISTS tags (
    id BIGSERIAL PRIMARY KEY,
    name VARCHAR(50) NOT NULL,
    color VARCHAR(7),
    description TEXT,
    usage_count INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_tags_deleted_at ON tags (deleted_at);

-- ========== 帖子表 ==========
CREATE TABLE IF NOT EXISTS posts (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(300) NOT NULL,
    summary TEXT,
    score INTEGER NOT NULL DEFAULT 0,
    view_count INTEGER NOT NULL DEFAULT 0,
    comment_count INTEGER NOT NULL DEFAULT 0,
    upvotes INTEGER NOT NULL DEFAULT 0,
    downvotes INTEGER NOT NULL DEFAULT 0,
    status VARCHAR(20) NOT NULL DEFAULT 'published',
    is_pinned BOOLEAN NOT NULL DEFAULT false,
    is_locked BOOLEAN NOT NULL DEFAULT false,
    moderator_id BIGINT,
    moderation_note TEXT,
    last_comment_at TIMESTAMPTZ,
    user_id BIGINT NOT NULL,
    community_id BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_posts_user FOREIGN KEY (user_id) REFERENCES users (id),
    CONSTRAINT fk_posts_community FOREIGN KEY (community_id) REFERENCES communities (id)
);

CREATE INDEX IF NOT EXISTS idx_posts_deleted_at ON posts (deleted_at);
CREATE INDEX IF NOT EXISTS idx_posts_score ON posts (score);
CREATE INDEX IF NOT EXISTS idx_posts_view_count ON posts (view_count);
CREATE INDEX IF NOT EXISTS idx_posts_status ON posts (status);
CREATE INDEX IF NOT EXISTS idx_posts_is_pinned ON posts (is_pinned);
CREATE INDEX IF NOT EXISTS idx_posts_user_created ON posts (user_id, created_at);
CREATE INDEX IF NOT EXISTS idx_posts_community_created ON posts (community_id, created_at);

-- ========== 内容块表 ==========
CREATE TABLE IF NOT EXISTS content_blocks (
    id BIGSERIAL PRIMARY KEY,
    post_id BIGINT NOT NULL,
    type VARCHAR(20) NOT NULL,
    "order" INTEGER NOT NULL,
    content TEXT,
    url VARCHAR(1000),
    title VARCHAR(300),
    metadata JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_content_blocks_post FOREIGN KEY (post_id) REFERENCES posts (id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_post_order ON content_blocks (post_id, "order");
CREATE INDEX IF NOT EXISTS idx_content_blocks_type ON content_blocks (type, created_at);
CREATE INDEX IF NOT EXISTS idx_content_blocks_deleted_at ON content_blocks (deleted_at);

-- ========== 帖子标签关联表 ==========
CREATE TABLE IF NOT EXISTS post_tags (
    id BIGSERIAL PRIMARY KEY,
    post_id BIGINT NOT NULL,
    tag_id BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    CONSTRAINT fk_post_tags_post FOREIGN KEY (post_id) REFERENCES posts (id),
    CONSTRAINT fk_post_tags_tag FOREIGN KEY (tag_id) REFERENCES tags (id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_post_tags_unique ON post_tags (post_id, tag_id);
CREATE INDEX IF NOT EXISTS idx_post_tag_post ON post_tags (post_id);
CREATE INDEX IF NOT EXISTS idx_post_tag_tag ON post_tags (tag_id);

-- ========== 评论表 ==========
CREATE TABLE IF NOT EXISTS comments (
    id BIGSERIAL PRIMARY KEY,
    content VARCHAR(2000) NOT NULL,
    score INTEGER NOT NULL DEFAULT 0,
    depth INTEGER NOT NULL DEFAULT 0,
    upvotes INTEGER NOT NULL DEFAULT 0,
    downvotes INTEGER NOT NULL DEFAULT 0,
    children_count INTEGER NOT NULL DEFAULT 0,
    user_id BIGINT NOT NULL,
    post_id BIGINT NOT NULL,
    parent_id BIGINT,
    is_edited BOOLEAN NOT NULL DEFAULT false,
    is_deleted BOOLEAN NOT NULL DEFAULT false,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_comments_user FOREIGN KEY (user_id) REFERENCES users (id),
    CONSTRAINT fk_comments_post FOREIGN KEY (post_id) REFERENCES posts (id),
    CONSTRAINT fk_comments_parent FOREIGN KEY (parent_id) REFERENCES comments (id),
    CONSTRAINT chk_comments_depth CHECK (depth <= 10)
);

CREATE INDEX IF NOT EXISTS idx_comments_deleted_at ON comments (deleted_at);
CREATE INDEX IF NOT EXISTS idx_comments_score ON comments (score);
CREATE INDEX IF NOT EXISTS idx_comments_user_created ON comments (user_id, created_at);
CREATE INDEX IF NOT EXISTS idx_comments_post_created ON comments (post_id, created_at);
CREATE INDEX IF NOT EXISTS idx_comments_parent_id ON comments (parent_id);

-- ========== 投票表 ==========
CREATE TABLE IF NOT EXISTS votes (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    post_id BIGINT,
    comment_id BIGINT,
    is_upvote BOOLEAN NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_votes_user FOREIGN KEY (user_id) REFERENCES users (id),
    CONSTRAINT fk_votes_post FOREIGN KEY (post_id) REFERENCES posts (id),
    CONSTRAINT fk_votes_comment FOREIGN KEY (comment_id) REFERENCES comments (id),
    CONSTRAINT chk_votes_target CHECK (
        (post_id IS NOT NULL AND comment_id IS NULL)
        OR (post_id IS NULL AND comment_id IS NOT NULL)
    )
);

CREATE INDEX IF NOT EXISTS idx_votes_deleted_at ON votes (deleted_at);
CREATE INDEX IF NOT EXISTS idx_votes_user_post ON votes (user_id, post_id);
CREATE INDEX IF NOT EXISTS idx_votes_user_comment ON votes (user_id, comment_id);
CREATE INDEX IF NOT EXISTS idx_votes_post ON votes (post_id);
CREATE INDEX IF NOT EXISTS idx_votes_comment ON votes (comment_id);

-- ========== 关注表 ==========
CREATE TABLE IF NOT EXISTS follows (
    id BIGSERIAL PRIMARY KEY,
    follower_id BIGINT NOT NULL,
    following_id BIGINT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_follows_follower FOREIGN KEY (follower_id) REFERENCES users (id),
    CONSTRAINT fk_follows_following FOREIGN KEY (following_id) REFERENCES users (id)
);

-- ========== 社区订阅表 ==========
CREATE TABLE IF NOT EXISTS community_subscriptions (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    community_id BIGINT NOT NULL,
    notification_enabled BOOLEAN NOT NULL DEFAULT true,
    mute_until TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_community_subscriptions_user FOREIGN KEY (user_id) REFERENCES users (id),
    CONSTRAINT fk_community_subscriptions_community FOREIGN KEY (community_id) REFERENCES communities (id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_community_subscription
    ON community_subscriptions (user_id, community_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_community_subscriptions_deleted_at ON community_subscriptions (deleted_at);

-- ========== 私信表 ==========
CREATE TABLE IF NOT EXISTS messages (
    id BIGSERIAL PRIMARY KEY,
    subject VARCHAR(200),
    content TEXT NOT NULL,
    sender_id BIGINT NOT NULL,
    recipient_id BIGINT NOT NULL,
    is_read BOOLEAN NOT NULL DEFAULT false,
    read_at TIMESTAMPTZ,
    is_delivered BOOLEAN NOT NULL DEFAULT false,
    delivered_at TIMESTAMPTZ,
    is_revoked BOOLEAN NOT NULL DEFAULT false,
    revoked_at TIMESTAMPTZ,
    revoked_by BIGINT,
    revoke_reason VARCHAR(100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_messages_sender FOREIGN KEY (sender_id) REFERENCES users (id),
    CONSTRAINT fk_messages_recipient FOREIGN KEY (recipient_id) REFERENCES users (id)
);

CREATE INDEX IF NOT EXISTS idx_messages_deleted_at ON messages (deleted_at);
CREATE INDEX IF NOT EXISTS idx_messages_sender ON messages (sender_id);
CREATE INDEX IF NOT EXISTS idx_messages_recipient ON messages (recipient_id);
CREATE INDEX IF NOT EXISTS idx_messages_is_read ON messages (is_read);
CREATE INDEX IF NOT EXISTS idx_messages_created_at ON messages (created_at);

-- ========== 消息附件表 ==========
CREATE TABLE IF NOT EXISTS message_attachments (
    id BIGSERIAL PRIMARY KEY,
    message_id BIGINT NOT NULL,
    file_name VARCHAR(255) NOT NULL,
    file_size BIGINT NOT NULL,
    file_type VARCHAR(100) NOT NULL,
    file_url VARCHAR(500) NOT NULL,
    thumb_url VARCHAR(500),
    category VARCHAR(50),
    width INTEGER,
    height INTEGER,
    duration INTEGER,
    metadata TEXT,
    is_processed BOOLEAN NOT NULL DEFAULT false,
    process_status VARCHAR(20),
    is_scanned BOOLEAN NOT NULL DEFAULT false,
    is_safe BOOLEAN NOT NULL DEFAULT true,
    scan_result VARCHAR(100),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_message_attachments_message FOREIGN KEY (message_id) REFERENCES messages (id)
);

CREATE INDEX IF NOT EXISTS idx_message_attachments_deleted_at ON message_attachments (deleted_at);
CREATE INDEX IF NOT EXISTS idx_message_attachments_message
    ON message_attachments (message_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_message_attachments_category
    ON message_attachments (category, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_message_attachments_file_type
    ON message_attachments (file_type, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_message_attachments_size
    ON message_attachments (file_size DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_message_attachments_processed
    ON message_attachments (is_processed, process_status) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_message_attachments_safety
    ON message_attachments (is_scanned, is_safe) WHERE deleted_at IS NULL;

-- ========== 会话表 ==========
CREATE TABLE IF NOT EXISTS conversations (
    id BIGSERIAL PRIMARY KEY,
    user1_id BIGINT NOT NULL,
    user2_id BIGINT NOT NULL,
    last_message_content TEXT,
    last_message_time TIMESTAMPTZ,
    user1_unread_count INTEGER NOT NULL DEFAULT 0,
    user2_unread_count INTEGER NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_conversations_user1 FOREIGN KEY (user1_id) REFERENCES users (id),
    CONSTRAINT fk_conversations_user2 FOREIGN KEY (user2_id) REFERENCES users (id)
);

CREATE INDEX IF NOT EXISTS idx_conversations_deleted_at ON conversations (deleted_at);
CREATE UNIQUE INDEX IF NOT EXISTS idx_conversations_users_unique
    ON conversations (LEAST(user1_id, user2_id), GREATEST(user1_id, user2_id)) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_conversations_user1_time
    ON conversations (user1_id, last_message_time DESC NULLS LAST)
    WHERE deleted_at IS NULL AND is_active = true;
CREATE INDEX IF NOT EXISTS idx_conversations_user2_time
    ON conversations (user2_id, last_message_time DESC NULLS LAST)
    WHERE deleted_at IS NULL AND is_active = true;

-- ========== 刷新令牌表 ==========
CREATE TABLE IF NOT EXISTS refresh_tokens (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    token_hash VARCHAR(512) NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    is_revoked BOOLEAN NOT NULL DEFAULT false,
    use_count INTEGER NOT NULL DEFAULT 0,
    last_used_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_refresh_tokens_user FOREIGN KEY (user_id) REFERENCES users (id)
);

CREATE INDEX IF NOT EXISTS idx_refresh_tokens_user_id ON refresh_tokens (user_id);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_expires_at ON refresh_tokens (expires_at);
CREATE INDEX IF NOT EXISTS idx_refresh_tokens_is_revoked ON refresh_tokens (is_revoked);

-- ========== 通知表 ==========
CREATE TABLE IF NOT EXISTS notifications (
    id BIGSERIAL PRIMARY KEY,
    user_id BIGINT NOT NULL,
    type VARCHAR(20) NOT NULL,
    title VARCHAR(200) NOT NULL,
    content TEXT NOT NULL,
    metadata TEXT,
    related_post_id BIGINT,
    related_comment_id BIGINT,
    is_read BOOLEAN NOT NULL DEFAULT false,
    is_pushed BOOLEAN NOT NULL DEFAULT false,
    priority INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    read_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    CONSTRAINT fk_notifications_user FOREIGN KEY (user_id) REFERENCES users (id),
    CONSTRAINT fk_notifications_post FOREIGN KEY (related_post_id) REFERENCES posts (id),
    CONSTRAINT fk_notifications_comment FOREIGN KEY (related_comment_id) REFERENCES comments (id)
);

CREATE INDEX IF NOT EXISTS idx_notifications_deleted_at ON notifications (deleted_at);
CREATE INDEX IF NOT EXISTS idx_notifications_user_id ON notifications (user_id);
CREATE INDEX IF NOT EXISTS idx_notifications_type ON notifications (type);
CREATE INDEX IF NOT EXISTS idx_notifications_is_read ON notifications (is_read);
CREATE INDEX IF NOT EXISTS idx_notifications_is_pushed ON notifications (is_pushed);
CREATE INDEX IF NOT EXISTS idx_notifications_priority ON notifications (priority);
CREATE INDEX IF NOT EXISTS idx_notifications_created_at ON notifications (created_at);

-- ========== 收藏帖子表 ==========
CREATE TABLE IF NOT EXISTS saved_posts (
    user_id BIGINT NOT NULL,
    post_id BIGINT NOT NULL,
    PRIMARY KEY (user_id, post_id),
    CONSTRAINT fk_saved_posts_user FOREIGN KEY (user_id) REFERENCES users (id),
    CONSTRAINT fk_saved_posts_post FOREIGN KEY (post_id) REFERENCES posts (id)
);

-- ========== 高级性能索引 ==========
CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_user_post_vote
    ON votes (user_id, post_id) WHERE post_id IS NOT NULL AND deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_user_comment_vote
    ON votes (user_id, comment_id) WHERE comment_id IS NOT NULL AND deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_posts_hot_score
    ON posts (score DESC, view_count DESC, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_posts_community_active
    ON posts (community_id, last_comment_at DESC NULLS LAST, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_comments_post_score
    ON comments (post_id, score DESC, created_at ASC) WHERE deleted_at IS NULL AND is_deleted = false;
CREATE INDEX IF NOT EXISTS idx_users_karma_active
    ON users (karma DESC, last_active_at DESC NULLS LAST) WHERE deleted_at IS NULL AND is_banned = false;
CREATE INDEX IF NOT EXISTS idx_messages_conversation
    ON messages (LEAST(sender_id, recipient_id), GREATEST(sender_id, recipient_id), created_at DESC)
    WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_follow_relationship
    ON follows (follower_id, following_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_follows_follower
    ON follows (follower_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_follows_following
    ON follows (following_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_community_subscription
    ON community_subscriptions (user_id, community_id) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_community_subscriptions_user
    ON community_subscriptions (user_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_community_subscriptions_community
    ON community_subscriptions (community_id, created_at DESC) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_community_subscriptions_notification
    ON community_subscriptions (community_id, notification_enabled, mute_until) WHERE deleted_at IS NULL;
CREATE UNIQUE INDEX IF NOT EXISTS idx_tags_name_unique
    ON tags (name) WHERE deleted_at IS NULL;
CREATE INDEX IF NOT EXISTS idx_tags_usage_count
    ON tags (usage_count DESC, created_at DESC) WHERE deleted_at IS NULL;
