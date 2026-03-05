package services

import (
	"greendit-server/internal/adapters/repository"
	appvote "greendit-server/internal/app/vote"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/ports"

	"gorm.io/gorm"
)

// NewVoteService 创建新的投票服务实例（应用层实现）
func NewVoteService(db *gorm.DB, cacheService cache.CacheService, notificationRepo ports.NotificationRepository) appvote.Service {
	repo := repository.NewVoteRepository(db, cacheService, notificationRepo)
	return appvote.NewService(repo)
}
