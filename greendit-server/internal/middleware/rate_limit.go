// Package middleware 提供中间件功能
// NotificationAPI限流中间件
package middleware

import (
	"net/http"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// RateLimiter 简单的内存限流器
type RateLimiter struct {
	mu      sync.RWMutex
	clients map[string][]time.Time
	limit   int           // 时间窗口内的最大请求数
	window  time.Duration // 时间窗口
	stopCh  chan struct{} // 用于停止清理循环
}

// NewRateLimiter 创建新的限流器
func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	rl := &RateLimiter{
		clients: make(map[string][]time.Time),
		limit:   limit,
		window:  window,
		stopCh:  make(chan struct{}),
	}
	go rl.cleanupLoop()
	return rl
}

// Stop 停止清理循环
func (rl *RateLimiter) Stop() {
	close(rl.stopCh)
}

// cleanupLoop 定期清理过期的客户端记录
func (rl *RateLimiter) cleanupLoop() {
	// 每分钟清理一次，防止内存泄漏
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			rl.cleanup()
		case <-rl.stopCh:
			return
		}
	}
}

// cleanup 清理过期记录
func (rl *RateLimiter) cleanup() {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	windowStart := now.Add(-rl.window)

	for clientID, requests := range rl.clients {
		// 如果没有任何请求，直接删除
		if len(requests) == 0 {
			delete(rl.clients, clientID)
			continue
		}

		// 检查最近的一次请求是否已经过期
		// 如果最近的一次都过期了，那么所有的都过期了
		lastReq := requests[len(requests)-1]
		if lastReq.Before(windowStart) {
			delete(rl.clients, clientID)
		}
	}
}

// Allow 检查是否允许请求
func (rl *RateLimiter) Allow(clientID string) bool {
	rl.mu.Lock()
	defer rl.mu.Unlock()

	now := time.Now()
	windowStart := now.Add(-rl.window)

	// 获取或创建客户端请求记录
	requests, exists := rl.clients[clientID]
	if !exists {
		requests = make([]time.Time, 0)
	}

	// 移除过期请求
	validRequests := make([]time.Time, 0)
	for _, reqTime := range requests {
		if reqTime.After(windowStart) {
			validRequests = append(validRequests, reqTime)
		}
	}

	// 检查是否超过限制
	if len(validRequests) >= rl.limit {
		return false
	}

	// 添加新请求
	validRequests = append(validRequests, now)
	rl.clients[clientID] = validRequests

	return true
}

// NotificationRateLimit 通知API限流中间件
func NotificationRateLimit(limitPerMinute int, enabled bool) gin.HandlerFunc {
	if !enabled {
		return NoopRateLimit()
	}

	limiter := NewRateLimiter(limitPerMinute, time.Minute)

	return func(c *gin.Context) {
		clientID := resolveRateLimitClientID(c)

		if !limiter.Allow(clientID) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "请求过于频繁，请稍后再试",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}

// MemoryUploadRateLimit 内存上传限流 - 每分钟10次请求
func MemoryUploadRateLimit(limitPerMinute int, enabled bool) gin.HandlerFunc {
	if !enabled {
		return NoopRateLimit()
	}

	limiter := NewRateLimiter(limitPerMinute, time.Minute)

	return func(c *gin.Context) {
		clientID := resolveRateLimitClientID(c)

		if !limiter.Allow(clientID) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "上传过于频繁，请稍后再试",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// MemoryAuthRateLimit 内存认证接口限流 - 每分钟10次请求（防暴力破解）
func MemoryAuthRateLimit(limitPerMinute int, enabled bool) gin.HandlerFunc {
	if !enabled {
		return NoopRateLimit()
	}

	limiter := NewRateLimiter(limitPerMinute, time.Minute)

	return func(c *gin.Context) {
		clientID := resolveRateLimitClientID(c)

		if !limiter.Allow(clientID) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "请求过于频繁，请稍后再试",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}

// MemoryWriteRateLimit 内存写操作限流 - 每分钟60次请求（发帖、评论等）
func MemoryWriteRateLimit(limitPerMinute int, enabled bool) gin.HandlerFunc {
	if !enabled {
		return NoopRateLimit()
	}

	limiter := NewRateLimiter(limitPerMinute, time.Minute)

	return func(c *gin.Context) {
		clientID := resolveRateLimitClientID(c)

		if !limiter.Allow(clientID) {
			c.JSON(http.StatusTooManyRequests, gin.H{
				"error": "操作过于频繁，请稍后再试",
			})
			c.Abort()
			return
		}
		c.Next()
	}
}
