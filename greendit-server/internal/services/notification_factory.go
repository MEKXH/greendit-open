package services

import (
	"greendit-server/internal/adapters/repository"
	appnotification "greendit-server/internal/app/notification"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/ports"

	"gorm.io/gorm"
)

// NewNotificationService 创建新的通知服务实例（应用层实现）
func NewNotificationService(db *gorm.DB, pushProvider ports.RealtimePushProvider, cacheService cache.CacheService) appnotification.Service {
	repo := repository.NewNotificationRepository(db, pushProvider, cacheService)
	return appnotification.NewService(repo)
}
