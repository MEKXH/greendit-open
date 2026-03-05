// Package middleware 包含HTTP中间件功能
// 认证中间件负责验证JWT token并提供用户身份认证
package middleware

import (
	"net/http" // HTTP常量和函数
	"strings"  // 字符串处理包

	"greendit-server/internal/infra/auth"   // JWT认证包
	"greendit-server/internal/infra/cache"  // 缓存服务
	"greendit-server/internal/infra/config" // 配置管理包
	"greendit-server/internal/infra/logger" // 日志管理包

	"github.com/gin-gonic/gin" // Gin HTTP web框架
)

// AuthRequired 强制认证中间件
// 该中间件要求请求必须包含有效的JWT token，否则返回401错误
// 适用于需要User登录才能访问的API端点
// 参数：cfg - 应用程序配置（包含JWT密钥）
// 返回：Gin中间件函数
func AuthRequired(cfg *config.Config) gin.HandlerFunc {
	return AuthRequiredWithCache(cfg, nil)
}

// AuthRequiredWithCache 强制认证中间件（带黑名单校验）
// 允许注入缓存服务以避免重复创建连接
func AuthRequiredWithCache(cfg *config.Config, cacheSvc cache.CacheService) gin.HandlerFunc {
	// 如果未注入缓存服务且启用Redis，则尝试初始化（仅初始化一次）
	if cacheSvc == nil {
		cacheSvc = initAuthCache(cfg)
	}
	keyBuilder := cache.NewCacheKeyBuilder("greendit")
	return func(c *gin.Context) {
		// 从请求头获取Authorization字段
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			// 缺少Authorization头，返回401未授权错误
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Authorization header required"})
			c.Abort() // 终止请求处理链
			return
		}

		// 检查Bearer token格式（标准格式: "Bearer <token>"）
		bearerToken := strings.Split(authHeader, " ")
		if len(bearerToken) != 2 || bearerToken[0] != "Bearer" {
			// 授权格式不正确，返回401错误
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid authorization format"})
			c.Abort()
			return
		}

		// 提取JWT token并验证
		token := bearerToken[1]
		claims, err := auth.ValidateToken(token, []byte(cfg.JWT.Secret))
		if err != nil {
			// TokenInvalid（过期、签名错误等），返回401错误
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid token: " + err.Error()})
			c.Abort()
			return
		}

		// 检查token类型是否为access token（如果有token_type字段）
		if claims.TokenType != "" && claims.TokenType != "access" {
			// 不是access token，返回401错误
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Access token required"})
			c.Abort()
			return
		}

		// 黑名单校验（token已被撤销）
		if isTokenRevoked(c, cacheSvc, keyBuilder, token) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "Token has been revoked"})
			c.Abort()
			return
		}

		// 将User信息存储到上下文中，供后续处理器使用
		c.Set("user_id", claims.UserID)    // 存储用户ID
		c.Set("username", claims.Username) // 存储用户名
		c.Next()                           // 继续执行下一个处理器
	}
}

// OptionalAuth 可选认证中间件
// 该中间件尝试验证JWT token，但不会因为token缺失或无效而终止请求
// 如果token有效，会将User信息存储到上下文中；如果Invalid或缺失，请求继续进行
// 适用于既可以匿名访问又可以登录访问的API端点
// 参数：cfg - 应用程序配置（包含JWT密钥）
// 返回：Gin中间件函数
func OptionalAuth(cfg *config.Config) gin.HandlerFunc {
	return OptionalAuthWithCache(cfg, nil)
}

// OptionalAuthWithCache 可选认证中间件（带黑名单校验）
func OptionalAuthWithCache(cfg *config.Config, cacheSvc cache.CacheService) gin.HandlerFunc {
	if cacheSvc == nil {
		cacheSvc = initAuthCache(cfg)
	}
	keyBuilder := cache.NewCacheKeyBuilder("greendit")
	return func(c *gin.Context) {
		// 从请求头获取Authorization字段
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			// 没有授权头，作为匿名User继续处理
			c.Next()
			return
		}

		// 检查Bearer token格式
		bearerToken := strings.Split(authHeader, " ")
		if len(bearerToken) != 2 || bearerToken[0] != "Bearer" {
			// 格式不正确，作为匿名User继续处理
			c.Next()
			return
		}

		// 尝试验证JWT token
		token := bearerToken[1]
		claims, err := auth.ValidateToken(token, []byte(cfg.JWT.Secret))
		if err == nil {
			// 黑名单校验（如果被撤销则视为匿名）
			if !isTokenRevoked(c, cacheSvc, keyBuilder, token) {
				// Token有效，将User信息存储到上下文中
				c.Set("user_id", claims.UserID)
				c.Set("username", claims.Username)
			}
		}
		// 无论token是否有效，都继续处理请求

		c.Next() // 继续执行下一个处理器
	}
}

// initAuthCache 初始化用于认证中间件的缓存服务
func initAuthCache(cfg *config.Config) cache.CacheService {
	if !cfg.Redis.Enabled {
		return cache.NewNoOpCache()
	}

	cacheSvc, err := cache.NewRedisCache(&cfg.Redis)
	if err != nil {
		logger.Warnf("Auth cache init failed, skip blacklist check: %v", err)
		return cache.NewNoOpCache()
	}
	return cacheSvc
}

// isTokenRevoked 检查token是否在黑名单中
func isTokenRevoked(c *gin.Context, cacheSvc cache.CacheService, keyBuilder *cache.CacheKeyBuilder, token string) bool {
	if cacheSvc == nil {
		return false
	}

	tokenHash := auth.HashToken(token)
	cacheKey := keyBuilder.Build(cache.TokenBlacklistKey, tokenHash)
	return cacheSvc.Exists(c.Request.Context(), cacheKey)
}
