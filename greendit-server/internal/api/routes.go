// Package api 提供API路由设置功能
// 应用程序的API层，负责定义和组织所有的HTTP路由
package api

import (
	"fmt"
	"net/http"
	"strings"

	"greendit-server/internal/api/handlers" // 处理器包，包含各种HTTP请求处理函数
	"greendit-server/internal/infra/config" // 配置包，管理应用程序配置
	ws "greendit-server/internal/infra/websocket"
	"greendit-server/internal/middleware" // 中间件包，包含认证、CORS等中间件
	"greendit-server/internal/services"   // 服务层包，包含业务逻辑

	"greendit-server/docs" // Swagger文档包

	"github.com/gin-gonic/gin"                 // Gin HTTP web框架，用于构建RESTful API
	swaggerFiles "github.com/swaggo/files"     // Swagger静态文件
	ginSwagger "github.com/swaggo/gin-swagger" // Gin的Swagger中间件
	"gorm.io/gorm"                             // GORM ORM库，用于数据库操作
)

// SetupRoutes 配置并返回Gin路由引擎
// 参数：
//
//	db: GORM数据库连接实例，用于数据库操作
//	cfg: 配置实例，包含JWT密钥等配置信息
//
// 返回：配置好所有路由的Gin引擎实例、服务管理器实例、WebSocket管理器实例和错误信息
func SetupRoutes(db *gorm.DB, cfg *config.Config, version string) (*gin.Engine, services.ServiceManager, *ws.Manager, error) {
	// 创建Gin引擎，避免默认中间件重复
	r := gin.New()

	// 设置 Swagger Host，避免空 Host 导致客户端/网关场景下文档不完整
	docs.SwaggerInfo.Host = buildSwaggerHost(cfg)

	// 全局中间件配置
	r.Use(middleware.RequestID())
	r.Use(middleware.SecurityHeaders(cfg))
	r.Use(middleware.CORS(cfg))
	r.Use(middleware.LoggingMiddleware())
	r.Use(gin.Recovery())

	// 初始化WebSocket管理器
	wsManager := ws.NewManager()
	go wsManager.Run()

	// 初始化服务管理器
	serviceManager, infra, err := services.NewServiceManager(db, cfg, wsManager)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("初始化服务管理器失败: %w", err)
	}

	// 认证中间件
	authRequired := middleware.AuthRequiredWithCache(cfg, infra.Cache)
	optionalAuth := middleware.OptionalAuthWithCache(cfg, infra.Cache)

	// 初始化各模块处理器
	authService := serviceManager.AuthService()
	authHandler := handlers.NewAuthHandler(authService, cfg)

	userService := serviceManager.UserService()
	commentService := serviceManager.CommentService()
	communityService := serviceManager.CommunityService()
	userHandler := handlers.NewUserHandler(userService, commentService, communityService)

	postService := serviceManager.PostService()
	postHandler := handlers.NewPostHandler(postService)

	voteService := serviceManager.VoteService()
	commentHandler := handlers.NewCommentHandler(commentService, voteService)
	communityHandler := handlers.NewCommunityHandler(communityService, userService, voteService)

	tagService := serviceManager.TagService()
	tagHandler := handlers.NewTagHandler(tagService)

	voteHandler := handlers.NewVoteHandler(voteService)

	messageService := serviceManager.MessageService()
	messageHandler := handlers.NewMessageHandler(messageService, infra.Cache, wsManager, cfg)

	notificationService := serviceManager.NotificationService()
	notificationHandler := handlers.NewNotificationHandler(notificationService)

	uploadHandler := handlers.NewUploadHandler(serviceManager.UploadService())

	botHandler := handlers.NewBotHandler(serviceManager.BotService(), db)

	// API v1 路由组
	v1 := r.Group("/api/v1")
	{
		var writeRateLimiter gin.HandlerFunc
		var authRateLimiter gin.HandlerFunc
		var uploadRateLimiter gin.HandlerFunc

		if infra.RedisClient != nil {
			writeRateLimiter = middleware.WriteRateLimit(infra.RedisClient, cfg.RateLimit.WritePerMinute, cfg.Server.RateLimitEnabled)
			authRateLimiter = middleware.AuthRateLimit(infra.RedisClient, cfg.RateLimit.AuthPerMinute, cfg.Server.RateLimitEnabled)
			uploadRateLimiter = middleware.UploadRateLimit(infra.RedisClient, cfg.RateLimit.UploadPerMinute, cfg.Server.RateLimitEnabled)
		} else {
			writeRateLimiter = middleware.MemoryWriteRateLimit(cfg.RateLimit.WritePerMinute, cfg.Server.RateLimitEnabled)
			authRateLimiter = middleware.MemoryAuthRateLimit(cfg.RateLimit.AuthPerMinute, cfg.Server.RateLimitEnabled)
			uploadRateLimiter = middleware.MemoryUploadRateLimit(cfg.RateLimit.UploadPerMinute, cfg.Server.RateLimitEnabled)
		}

		// 注册上传路由（单独处理，不受2MB限制）
		RegisterUploadRoutes(v1, uploadHandler, authRequired, uploadRateLimiter)

		// 标准API路由组，应用2MB请求体限制
		standardAPI := v1.Group("")
		standardAPI.Use(middleware.BodySizeLimit(2 << 20)) // 2MB
		{
			RegisterAuthRoutes(standardAPI, authHandler, authRequired, authRateLimiter, cfg)
			RegisterUserRoutes(standardAPI, userHandler, authRequired, optionalAuth, writeRateLimiter)
			RegisterCommunityRoutes(standardAPI, communityHandler, userService, authRequired, optionalAuth, writeRateLimiter)
			RegisterPostRoutes(standardAPI, postHandler, commentHandler, tagHandler, voteHandler, authRequired, optionalAuth, writeRateLimiter)
			RegisterMessageRoutes(standardAPI, messageHandler, authRequired, writeRateLimiter)
			RegisterNotificationRoutes(standardAPI, notificationHandler, userService, authRequired, cfg.RateLimit.NotificationPerMinute, cfg.Server.RateLimitEnabled)
			RegisterTagRoutes(standardAPI, tagHandler, authRequired, writeRateLimiter)
			RegisterBotRoutes(standardAPI, botHandler, userService, authRequired, writeRateLimiter)
		}
	}

	// 设置版本号供健康检查使用
	infra.Version = version

	// 静态文件与系统路由
	RegisterStaticAndSystemRoutes(r, db, infra)

	return r, serviceManager, wsManager, nil
}

// RegisterStaticAndSystemRoutes 注册静态文件、Swagger及系统健康检查路由
func RegisterStaticAndSystemRoutes(r *gin.Engine, db *gorm.DB, infra services.RuntimeInfra) {
	// 静态文件服务
	r.Static("/static", "./web")

	// 主页路由
	r.GET("/", func(c *gin.Context) {
		c.File("./web/index.html")
	})

	// Swagger UI 重定向
	r.GET("/docs", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/swagger/index.html")
	})

	// Swagger API 文档
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler,
		ginSwagger.URL("/swagger/doc.json"),
		ginSwagger.DocExpansion("none"),
		ginSwagger.DeepLinking(true),
		ginSwagger.PersistAuthorization(true),
	))

	// 健康检查
	healthHandler := handlers.NewHealthHandler(db, infra.Cache, infra.Queue, infra.Version)
	r.GET("/health", healthHandler.HealthCheck)
	r.GET("/livez", healthHandler.SimpleLivenessCheck)
	r.GET("/readyz", healthHandler.SimpleReadinessCheck)
}

// buildSwaggerHost 构建Swagger主机
func buildSwaggerHost(cfg *config.Config) string {
	if cfg == nil {
		return "localhost:8080"
	}

	host := strings.TrimSpace(cfg.Server.Host)
	host = strings.TrimPrefix(host, "http://")
	host = strings.TrimPrefix(host, "https://")
	host = strings.TrimSuffix(host, "/")

	if host == "" || host == "0.0.0.0" || host == "::" {
		host = "localhost"
	}

	port := strings.TrimSpace(cfg.Server.Port)
	if port == "" {
		port = "8080"
	}

	if strings.Contains(host, ":") {
		// 已包含端口（或IPv6），则直接返回，避免重复拼接
		return host
	}

	return fmt.Sprintf("%s:%s", host, port)
}
