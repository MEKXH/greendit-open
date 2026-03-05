package services

import (
	"greendit-server/internal/adapters/repository"
	apppost "greendit-server/internal/app/post"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/queue"
	"greendit-server/internal/ports"

	"gorm.io/gorm"
)

// NewPostService 创建新的帖子服务实例（应用层实现）
func NewPostService(db *gorm.DB, cacheService cache.CacheService, queueService queue.QueueService, tagRepo ports.TagRepository) apppost.Service {
	repo := repository.NewPostRepository(db, cacheService)
	return apppost.NewService(repo, tagRepo, queueService)
}
