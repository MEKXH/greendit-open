package services

import (
	"greendit-server/internal/adapters/repository"
	appcommunity "greendit-server/internal/app/community"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/ports"

	"gorm.io/gorm"
)

// NewCommunityService 创建新的社区服务实例（应用层实现）
func NewCommunityService(db *gorm.DB, cacheService cache.CacheService, userRepo ports.UserRepository) appcommunity.Service {
	repo := repository.NewCommunityRepository(db, cacheService)
	return appcommunity.NewService(repo, userRepo)
}
