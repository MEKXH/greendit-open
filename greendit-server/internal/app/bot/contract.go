// Package bot 提供评论区 AI 聊天机器人的应用层服务
package bot

import (
	"context"

	"greendit-server/internal/models"
)

// Service 定义机器人模块的应用层接口
type Service interface {
	// ProcessMention 处理评论中的 @bot 提及，生成并发布 AI 回复
	ProcessMention(ctx context.Context, commentID uint) error
	// GetBotUser 获取 bot 用户信息
	GetBotUser(ctx context.Context) (*models.User, error)
	// EnsureBotUser 启动时确保 bot 用户存在
	EnsureBotUser(ctx context.Context) error
}
