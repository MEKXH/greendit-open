// Package services 服务管理器实现
package services

import (
	"context"
	"sync"
	"time"

	"greendit-server/internal/adapters/repository"
	"greendit-server/internal/ai"
	appauth "greendit-server/internal/app/auth"
	appbot "greendit-server/internal/app/bot"
	appchat "greendit-server/internal/app/chat"
	appcomment "greendit-server/internal/app/comment"
	appcommunity "greendit-server/internal/app/community"
	appmessage "greendit-server/internal/app/message"
	appnotification "greendit-server/internal/app/notification"
	apppost "greendit-server/internal/app/post"
	apptag "greendit-server/internal/app/tag"
	appupload "greendit-server/internal/app/upload"
	appuser "greendit-server/internal/app/user"
	appvote "greendit-server/internal/app/vote"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/config"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/infra/queue"
	ws "greendit-server/internal/infra/websocket"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// RuntimeInfra 包含 API 层仍需使用的基础设施依赖
type RuntimeInfra struct {
	Cache       cache.CacheService
	Queue       queue.QueueService
	RedisClient *redis.Client
	Version     string // 应用版本号，由调用方设置（通过 ldflags 注入）
}

// serviceManager 服务管理器的具体实现
type serviceManager struct {
	authService         appauth.Service
	userService         appuser.Service
	postService         apppost.Service
	commentService      appcomment.Service
	communityService    appcommunity.Service
	tagService          apptag.Service
	voteService         appvote.Service
	messageService      appmessage.Service
	notificationService appnotification.Service
	uploadService       appupload.Service
	botService          appbot.Service
	chatService         appchat.Service
	cacheService        cache.CacheService
	queueService        queue.QueueService
	appCtx              context.Context
	appCancel           context.CancelFunc
	workerWg            sync.WaitGroup
}

// NewServiceManager 创建新的服务管理器实例
func NewServiceManager(db *gorm.DB, cfg *config.Config, wsManager *ws.Manager) (ServiceManager, RuntimeInfra, error) {
	// 初始化缓存服务
	cacheService, err := cache.NewRedisCache(&cfg.Redis)
	if err != nil {
		return nil, RuntimeInfra{}, err
	}
	if !cfg.Redis.Enabled {
		logger.Warn("Redis 已禁用，缓存功能不可用，系统将回退到纯数据库模式")
	}

	var redisClient *redis.Client
	if redisCache, ok := cacheService.(*cache.RedisCache); ok {
		redisClient = redisCache.GetClient()
	}

	// 优化：包装指标统计层，增强可观测性
	cacheService = cache.NewInstrumentedCache(cacheService)

	// 初始化上传服务
	uploadService, err := NewUploadService(&cfg.COS)
	if err != nil {
		return nil, RuntimeInfra{}, err
	}

	// 初始化队列服务
	var queueService queue.QueueService
	if cfg.RabbitMQ.Enabled {
		queueService = queue.NewQueueService(&cfg.RabbitMQ)
		if err := queueService.Connect(); err != nil {
			logger.LogError(err, "rabbitmq_connection_failed")
			// 不返回错误，允许系统在没有队列的情况下运行
			logger.Warn("RabbitMQ连接失败，系统将在没有消息队列的情况下运行")
			queueService = nil
		} else {
			logger.Info("RabbitMQ连接成功")
		}
	} else {
		logger.Info("RabbitMQ消息队列未启用")
	}

	// 初始化各模块仓库适配器
	tagRepo := repository.NewTagRepository(db)
	notificationRepo := repository.NewNotificationRepository(db, wsManager, cacheService)
	userRepo := repository.NewUserRepository(db, cacheService, uploadService)

	// 初始化 Bot Service（如果启用），需要在 commentService 之前完成
	var botService appbot.Service
	var chatService appchat.Service
	var botMentionHandler func(ctx context.Context, commentID uint)
	if cfg.Bot.Enabled {
		aiCfg := &ai.Config{
			Provider:    cfg.Bot.Provider,
			APIKey:      cfg.Bot.APIKey,
			Model:       cfg.Bot.Model,
			BaseURL:     cfg.Bot.BaseURL,
			MaxTokens:   cfg.Bot.MaxTokens,
			Temperature: cfg.Bot.Temperature,
		}
		aiProvider, err := ai.NewProvider(aiCfg)
		if err != nil {
			logger.Error("初始化 AI Provider 失败，Bot 功能已禁用", zap.Error(err))
		} else {
			bs := appbot.NewService(db, aiProvider, &cfg.Bot, notificationRepo)
			if err := bs.EnsureBotUser(context.Background()); err != nil {
				logger.Error("初始化 Bot 用户失败", zap.Error(err))
			} else {
				botService = bs
				botMentionHandler = func(ctx context.Context, commentID uint) {
					if err := bs.ProcessMention(ctx, commentID); err != nil {
						logger.Error("Bot 降级处理失败", zap.Uint("comment_id", commentID), zap.Error(err))
					}
				}
				logger.Info("Bot 服务初始化成功", zap.String("provider", cfg.Bot.Provider), zap.String("model", cfg.Bot.Model))
			}

			// 初始化客服聊天服务（复用同一 AI Provider）
			soul, err := ai.NewSoul("")
			if err != nil {
				logger.Warn("加载 SOUL 人格配置失败，客服聊天使用默认提示词", zap.Error(err))
				// 即使 SOUL 加载失败也创建服务，使用空 prompt 回退
				soul, _ = ai.NewSoulFromString("你是 Greendit 论坛的客服助手丰川祥子，请友好地回答用户问题。")
			}
			chatService = NewChatService(aiProvider, soul, aiCfg, db, cfg.Bot.ChatBotUsername)
			if err := chatService.EnsureBotUser(context.Background()); err != nil {
				logger.Error("初始化客服 Bot 用户失败", zap.Error(err))
			}
			logger.Info("客服聊天服务初始化成功")
		}
	}

	appCtx, appCancel := context.WithCancel(context.Background())
	m := &serviceManager{
		authService:         NewAuthService(db, cacheService),
		userService:         NewUserService(db, cacheService, uploadService),
		postService:         NewPostService(db, cacheService, queueService, tagRepo),
		commentService:      NewCommentService(db, cacheService, notificationRepo, queueService, botMentionHandler),
		communityService:    NewCommunityService(db, cacheService, userRepo),
		tagService:          apptag.NewService(tagRepo),
		voteService:         NewVoteService(db, cacheService, notificationRepo),
		messageService:      NewMessageService(db, wsManager, cacheService, chatService, cfg),
		notificationService: NewNotificationService(db, wsManager, cacheService),
		uploadService:       uploadService,
		cacheService:        cacheService,
		queueService:        queueService,
		botService:          botService,
		chatService:         chatService,
		appCtx:              appCtx,
		appCancel:           appCancel,
	}

	m.startWorkers(db, notificationRepo)

	infra := RuntimeInfra{
		Cache:       cacheService,
		Queue:       queueService,
		RedisClient: redisClient,
	}

	return m, infra, nil
}

// AuthService 获取认证服务实例
func (m *serviceManager) AuthService() appauth.Service {
	return m.authService
}

// UserService 获取用户服务实例
func (m *serviceManager) UserService() appuser.Service {
	return m.userService
}

// PostService 获取帖子服务实例
func (m *serviceManager) PostService() apppost.Service {
	return m.postService
}

// CommentService 获取评论服务实例
func (m *serviceManager) CommentService() appcomment.Service {
	return m.commentService
}

// CommunityService 获取社区服务实例
func (m *serviceManager) CommunityService() appcommunity.Service {
	return m.communityService
}

// TagService 获取标签服务实例
func (m *serviceManager) TagService() apptag.Service {
	return m.tagService
}

// VoteService 获取投票服务实例
func (m *serviceManager) VoteService() appvote.Service {
	return m.voteService
}

// MessageService 获取消息服务实例
func (m *serviceManager) MessageService() appmessage.Service {
	return m.messageService
}

// NotificationService 获取通知服务实例
func (m *serviceManager) NotificationService() appnotification.Service {
	return m.notificationService
}

// UploadService 获取上传服务实例
func (m *serviceManager) UploadService() appupload.Service {
	return m.uploadService
}

// BotService 获取机器人服务实例
func (m *serviceManager) BotService() appbot.Service {
	return m.botService
}

// ChatService 获取客服聊天服务实例
func (m *serviceManager) ChatService() appchat.Service {
	return m.chatService
}

// GetCurrentTime 获取当前时间
func (m *serviceManager) GetCurrentTime() time.Time {
	return time.Now()
}

// Shutdown 关闭所有服务，释放资源
func (m *serviceManager) Shutdown() {
	logger.Info("Shutting down services...")

	// 1. 先通知所有异步 Worker 停止并执行最终 flush
	if m.appCancel != nil {
		m.appCancel()
	}

	// 2. 等待 Worker 完成
	m.workerWg.Wait()
	logger.Debug("All workers have finished")

	// 3. 关闭投票服务（刷新缓冲区）
	if err := m.voteService.Shutdown(context.Background()); err != nil {
		logger.Error("Failed to shutdown vote service", zap.Error(err))
	}

	// 4. 关闭队列服务
	if m.queueService != nil {
		if err := m.queueService.Close(); err != nil {
			logger.Error("Failed to close queue service", zap.Error(err))
		}
	}

	// 5. 关闭缓存服务
	if m.cacheService != nil {
		if err := m.cacheService.Close(); err != nil {
			logger.Error("Failed to close cache service", zap.Error(err))
		}
	}

	logger.Info("Services shutdown complete")
}
