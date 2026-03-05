// Package middleware 提供HTTP中间件功能
// 限流客户端识别 - 解析请求生成限流标识符
package middleware

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
)

// NoopRateLimit 返回空限流中间件（用于按配置关闭限流）
func NoopRateLimit() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
	}
}

// resolveRateLimitClientID 生成限流识别键
// 优先级：user_id > Authorization 头 > IP
func resolveRateLimitClientID(c *gin.Context) string {
	if userID, exists := c.Get("user_id"); exists {
		return fmt.Sprintf("user:%v", userID)
	}

	authHeader := strings.TrimSpace(c.GetHeader("Authorization"))
	if authHeader != "" {
		sum := sha256.Sum256([]byte(authHeader))
		// 截断为 8 字节即可避免 key 过长，同时满足区分度需求
		return "token:" + hex.EncodeToString(sum[:8])
	}

	// 匿名用户使用 IP 进行限流，防止全局单桶导致的 DoS
	return "ip:" + c.ClientIP()
}
