// Package models 提供数据模型定义和数据库迁移功能
// 包含应用程序的所有数据结构定义和数据库schema管理
package models

import (
	"greendit-server/internal/infra/logger" // 日志管理包

	"go.uber.org/zap"
	"gorm.io/gorm" // GORM ORM库
)

// AutoMigrate 执行数据库自动迁移
// 该函数会根据Go结构体定义自动创建和更新数据库表结构
// 这是GORM的自动迁移功能，它会：
// 1. 创建不存在的表
// 2. 添加缺失的字段
// 3. 创建缺失的索引
// 4. 不会删除未使用的字段（安全特性）
//
// 参数：
//
//	db: GORM数据库连接实例
//
// 返回：
//
//	error: 迁移过程中的错误，如果成功则返回nil
func AutoMigrate(db *gorm.DB) error {
	logger.Info("Starting database migrations")

	// 执行所有模型的自动迁移
	// 被依赖的模型应该先迁移
	err := db.AutoMigrate(
		&User{},                  // 用户表：其他表的外键依赖
		&Community{},             // 子论坛表：帖子的外键依赖
		&CommunityModerator{},    // 社区管理员表：依赖用户和社区
		&Tag{},                   // 标签表：帖子标签的外键依赖
		&Post{},                  // 帖子表：评论和内容块的外键依赖
		&PostTag{},               // 帖子标签关联表：依赖帖子和标签
		&ContentBlock{},          // 内容块表：依赖帖子
		&Comment{},               // 评论表：投票的外键依赖
		&Vote{},                  // 投票表：依赖用户、帖子、评论
		&Follow{},                // 关注表：依赖用户
		&CommunitySubscription{}, // 社区订阅表：依赖用户和社区
		&Message{},               // 私信表：依赖用户
		&MessageAttachment{},     // 消息附件表：依赖消息
		&Conversation{},          // 会话表：依赖用户和消息
		&RefreshToken{},          // 刷新令牌表：依赖用户
		&Notification{},          // 通知表：依赖用户、帖子、评论
		&BotInteraction{},        // Bot交互记录表：依赖用户、帖子、评论
	)

	if err != nil {
		// 迁移失败，记录错误并返回
		logger.LogError(err, "database_migration")
		return err
	}

	// 创建索引和约束（GORM AutoMigrate不支持的部分）
	logger.Info("Creating enterprise-grade indexes and constraints")
	if err := createAdvancedIndexes(db); err != nil {
		logger.LogError(err, "create_advanced_indexes")
		// 索引创建失败不中断迁移，但要记录警告
	}

	// 迁移成功
	logger.Info("Database migration completed successfully")
	return nil
}

// GetStringPtrValue 获取字符串指针的值，如果指针为nil则返回空字符串
// 参数：
//   - s: 字符串指针
//
// 返回：
//   - string: 指针指向的值，如果指针为nil则返回空字符串
func GetStringPtrValue(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// createAdvancedIndexes 创建索引和约束
// GORM AutoMigrate不支持部分约束和索引，需要手动创建
func createAdvancedIndexes(db *gorm.DB) error {
	// 用于存储SQL语句的切片
	indexes := []string{
		// Vote表的唯一约束（防止重复投票）
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_user_post_vote
		 ON votes (user_id, post_id) WHERE post_id IS NOT NULL AND deleted_at IS NULL`,

		`CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_user_comment_vote
		 ON votes (user_id, comment_id) WHERE comment_id IS NOT NULL AND deleted_at IS NULL`,

		// 性能索引
		`CREATE INDEX IF NOT EXISTS idx_posts_hot_score
		 ON posts (score DESC, view_count DESC, created_at DESC) WHERE deleted_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS idx_posts_community_active
		 ON posts (community_id, last_comment_at DESC NULLS LAST, created_at DESC) WHERE deleted_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS idx_comments_post_score
		 ON comments (post_id, score DESC, created_at ASC) WHERE deleted_at IS NULL AND is_deleted = false`,

		`CREATE INDEX IF NOT EXISTS idx_users_karma_active
		 ON users (karma DESC, last_active_at DESC NULLS LAST) WHERE deleted_at IS NULL AND is_banned = false`,

		`CREATE INDEX IF NOT EXISTS idx_messages_conversation
		 ON messages (LEAST(sender_id, recipient_id), GREATEST(sender_id, recipient_id), created_at DESC) WHERE deleted_at IS NULL`,

		// Message附件表索引
		`CREATE INDEX IF NOT EXISTS idx_message_attachments_message
		 ON message_attachments (message_id, created_at DESC) WHERE deleted_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS idx_message_attachments_category
		 ON message_attachments (category, created_at DESC) WHERE deleted_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS idx_message_attachments_file_type
		 ON message_attachments (file_type, created_at DESC) WHERE deleted_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS idx_message_attachments_size
		 ON message_attachments (file_size DESC) WHERE deleted_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS idx_message_attachments_processed
		 ON message_attachments (is_processed, process_status) WHERE deleted_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS idx_message_attachments_safety
		 ON message_attachments (is_scanned, is_safe) WHERE deleted_at IS NULL`,

		// 关注表索引
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_follow_relationship
		 ON follows (follower_id, following_id) WHERE deleted_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS idx_follows_follower
		 ON follows (follower_id, created_at DESC) WHERE deleted_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS idx_follows_following
		 ON follows (following_id, created_at DESC) WHERE deleted_at IS NULL`,

		// Community订阅表索引
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_unique_community_subscription
		 ON community_subscriptions (user_id, community_id) WHERE deleted_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS idx_community_subscriptions_user
		 ON community_subscriptions (user_id, created_at DESC) WHERE deleted_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS idx_community_subscriptions_community
		 ON community_subscriptions (community_id, created_at DESC) WHERE deleted_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS idx_community_subscriptions_notification
		 ON community_subscriptions (community_id, notification_enabled, mute_until) WHERE deleted_at IS NULL`,

		// Tag表索引
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_tags_name_unique
		 ON tags (name) WHERE deleted_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS idx_tags_usage_count
		 ON tags (usage_count DESC, created_at DESC) WHERE deleted_at IS NULL`,

		// PostTag关联表索引
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_post_tags_unique
		 ON post_tags (post_id, tag_id) WHERE deleted_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS idx_post_tags_tag
		 ON post_tags (tag_id, created_at DESC) WHERE deleted_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS idx_post_tags_post
		 ON post_tags (post_id, created_at DESC) WHERE deleted_at IS NULL`,

		// Conversation表索引
		`CREATE UNIQUE INDEX IF NOT EXISTS idx_conversations_users_unique
		 ON conversations (LEAST(user1_id, user2_id), GREATEST(user1_id, user2_id)) WHERE deleted_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS idx_conversations_user1_time
		 ON conversations (user1_id, last_message_time DESC NULLS LAST) WHERE deleted_at IS NULL AND is_active = true`,

		`CREATE INDEX IF NOT EXISTS idx_conversations_user2_time
		 ON conversations (user2_id, last_message_time DESC NULLS LAST) WHERE deleted_at IS NULL AND is_active = true`,

		// Bot交互表索引
		`CREATE INDEX IF NOT EXISTS idx_bot_interactions_status
		 ON bot_interactions (status, created_at DESC) WHERE deleted_at IS NULL`,

		`CREATE INDEX IF NOT EXISTS idx_bot_interactions_bot_user
		 ON bot_interactions (bot_user_id, created_at DESC) WHERE deleted_at IS NULL`,

		// UserBot部分索引
		`CREATE INDEX IF NOT EXISTS idx_users_is_bot
		 ON users (id) WHERE is_bot = true AND deleted_at IS NULL`,
	}

	// 执行所有索引创建语句
	for _, indexSQL := range indexes {
		if err := db.Exec(indexSQL).Error; err != nil {
			logger.LogError(err, "create_index", []zap.Field{
				zap.String("sql", indexSQL),
			}...)
			// 继续创建其他索引，不中断整个迁移过程
		}
	}

	return nil
}

// DropAdvancedIndexes 删除索引（用于测试或重置）
func DropAdvancedIndexes(db *gorm.DB) error {
	indexesToDrop := []string{
		"DROP INDEX IF EXISTS idx_unique_user_post_vote",
		"DROP INDEX IF EXISTS idx_unique_user_comment_vote",
		"DROP INDEX IF EXISTS idx_posts_hot_score",
		"DROP INDEX IF EXISTS idx_posts_community_active",
		"DROP INDEX IF EXISTS idx_comments_post_score",
		"DROP INDEX IF EXISTS idx_users_karma_active",
		"DROP INDEX IF EXISTS idx_messages_conversation",
	}

	for _, dropSQL := range indexesToDrop {
		if err := db.Exec(dropSQL).Error; err != nil {
			logger.LogError(err, "drop_index", []zap.Field{
				zap.String("sql", dropSQL),
			}...)
		}
	}

	return nil
}
