package services

import (
	"context"

	"greendit-server/internal/adapters/repository"
	appcomment "greendit-server/internal/app/comment"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/queue"
	"greendit-server/internal/ports"

	"gorm.io/gorm"
)

// NewCommentService 创建新的评论服务实例（应用层实现）
func NewCommentService(db *gorm.DB, cacheService cache.CacheService, notificationRepo ports.NotificationRepository, queueService queue.QueueService, botMentionHandler func(ctx context.Context, commentID uint)) appcomment.Service {
	repo := repository.NewCommentRepository(db, cacheService, notificationRepo, queueService, botMentionHandler)
	return appcomment.NewService(repo)
}
