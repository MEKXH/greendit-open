// Package middleware 提供HTTP中间件功能
// 本文件实现请求ID中间件，用于请求追踪
package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

// RequestIDHeader 是请求ID在HTTP头中的键名
const RequestIDHeader = "X-Request-ID"

// ContextKeyRequestID 是请求ID在Gin上下文中的键名
const ContextKeyRequestID = "request_id"

// RequestID 创建请求ID中间件
// 为每个请求生成或提取唯一的请求ID，用于日志追踪和问题排查
// 如果请求头中已包含X-Request-ID，则使用该值；否则生成新的UUID
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 尝试从请求头获取已有的请求ID
		requestID := c.GetHeader(RequestIDHeader)

		// 如果请求头中没有请求ID，则生成新的UUID
		if requestID == "" {
			requestID = uuid.New().String()
		}

		// 将请求ID存储到上下文中，供后续处理使用
		c.Set(ContextKeyRequestID, requestID)

		// 在响应头中返回请求ID，便于客户端追踪
		c.Header(RequestIDHeader, requestID)

		// 继续处理请求
		c.Next()
	}
}

// GetRequestID 从Gin上下文中获取请求ID
// 如果上下文中没有请求ID，返回Empty字符串
func GetRequestID(c *gin.Context) string {
	if requestID, exists := c.Get(ContextKeyRequestID); exists {
		if id, ok := requestID.(string); ok {
			return id
		}
	}
	return ""
}
