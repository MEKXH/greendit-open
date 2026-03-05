// Package main 是Greendit-Server的入口点
// 该文件负责启动HTTP服务器，初始化数据库连接，配置路由等
//
//	@title			Greendit API
//	@version		1.0
// @Description	A Reddit-like social platform API built with Go and Gin framework
//	@termsOfService	http://swagger.io/terms/
//
// @contact.Name	API Support
//	@contact.email	support@greendit.com
//
// @license.Name	MIT
//	@license.url	https://opensource.org/licenses/MIT
//
//	@BasePath	/api/v1
//
//	@securityDefinitions.apikey	BearerAuth
//	@in							header
// @Name						Authorization
// @Description				Type "Bearer" followed by a space and a JWT token.
//

package main

import (
	"context"   // 上下文包
	"fmt"       // 格式化输出包
	"net/http"  // HTTP包
	"os"        // 操作系统包
	"os/signal" // 信号处理包
	"syscall"   // 系统调用包
	"time"      // 时间处理包

	"greendit-server/internal/api"            // API路由包
	"greendit-server/internal/infra/cache"    // 缓存服务包
	"greendit-server/internal/infra/config"   // 配置管理包
	"greendit-server/internal/infra/database" // 数据库连接包
	"greendit-server/internal/infra/logger"   // 日志管理包

	"github.com/gin-gonic/gin" // Gin HTTP web框架

	_ "greendit-server/docs" // 导入生成的Swagger文档
)

var (
	// 以下变量可通过 go build -ldflags "-X main.version=... -X main.buildTime=... -X main.gitCommit=..." 注入
	version string
	// buildTime 用于保存运行时状态
	buildTime string
	// gitCommit 用于保存运行时状态
	gitCommit string
)

// clearCacheOnStartup 在服务器启动时清除缓存（默认关闭）
// 生产环境不建议清Empty Redis DB，可通过环境变量显式开启
func clearCacheOnStartup(cfg *config.Config) {
	// 如果Redis未启用，直接返回
	if !cfg.Redis.Enabled {
		logger.Info("Redis缓存未启用，跳过缓存清除")
		return
	}

	// 默认不清Empty缓存，避免影响其他实例/服务
	if !cfg.Redis.FlushOnStartup {
		logger.Info("启动清空Redis已禁用，如需开启请设置 REDIS_FLUSH_ON_STARTUP=true")
		return
	}

	logger.Info("正在清除启动时缓存...")

	// 创建Redis缓存实例
	cacheService, err := cache.NewRedisCache(&cfg.Redis)
	if err != nil {
		logger.Errorf("创建Redis缓存实例失败: %v", err)
		return
	}

	// 创建上下文，设置超时
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// 清除当前DB，避免影响其他库
	if err := cacheService.FlushDB(ctx); err != nil {
		logger.Errorf("清除缓存失败: %v", err)
		return
	}

	logger.Info("缓存清除成功！订阅状态等数据将重新从数据库获取")
}

// resolveBuildInfo 解析构建信息，当通过 ldflags 注入的变量为空时使用默认值
// 返回值依次为版本号、构建时间和 Git 提交哈希
func resolveBuildInfo() (string, string, string) {
	v := version
	bt := buildTime
	gc := gitCommit

	if v == "" {
		v = "dev"
	}
	if bt == "" {
		bt = "unknown"
	}
	if gc == "" {
		gc = "unknown"
	}

	return v, bt, gc
}

// main 主函数，程序执行入口
// 负责按顺序执行以下步骤：
// 1. 加载配置文件
// 2. 初始化日志系统
// 3. 设置Gin运行模式
// 4. 连接数据库
// 5. 清除缓存（确保订阅状态等数据准确性）
// 6. 设置API路由
// 7. 启动HTTP服务器
func main() {
	// 加载应用程序配置（从环境变量和.env文件）
	cfg := config.Load()

	// 验证配置（在生产环境中如果验证失败会终止启动）
	if err := cfg.Validate(); err != nil {
		// 在开发模式下只打印警告，生产模式下终止程序
		if cfg.Server.Mode == "release" {
			logger.Fatalf("Configuration validation failed: %v", err)
		} else {
			logger.Warnf("Configuration validation warning: %v", err)
		}
	}

	// 初始化日志系统
	loggerConfig := &logger.LogConfig{
		Level:       cfg.Log.Level,
		Format:      cfg.Log.Format,
		Output:      cfg.Log.Output,
		FilePath:    cfg.Log.FilePath,
		Development: cfg.Log.Development,
		MaxSize:     cfg.Log.MaxSize,
		MaxAge:      cfg.Log.MaxAge,
		MaxBackups:  cfg.Log.MaxBackups,
		Compress:    cfg.Log.Compress,
	}
	if err := logger.Init(loggerConfig); err != nil {
		logger.Fatalf("Failed to initialize logger: %v", err)
	}
	// 确保程序退出时正确关闭日志系统
	defer func() {
		if err := logger.Close(); err != nil {
			logger.Errorf("Failed to close logger: %v", err)
		}
	}()

	// 记录应用程序启动日志（构建信息支持 ldflags 注入）
	resolvedVersion, resolvedBuildTime, resolvedGitCommit := resolveBuildInfo()
	logger.LogApplicationStart(resolvedVersion, resolvedBuildTime, resolvedGitCommit)

	logger.LogStartup("logger", map[string]interface{}{
		"level":       cfg.Log.Level,
		"format":      cfg.Log.Format,
		"output":      cfg.Log.Output,
		"max_size":    cfg.Log.MaxSize,
		"max_age":     cfg.Log.MaxAge,
		"max_backups": cfg.Log.MaxBackups,
		"compress":    cfg.Log.Compress,
	})

	// 设置Gin框架的运行模式（debug/release/test）
	// 影响日志输出详细程度和性能
	gin.SetMode(cfg.Server.Mode)

	// 建立数据库连接
	db, err := database.Connect(&cfg.Database)
	if err != nil {
		// 数据库连接失败，程序无法继续运行
		logger.Fatalf("Failed to connect to database: %v", err)
	}

	// 注意：生产环境不应在服务启动时执行自动迁移
	// 请使用独立的迁移命令（例如：go run ./cmd/migrate up）

	// 清除缓存以确保订阅状态等数据的准确性
	clearCacheOnStartup(cfg)

	// 设置API路由，配置所有HTTP端点和中间件
	// 同时获取 serviceManager 与 wsManager 以便后续优雅关闭
	r, serviceManager, wsManager, err := api.SetupRoutes(db, cfg, resolvedVersion)
	if err != nil {
		logger.Fatalf("Failed to setup routes: %v", err)
	}

	// 准备服务器监听地址
	var addr string
	if cfg.Server.Host != "" {
		addr = fmt.Sprintf("%s:%s", cfg.Server.Host, cfg.Server.Port)
	} else {
		addr = fmt.Sprintf(":%s", cfg.Server.Port)
	}
	logger.Infof("Server starting on %s", addr)

	// 创建自定义HTTP服务器，配置超时参数
	srv := &http.Server{
		Addr:           addr,
		Handler:        r,
		ReadTimeout:    time.Duration(cfg.Server.ReadTimeout) * time.Second,  // 读取超时
		WriteTimeout:   time.Duration(cfg.Server.WriteTimeout) * time.Second, // 写入超时
		IdleTimeout:    time.Duration(cfg.Server.IdleTimeout) * time.Second,  // 空闲超时
		MaxHeaderBytes: 1 << 20,                                              // 最大请求头1MB
	}

	logger.Infof("HTTP Server configured with timeouts - Read: %ds, Write: %ds, Idle: %ds",
		cfg.Server.ReadTimeout, cfg.Server.WriteTimeout, cfg.Server.IdleTimeout)

	// 启动HTTP服务器（在单独的 goroutine 中）
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("Failed to start server: %v", err)
		}
	}()

	// 等待中断信号以优雅地关闭服务器（设置 5 秒的超时时间）
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit
	logger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// 关闭 HTTP 服务器
	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatalf("Server forced to shutdown: %v", err)
	}

	// 关闭业务服务（刷新投票缓冲区、关闭数据库连接等）
	if serviceManager != nil {
		serviceManager.Shutdown()
	}

	// 关闭WebSocket管理器
	if wsManager != nil {
		wsManager.Shutdown()
	}

	logger.Info("Server exiting")
}
