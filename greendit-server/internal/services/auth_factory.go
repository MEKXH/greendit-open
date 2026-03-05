package services

import (
	"greendit-server/internal/adapters/repository"
	appauth "greendit-server/internal/app/auth"
	"greendit-server/internal/infra/cache"

	"gorm.io/gorm"
)

// NewAuthService 创建新的认证服务实例（应用层实现）
func NewAuthService(db *gorm.DB, cacheService cache.CacheService) appauth.Service {
	repo := repository.NewAuthRepository(db, cacheService)
	userRepo := repository.NewUserRepository(db, cacheService, nil) // 此处为Auth用，暂不注入上传服务
	communityRepo := repository.NewCommunityRepository(db, cacheService)
	return appauth.NewService(repo, userRepo, communityRepo)
}
