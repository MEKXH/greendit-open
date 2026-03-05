package services

import (
	"greendit-server/internal/ai"
	appchat "greendit-server/internal/app/chat"

	"gorm.io/gorm"
)

// NewChatService 创建客服聊天服务实例
func NewChatService(provider ai.Provider, soul *ai.Soul, cfg *ai.Config, db *gorm.DB, botUsername string) appchat.Service {
	return appchat.NewService(provider, soul, cfg, db, botUsername)
}
