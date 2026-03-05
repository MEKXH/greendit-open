// Package config 提供应用程序配置管理功能
// 负责从环境变量和.env文件加载配置信息，并提供默认值
package config

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"log"     // 日志包
	"strings" // 字符串处理包

	"github.com/spf13/viper" // 配置管理库
)

// Config 应用程序主配置结构体
// 包含数据库、服务器、JWT、CORS和日志的所有配置信息
type Config struct {
	Database  DatabaseConfig  // 数据库配置
	Server    ServerConfig    // 服务器配置
	RateLimit RateLimitConfig // 限流配置
	JWT       JWTConfig       // JWT认证配置
	COS       COSConfig       // 腾讯云COS配置
	CORS      CORSConfig      // CORS跨域配置
	Log       LogConfig       // 日志配置
	Redis     RedisConfig     // Redis缓存配置
	RabbitMQ  RabbitMQConfig  // RabbitMQ消息队列配置
	Bot       BotConfig       // AI聊天机器人配置
}

// BotConfig AI聊天机器人配置结构体
type BotConfig struct {
	Enabled         bool    // 是否启用机器人功能
	Provider        string  // AI提供商（openai/claude/deepseek）
	APIKey          string  // AI API密钥
	Model           string  // AI模型名称
	BaseURL         string  // 自定义API端点（可选）
	MaxTokens       int     // 最大生成token数
	Temperature     float64 // 温度参数（0-2）
	SystemPrompt    string  // 系统提示词
	BotUsername     string  // 机器人用户名
	ChatBotUsername string  // 客服机器人用户名
}

// DatabaseConfig 数据库配置结构体
// 包含连接PostgreSQL数据库所需的所有参数
type DatabaseConfig struct {
	Host            string // 数据库主机地址
	Port            int    // 数据库端口号
	User            string // 数据库用户名
	Password        string // 数据库密码
	DBName          string // 数据库名称
	SSLMode         string // SSL连接模式（disable/require/verify-ca/verify-full）
	MaxOpenConns    int    // 最大打开连接数
	MaxIdleConns    int    // 最大空闲连接数
	ConnMaxLifetime int    // 连接最大生命周期（秒）
	ConnMaxIdleTime int    // 连接最大空闲时间（秒）
}

// ServerConfig 服务器配置结构体
// 包含HTTP服务器运行所需的配置参数
type ServerConfig struct {
	Host             string // 服务器监听主机地址
	Port             string // 服务器监听端口
	Mode             string // Gin框架运行模式（debug/release/test）
	ReadTimeout      int    // 读取超时时间（秒）
	WriteTimeout     int    // 写入超时时间（秒）
	IdleTimeout      int    // 空闲超时时间（秒）
	RateLimitEnabled bool   // 是否启用限流
}

// RateLimitConfig 限流配置结构体
type RateLimitConfig struct {
	APIPerMinute                 int    // API 每分钟限流阈值
	AuthPerMinute                int    // 认证接口每分钟限流阈值
	WritePerMinute               int    // 写操作每分钟限流阈值
	UploadPerMinute              int    // 上传接口每分钟限流阈值
	ReadPerMinute                int    // 读操作每分钟限流阈值
	NotificationPerMinute        int    // 通知接口每分钟限流阈值
	MessageSendPerMinute         int    // 私信发送每分钟限流阈值
	MessageFailOpenWindowSeconds int    // 私信限流 fail-open 统计窗口（秒）
	MessageFailOpenThreshold     int    // 私信限流 fail-open 升级 fail-close 阈值
	MessageFailOpenWarnEveryN    int    // 私信限流降级日志采样步长
	MessageFailCloseHint         string // 私信限流 fail-close 提示文案
}

// JWTConfig JWT认证配置结构体
// 包含JWT token生成和验证所需的配置
type JWTConfig struct {
	Secret                 string // JWT签名密钥，用于token的生成和验证
	AccessTokenExpireHours int    // Access Token过期时间（小时）
	RefreshTokenExpireDays int    // Refresh Token过期时间（天）
	AllowWSQueryToken      bool   // 是否允许WebSocket通过query参数传token（兼容开关）
}

// COSConfig 腾讯云COS配置结构体
// 包含COS对象存储服务所需的配置信息
type COSConfig struct {
	SecretID  string // 腾讯云SecretID
	SecretKey string // 腾讯云SecretKey
	Region    string // COS存储桶所在地域
	Bucket    string // COS存储桶名称
	Domain    string // COS访问域名（可选，用于生成文件访问URL）
}

// CORSConfig CORS跨域配置结构体
// 包含CORS跨域资源共享所需的配置信息
type CORSConfig struct {
	AllowOrigins []string // 允许访问API的前端域名列表
}

// LogConfig 日志配置结构体
// 包含日志系统所需的配置信息
type LogConfig struct {
	Level       string // 日志级别: debug, info, warn, error, dpanic, panic, fatal
	Format      string // 日志格式: json, console
	Output      string // 输出目标: stdout, stderr, file
	FilePath    string // 文件输出路径
	Development bool   // 是否为开发模式
	// 日志轮转配置
	MaxSize    int  // 单个日志文件最大大小(MB)，默认100MB
	MaxAge     int  // 日志文件保留天数，默认30天
	MaxBackups int  // 最多保留的旧日志文件数量，默认10个
	Compress   bool // 是否压缩旧日志文件，默认true
}

// RedisConfig Redis缓存配置结构体
// 包含Redis连接和缓存策略的配置信息
type RedisConfig struct {
	Host            string // Redis服务器主机地址
	Port            int    // Redis服务器端口
	Password        string // Redis密码（可选）
	DB              int    // Redis数据库编号
	PoolSize        int    // 连接池大小
	MinIdleConns    int    // 最小空闲连接数
	MaxConnAge      int    // 连接最大存活时间（秒）
	Enabled         bool   // 是否启用缓存
	FlushOnStartup  bool   // 是否在启动时清空当前Redis DB（默认 false）
	DefaultTTL      int    // 默认缓存过期时间（秒）
	DialTimeout     int    // 连接超时时间（秒）
	ReadTimeout     int    // 读取超时时间（秒）
	WriteTimeout    int    // 写入超时时间（秒）
	PoolTimeout     int    // 连接池超时时间（秒）
	IdleTimeout     int    // 空闲连接超时时间（秒）
	MaxRetries      int    // 最大重试次数
	MinRetryBackoff int    // 最小重试延迟（毫秒）
	MaxRetryBackoff int    // 最大重试延迟（毫秒）
}

// RabbitMQConfig RabbitMQ消息队列配置结构体
// 包含RabbitMQ连接和队列管理的配置信息
type RabbitMQConfig struct {
	URL           string // RabbitMQ连接URL（amqp://user:pass@host:port/vhost）
	Host          string // RabbitMQ服务器主机地址
	Port          int    // RabbitMQ服务器端口
	Username      string // RabbitMQ用户名
	Password      string // RabbitMQ密码
	VHost         string // 虚拟主机
	Enabled       bool   // 是否启用消息队列
	Exchange      string // 默认交换机名称
	RoutingKey    string // 默认路由键
	Durable       bool   // 队列是否持久化
	AutoDelete    bool   // 队列是否自动删除
	Exclusive     bool   // 队列是否独占
	NoWait        bool   // 是否等待服务器确认
	MaxRetries    int    // 最大重试次数
	RetryDelay    int    // 重试延迟（秒）
	PrefetchCount int    // 预取消息数量
}

// Load 加载并返回应用程序配置
// 使用viper加载配置，支持.env文件、环境变量等多种配置源
// 返回：完整的应用程序配置实例
func Load() *Config {
	// 初始化viper配置
	initViper()

	// 检查JWT密钥是否设置
	jwtSecret := viper.GetString("JWT_SECRET")
	if jwtSecret == "" {
		// 如果是生产环境，强制要求设置JWT密钥
		if viper.GetString("GIN_MODE") == "release" {
			log.Fatal("FATAL: JWT_SECRET environment variable is not set. It is required for production.")
		} else {
			// 开发环境下，如果没有设置密钥，生成一个随机密钥
			// 注意：这会导致每次重启服务器时所有现有token失效
			randomBytes := make([]byte, 32)
			if _, err := rand.Read(randomBytes); err != nil {
				log.Fatal("Failed to generate random JWT secret")
			}
			jwtSecret = hex.EncodeToString(randomBytes)
			log.Println("WARNING: JWT_SECRET not set. Using generated random secret for development. Tokens will be invalid after restart.")
		}
	}

	// 构造并返回配置实例
	return &Config{
		// 数据库配置，直接使用原环境变量名
		Database: DatabaseConfig{
			Host:            viper.GetString("DB_HOST"),            // 数据库主机
			Port:            viper.GetInt("DB_PORT"),               // 数据库端口
			User:            viper.GetString("DB_USER"),            // 数据库用户
			Password:        viper.GetString("DB_PASSWORD"),        // 数据库密码
			DBName:          viper.GetString("DB_NAME"),            // 数据库名
			SSLMode:         viper.GetString("DB_SSL_MODE"),        // SSL模式
			MaxOpenConns:    viper.GetInt("DB_MAX_OPEN_CONNS"),     // 最大打开连接数
			MaxIdleConns:    viper.GetInt("DB_MAX_IDLE_CONNS"),     // 最大空闲连接数
			ConnMaxLifetime: viper.GetInt("DB_CONN_MAX_LIFETIME"),  // 连接最大生命周期
			ConnMaxIdleTime: viper.GetInt("DB_CONN_MAX_IDLE_TIME"), // 连接最大空闲时间
		},
		// 服务器配置
		Server: ServerConfig{
			Host:             viper.GetString("SERVER_HOST"),       // 服务器监听主机地址
			Port:             viper.GetString("SERVER_PORT"),       // 服务器端口
			Mode:             viper.GetString("GIN_MODE"),          // Gin运行模式
			ReadTimeout:      viper.GetInt("SERVER_READ_TIMEOUT"),  // 读取超时
			WriteTimeout:     viper.GetInt("SERVER_WRITE_TIMEOUT"), // 写入超时
			IdleTimeout:      viper.GetInt("SERVER_IDLE_TIMEOUT"),  // 空闲超时
			RateLimitEnabled: viper.GetBool("RATE_LIMIT_ENABLED"),  // 限流开关
		},
		RateLimit: RateLimitConfig{
			APIPerMinute:                 viper.GetInt("RATE_LIMIT_API_PER_MINUTE"),
			AuthPerMinute:                viper.GetInt("RATE_LIMIT_AUTH_PER_MINUTE"),
			WritePerMinute:               viper.GetInt("RATE_LIMIT_WRITE_PER_MINUTE"),
			UploadPerMinute:              viper.GetInt("RATE_LIMIT_UPLOAD_PER_MINUTE"),
			ReadPerMinute:                viper.GetInt("RATE_LIMIT_READ_PER_MINUTE"),
			NotificationPerMinute:        viper.GetInt("RATE_LIMIT_NOTIFICATION_PER_MINUTE"),
			MessageSendPerMinute:         viper.GetInt("RATE_LIMIT_MESSAGE_SEND_PER_MINUTE"),
			MessageFailOpenWindowSeconds: viper.GetInt("RATE_LIMIT_MESSAGE_FAIL_OPEN_WINDOW_SECONDS"),
			MessageFailOpenThreshold:     viper.GetInt("RATE_LIMIT_MESSAGE_FAIL_OPEN_THRESHOLD"),
			MessageFailOpenWarnEveryN:    viper.GetInt("RATE_LIMIT_MESSAGE_FAIL_OPEN_WARN_EVERY_N"),
			MessageFailCloseHint:         viper.GetString("RATE_LIMIT_MESSAGE_FAIL_CLOSE_HINT"),
		},
		// JWT配置
		JWT: JWTConfig{
			Secret:                 jwtSecret,                               // JWT密钥
			AccessTokenExpireHours: viper.GetInt("JWT_ACCESS_EXPIRE_HOURS"), // Access Token过期时间
			RefreshTokenExpireDays: viper.GetInt("JWT_REFRESH_EXPIRE_DAYS"), // Refresh Token过期时间
			AllowWSQueryToken:      viper.GetBool("JWT_ALLOW_WS_QUERY_TOKEN"),
		},
		// 腾讯云COS配置
		COS: COSConfig{
			SecretID:  viper.GetString("COS_SECRET_ID"),  // COS SecretID
			SecretKey: viper.GetString("COS_SECRET_KEY"), // COS SecretKey
			Region:    viper.GetString("COS_REGION"),     // COS地域
			Bucket:    viper.GetString("COS_BUCKET"),     // COS存储桶名称
			Domain:    viper.GetString("COS_DOMAIN"),     // COS访问域名
		},
		// CORS跨域配置
		CORS: CORSConfig{
			AllowOrigins: parseOrigins(viper.GetString("CORS_ORIGINS")),
		},
		// 日志配置
		Log: LogConfig{
			Level:       viper.GetString("LOG_LEVEL"),     // 日志级别
			Format:      viper.GetString("LOG_FORMAT"),    // 日志格式
			Output:      viper.GetString("LOG_OUTPUT"),    // 日志输出
			FilePath:    viper.GetString("LOG_FILE_PATH"), // 日志文件路径
			Development: viper.GetBool("LOG_DEVELOPMENT"), // 开发模式
			MaxSize:     viper.GetInt("LOG_MAX_SIZE"),     // 最大文件大小
			MaxAge:      viper.GetInt("LOG_MAX_AGE"),      // 文件保留天数
			MaxBackups:  viper.GetInt("LOG_MAX_BACKUPS"),  // 最大备份数量
			Compress:    viper.GetBool("LOG_COMPRESS"),    // 是否压缩
		},
		// Redis缓存配置
		Redis: RedisConfig{
			Host:            viper.GetString("REDIS_HOST"),           // Redis主机
			Port:            viper.GetInt("REDIS_PORT"),              // Redis端口
			Password:        viper.GetString("REDIS_PASSWORD"),       // Redis密码
			DB:              viper.GetInt("REDIS_DB"),                // Redis数据库
			PoolSize:        viper.GetInt("REDIS_POOL_SIZE"),         // 连接池大小
			MinIdleConns:    viper.GetInt("REDIS_MIN_IDLE_CONNS"),    // 最小空闲连接
			MaxConnAge:      viper.GetInt("REDIS_MAX_CONN_AGE"),      // 最大连接年龄
			Enabled:         viper.GetBool("REDIS_ENABLED"),          // 是否启用缓存
			FlushOnStartup:  viper.GetBool("REDIS_FLUSH_ON_STARTUP"), // 启动时是否清空当前Redis DB
			DefaultTTL:      viper.GetInt("REDIS_DEFAULT_TTL"),       // 默认TTL
			DialTimeout:     viper.GetInt("REDIS_DIAL_TIMEOUT"),      // 连接超时
			ReadTimeout:     viper.GetInt("REDIS_READ_TIMEOUT"),      // 读取超时
			WriteTimeout:    viper.GetInt("REDIS_WRITE_TIMEOUT"),     // 写入超时
			PoolTimeout:     viper.GetInt("REDIS_POOL_TIMEOUT"),      // 连接池超时
			IdleTimeout:     viper.GetInt("REDIS_IDLE_TIMEOUT"),      // 空闲连接超时
			MaxRetries:      viper.GetInt("REDIS_MAX_RETRIES"),       // 最大重试次数
			MinRetryBackoff: viper.GetInt("REDIS_MIN_RETRY_BACKOFF"), // 最小重试延迟
			MaxRetryBackoff: viper.GetInt("REDIS_MAX_RETRY_BACKOFF"), // 最大重试延迟
		},
		// RabbitMQMessage队列配置
		RabbitMQ: RabbitMQConfig{
			URL:           viper.GetString("RABBITMQ_URL"),         // RabbitMQ连接URL
			Host:          viper.GetString("RABBITMQ_HOST"),        // RabbitMQ主机
			Port:          viper.GetInt("RABBITMQ_PORT"),           // RabbitMQ端口
			Username:      viper.GetString("RABBITMQ_USERNAME"),    // RabbitMQ用户名
			Password:      viper.GetString("RABBITMQ_PASSWORD"),    // RabbitMQ密码
			VHost:         viper.GetString("RABBITMQ_VHOST"),       // 虚拟主机
			Enabled:       viper.GetBool("RABBITMQ_ENABLED"),       // 是否启用消息队列
			Exchange:      viper.GetString("RABBITMQ_EXCHANGE"),    // 默认交换机
			RoutingKey:    viper.GetString("RABBITMQ_ROUTING_KEY"), // 默认路由键
			Durable:       viper.GetBool("RABBITMQ_DURABLE"),       // 队列持久化
			AutoDelete:    viper.GetBool("RABBITMQ_AUTO_DELETE"),   // 自动删除
			Exclusive:     viper.GetBool("RABBITMQ_EXCLUSIVE"),     // 独占队列
			NoWait:        viper.GetBool("RABBITMQ_NO_WAIT"),       // 等待确认
			MaxRetries:    viper.GetInt("RABBITMQ_MAX_RETRIES"),    // 最大重试
			RetryDelay:    viper.GetInt("RABBITMQ_RETRY_DELAY"),    // 重试延迟
			PrefetchCount: viper.GetInt("RABBITMQ_PREFETCH_COUNT"), // 预取数量
		},
		// AI聊天机器人配置
		Bot: BotConfig{
			Enabled:         viper.GetBool("BOT_ENABLED"),
			Provider:        viper.GetString("BOT_PROVIDER"),
			APIKey:          viper.GetString("BOT_API_KEY"),
			Model:           viper.GetString("BOT_MODEL"),
			BaseURL:         viper.GetString("BOT_BASE_URL"),
			MaxTokens:       viper.GetInt("BOT_MAX_TOKENS"),
			Temperature:     viper.GetFloat64("BOT_TEMPERATURE"),
			SystemPrompt:    viper.GetString("BOT_SYSTEM_PROMPT"),
			BotUsername:     viper.GetString("BOT_USERNAME"),
			ChatBotUsername: viper.GetString("CHAT_BOT_USERNAME"),
		},
	}
}

// Validate 验证配置的必需项
// 在启动时调用，确保关键配置已正确设置
// 返回累积的所有配置错误
func (c *Config) Validate() error {
	var errs []string

	// 验证数据库配置
	if c.Database.Host == "" {
		errs = append(errs, "DB_HOST is required")
	}
	if c.Database.DBName == "" {
		errs = append(errs, "DB_NAME is required")
	}
	if c.Database.User == "" {
		errs = append(errs, "DB_USER is required")
	}

	// 验证JWT配置
	if c.JWT.Secret == "" {
		errs = append(errs, "JWT_SECRET is required")
	}
	if len(c.JWT.Secret) < 32 {
		errs = append(errs, "JWT_SECRET must be at least 32 characters")
	}

	// 验证服务器配置
	if c.Server.Port == "" {
		errs = append(errs, "SERVER_PORT is required")
	}
	if len(c.CORS.AllowOrigins) == 0 {
		errs = append(errs, "CORS_ORIGINS is required")
	}

	// 验证Redis配置（如果启用）
	if c.Redis.Enabled {
		if c.Redis.Host == "" {
			errs = append(errs, "REDIS_HOST is required when Redis is enabled")
		}
	}

	// 验证RabbitMQ配置（如果启用）
	if c.RabbitMQ.Enabled {
		if c.RabbitMQ.URL == "" && c.RabbitMQ.Host == "" {
			errs = append(errs, "RABBITMQ_URL or RABBITMQ_HOST is required when RabbitMQ is enabled")
		}
	}

	// 验证COS配置（如果有任意一项设置，则验证完整性）
	if c.COS.SecretID != "" || c.COS.SecretKey != "" || c.COS.Bucket != "" {
		if c.COS.SecretID == "" {
			errs = append(errs, "COS_SECRET_ID is required when using COS")
		}
		if c.COS.SecretKey == "" {
			errs = append(errs, "COS_SECRET_KEY is required when using COS")
		}
		if c.COS.Bucket == "" {
			errs = append(errs, "COS_BUCKET is required when using COS")
		}
		if c.COS.Region == "" {
			errs = append(errs, "COS_REGION is required when using COS")
		}
	}

	// 验证Bot配置（如果启用）
	if c.Bot.Enabled {
		if c.Bot.APIKey == "" {
			errs = append(errs, "BOT_API_KEY is required when Bot is enabled")
		}
		if c.Bot.BotUsername == "" {
			errs = append(errs, "BOT_USERNAME is required when Bot is enabled")
		}
	}

	if len(errs) > 0 {
		return errors.New("configuration validation failed: " + strings.Join(errs, "; "))
	}

	return nil
}

// initViper 初始化viper配置管理
func initViper() {
	// 设置配置文件
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")

	// 启用自动环境变量读取
	viper.AutomaticEnv()

	// 设置默认值
	setDefaults()

	// 尝试读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		var configFileNotFoundError viper.ConfigFileNotFoundError
		if errors.As(err, &configFileNotFoundError) {
			log.Println("No .env file found, using environment variables")
		}
	}
}

// setDefaults 设置默认值
func setDefaults() {
	// 数据库默认值
	viper.SetDefault("DB_HOST", "localhost")
	viper.SetDefault("DB_PORT", 5432)
	viper.SetDefault("DB_USER", "postgres")
	viper.SetDefault("DB_PASSWORD", "")
	viper.SetDefault("DB_NAME", "greendit")
	viper.SetDefault("DB_SSL_MODE", "disable")
	viper.SetDefault("DB_MAX_OPEN_CONNS", 100)     // 最大打开连接数：100
	viper.SetDefault("DB_MAX_IDLE_CONNS", 25)      // 最大空闲连接数：25
	viper.SetDefault("DB_CONN_MAX_LIFETIME", 3600) // 连接最大生命周期：1小时
	viper.SetDefault("DB_CONN_MAX_IDLE_TIME", 300) // 连接最大空闲时间：5分钟

	// 服务器默认值
	viper.SetDefault("SERVER_HOST", "")
	viper.SetDefault("SERVER_PORT", "8080")
	viper.SetDefault("GIN_MODE", "debug")
	viper.SetDefault("SERVER_READ_TIMEOUT", 15)  // 读取超时：15秒
	viper.SetDefault("SERVER_WRITE_TIMEOUT", 15) // 写入超时：15秒
	viper.SetDefault("SERVER_IDLE_TIMEOUT", 60)  // 空闲超时：60秒
	viper.SetDefault("RATE_LIMIT_ENABLED", true)
	viper.SetDefault("RATE_LIMIT_API_PER_MINUTE", 300)
	viper.SetDefault("RATE_LIMIT_AUTH_PER_MINUTE", 10)
	viper.SetDefault("RATE_LIMIT_WRITE_PER_MINUTE", 60)
	viper.SetDefault("RATE_LIMIT_UPLOAD_PER_MINUTE", 10)
	viper.SetDefault("RATE_LIMIT_READ_PER_MINUTE", 600)
	viper.SetDefault("RATE_LIMIT_NOTIFICATION_PER_MINUTE", 100)
	viper.SetDefault("RATE_LIMIT_MESSAGE_SEND_PER_MINUTE", 30)
	viper.SetDefault("RATE_LIMIT_MESSAGE_FAIL_OPEN_WINDOW_SECONDS", 60)
	viper.SetDefault("RATE_LIMIT_MESSAGE_FAIL_OPEN_THRESHOLD", 20)
	viper.SetDefault("RATE_LIMIT_MESSAGE_FAIL_OPEN_WARN_EVERY_N", 5)
	viper.SetDefault("RATE_LIMIT_MESSAGE_FAIL_CLOSE_HINT", "限流服务暂不可用，请稍后再试")

	// JWT默认值 - 移除了硬编码的 "your-secret-key"
	// viper.SetDefault("JWT_SECRET", "your-secret-key")
	viper.SetDefault("JWT_ACCESS_EXPIRE_HOURS", 1) // Access Token 1小时过期
	viper.SetDefault("JWT_REFRESH_EXPIRE_DAYS", 7) // Refresh Token 7天过期
	viper.SetDefault("JWT_ALLOW_WS_QUERY_TOKEN", true)

	// COS默认值
	viper.SetDefault("COS_SECRET_ID", "")
	viper.SetDefault("COS_SECRET_KEY", "")
	viper.SetDefault("COS_REGION", "ap-beijing")
	viper.SetDefault("COS_BUCKET", "")
	viper.SetDefault("COS_DOMAIN", "")

	// CORS默认值
	viper.SetDefault("CORS_ORIGINS", "http://localhost:3000,http://localhost:5173")

	// 日志默认值
	viper.SetDefault("LOG_LEVEL", "info")
	viper.SetDefault("LOG_FORMAT", "json")
	viper.SetDefault("LOG_OUTPUT", "file")
	viper.SetDefault("LOG_FILE_PATH", "logs/app.log")
	viper.SetDefault("LOG_DEVELOPMENT", false)
	viper.SetDefault("LOG_MAX_SIZE", 100)   // 100MB
	viper.SetDefault("LOG_MAX_AGE", 30)     // 30天
	viper.SetDefault("LOG_MAX_BACKUPS", 10) // 10个备份文件
	viper.SetDefault("LOG_COMPRESS", true)  // 压缩旧日志

	// Redis缓存默认值
	viper.SetDefault("REDIS_HOST", "localhost")
	viper.SetDefault("REDIS_PORT", 6379)
	viper.SetDefault("REDIS_PASSWORD", "")
	viper.SetDefault("REDIS_DB", 0)
	viper.SetDefault("REDIS_POOL_SIZE", 50)      // 连接池大小：50
	viper.SetDefault("REDIS_MIN_IDLE_CONNS", 15) // 最小空闲连接：15
	viper.SetDefault("REDIS_MAX_CONN_AGE", 600)  // 最大连接年龄：10分钟
	viper.SetDefault("REDIS_ENABLED", false)
	viper.SetDefault("REDIS_FLUSH_ON_STARTUP", false)
	viper.SetDefault("REDIS_DEFAULT_TTL", 3600)      // 1小时
	viper.SetDefault("REDIS_DIAL_TIMEOUT", 5)        // 5秒
	viper.SetDefault("REDIS_READ_TIMEOUT", 3)        // 3秒
	viper.SetDefault("REDIS_WRITE_TIMEOUT", 3)       // 3秒
	viper.SetDefault("REDIS_POOL_TIMEOUT", 4)        // 4秒
	viper.SetDefault("REDIS_IDLE_TIMEOUT", 300)      // 5分钟
	viper.SetDefault("REDIS_MAX_RETRIES", 3)         // 3次重试
	viper.SetDefault("REDIS_MIN_RETRY_BACKOFF", 8)   // 8毫秒
	viper.SetDefault("REDIS_MAX_RETRY_BACKOFF", 512) // 512毫秒

	// RabbitMQMessage队列默认值
	viper.SetDefault("RABBITMQ_URL", "")                       // 优先使用URL连接
	viper.SetDefault("RABBITMQ_HOST", "localhost")             // RabbitMQ主机
	viper.SetDefault("RABBITMQ_PORT", 5672)                    // RabbitMQ端口
	viper.SetDefault("RABBITMQ_USERNAME", "guest")             // RabbitMQ用户名
	viper.SetDefault("RABBITMQ_PASSWORD", "guest")             // RabbitMQ密码
	viper.SetDefault("RABBITMQ_VHOST", "/")                    // 虚拟主机
	viper.SetDefault("RABBITMQ_ENABLED", false)                // 默认不启用
	viper.SetDefault("RABBITMQ_EXCHANGE", "greendit.messages") // 默认交换机
	viper.SetDefault("RABBITMQ_ROUTING_KEY", "messages")       // 默认路由键
	viper.SetDefault("RABBITMQ_DURABLE", true)                 // 队列持久化
	viper.SetDefault("RABBITMQ_AUTO_DELETE", false)            // 不自动删除
	viper.SetDefault("RABBITMQ_EXCLUSIVE", false)              // 非独占
	viper.SetDefault("RABBITMQ_NO_WAIT", false)                // 等待确认
	viper.SetDefault("RABBITMQ_MAX_RETRIES", 3)                // 最大重试3次
	viper.SetDefault("RABBITMQ_RETRY_DELAY", 2)                // 重试延迟2秒
	viper.SetDefault("RABBITMQ_PREFETCH_COUNT", 20)            // 预取20条消息

	// AI聊天机器人默认值
	viper.SetDefault("BOT_ENABLED", false)
	viper.SetDefault("BOT_PROVIDER", "openai")
	viper.SetDefault("BOT_API_KEY", "")
	viper.SetDefault("BOT_MODEL", "gpt-4o-mini")
	viper.SetDefault("BOT_BASE_URL", "")
	viper.SetDefault("BOT_MAX_TOKENS", 2000)
	viper.SetDefault("BOT_TEMPERATURE", 0.7)
	viper.SetDefault("BOT_SYSTEM_PROMPT", "你是 Greendit 论坛的 AI 助手。请基于帖子内容和评论上下文，提供有帮助、友好且简洁的回复。使用与用户相同的语言进行回复。")
	viper.SetDefault("BOT_USERNAME", "GreenditBot")
	viper.SetDefault("CHAT_BOT_USERNAME", "丰川祥子")
}

// parseOrigins 解析并规范化 CORS Origins
// Rules：
// - 逗号分割
// - 去除空白
// - 去掉末尾 /
// - 过滤空值
func parseOrigins(raw string) []string {
	parts := strings.Split(raw, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		origin := strings.TrimSpace(part)
		origin = strings.TrimRight(origin, "/")
		if origin != "" {
			origins = append(origins, origin)
		}
	}
	return origins
}
