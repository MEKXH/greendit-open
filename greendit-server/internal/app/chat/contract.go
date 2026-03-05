// Package chat 提供客服聊天的应用层服务
package chat

import (
	"context"

	"greendit-server/internal/models"
)

// Service 定义客服聊天模块的应用层接口
type Service interface {
	// Reply 根据用户消息和对话历史生成 AI 回复
	// history 按时间正序排列，每条包含 role("user"/"assistant") 和 内容
	Reply(ctx context.Context, userID uint, message string, history []HistoryMessage) (string, error)
	// EnsureBotUser 启动时确保客服 bot 用户存在
	EnsureBotUser(ctx context.Context) error
	// GetBotUser 获取客服 bot 用户信息
	GetBotUser(ctx context.Context) (*models.User, error)
}

// HistoryMessage 对话历史中的单条消息
type HistoryMessage struct {
	Role    string // "user" 或 "assistant"
	Content string
}
