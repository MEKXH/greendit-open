// Package middleware 提供HTTP中间件功能
// 本文件实现请求日志记录中间件
package middleware

import (
	"time"

	"greendit-server/internal/infra/logger"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// LoggingMiddleware 创建请求日志中间件
// 记录所有HTTP请求的详细信息包括请求方法、路径、状态码、耗时等
func LoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 记录请求开始时间
		startTime := time.Now()

		// 处理请求
		c.Next()

		// 计算请求耗时
		duration := time.Since(startTime)

		// 获取UserID（如果已认证）
		var userID uint
		if uid, exists := c.Get("user_id"); exists {
			if id, ok := uid.(uint); ok {
				userID = id
			}
		}

		// 记录请求日志
		logger.LogRequest(
			c.Request.Method,
			c.Request.URL.Path,
			c.ClientIP(),
			c.Request.UserAgent(),
			userID,
			c.Writer.Status(),
			duration.Milliseconds(),
		)

		// 如果有错误，记录详细错误信息
		if len(c.Errors) > 0 {
			for _, err := range c.Errors {
				logger.LogError(err, "gin_error", []zap.Field{
					zap.String("method", c.Request.Method),
					zap.String("path", c.Request.URL.Path),
					zap.String("ip", c.ClientIP()),
					zap.Int("status", c.Writer.Status()),
				}...)
			}
		}
	}
}

// StructuredLoggingMiddleware 创建结构化日志中间件
// 提供更详细的请求信息记录，包括请求头、查询参数等
func StructuredLoggingMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		// 记录请求开始
		logger.Debug("HTTP request started",
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("query", c.Request.URL.RawQuery),
			zap.String("ip", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
			zap.String("referer", c.Request.Referer()),
		)

		c.Next()

		duration := time.Since(startTime)

		// 获取UserID
		var userID uint
		if uid, exists := c.Get("user_id"); exists {
			if id, ok := uid.(uint); ok {
				userID = id
			}
		}

		// 构建日志字段
		fields := []zap.Field{
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.String("query", c.Request.URL.RawQuery),
			zap.String("ip", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
			zap.String("referer", c.Request.Referer()),
			zap.Int("status", c.Writer.Status()),
			zap.Int64("response_size", int64(c.Writer.Size())),
			zap.Int64("duration_ms", duration.Milliseconds()),
		}

		if userID > 0 {
			fields = append(fields, zap.Uint("user_id", userID))
		}

		// 根据状态码选择日志级别
		status := c.Writer.Status()
		if status >= 500 {
			logger.Error("HTTP request completed with server error", fields...)
		} else if status >= 400 {
			logger.Warn("HTTP request completed with client error", fields...)
		} else {
			logger.Info("HTTP request completed successfully", fields...)
		}

		// 性能监控：记录慢请求
		if duration.Milliseconds() > 500 {
			logger.LogPerformance("slow_request", duration.Milliseconds(), map[string]interface{}{
				"method": c.Request.Method,
				"path":   c.Request.URL.Path,
				"status": status,
			})
		}
	}
}
