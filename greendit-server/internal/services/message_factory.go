package services

import (
	"greendit-server/internal/adapters/repository"
	appchat "greendit-server/internal/app/chat"
	appmessage "greendit-server/internal/app/message"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/config"
	"greendit-server/internal/ports"
	"time"

	"gorm.io/gorm"
)

// NewMessageService 创建新的消息服务实例（应用层实现）
func NewMessageService(db *gorm.DB, pushProvider ports.RealtimePushProvider, cacheService cache.CacheService, chatService appchat.Service, cfg *config.Config) appmessage.Service {
	validator := repository.NewMessageValidator()
	rateLimitOptions := repository.DefaultMessageRateLimitOptions()
	if cfg != nil {
		rateLimitOptions.Enabled = cfg.Server.RateLimitEnabled
		rateLimitOptions.MaxMessagesPerMinute = cfg.RateLimit.MessageSendPerMinute
		rateLimitOptions.FailOpenWindow = time.Duration(cfg.RateLimit.MessageFailOpenWindowSeconds) * time.Second
		rateLimitOptions.FailOpenThreshold = cfg.RateLimit.MessageFailOpenThreshold
		rateLimitOptions.FailOpenWarnEveryN = cfg.RateLimit.MessageFailOpenWarnEveryN
		rateLimitOptions.FailCloseErrorHints = cfg.RateLimit.MessageFailCloseHint
	}
	repo := repository.NewMessageRepository(db, pushProvider, cacheService, validator, rateLimitOptions)
	return appmessage.NewService(repo, pushProvider, cacheService, chatService)
}
