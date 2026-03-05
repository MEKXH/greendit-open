// Package middleware 提供分布式限流中间件
// 基于Redis实现，支持百万级User并发访问
package middleware

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"
)

// DistributedRateLimiter 基于Redis的分布式限流器
// 使用滑动窗口算法，通过 Lua 脚本保证原子性
// 适用于多实例部署的服务，支持大规模并发访问
type DistributedRateLimiter struct {
	client *redis.Client
	limit  int           // 时间窗口内的最大请求数
	window time.Duration // 时间窗口
	prefix string        // Redis键前缀
}

// NewDistributedRateLimiter 创建新的分布式限流器
// 参数：client - Redis 客户端；limit - 时间窗口内的最大请求数；window - 时间窗口大小；prefix - Redis 键前缀
// 返回：配置好的分布式限流器实例
func NewDistributedRateLimiter(client *redis.Client, limit int, window time.Duration, prefix string) *DistributedRateLimiter {
	return &DistributedRateLimiter{
		client: client,
		limit:  limit,
		window: window,
		prefix: prefix,
	}
}

// Allow 使用滑动窗口算法检查是否允许请求
func (drl *DistributedRateLimiter) Allow(ctx context.Context, clientID string) (bool, error) {
	if drl.client == nil {
		// Redis未启用，降级为允许所有请求
		return true, nil
	}

	key := fmt.Sprintf("%s:%s", drl.prefix, clientID)
	now := time.Now().UnixNano()
	windowStart := now - int64(drl.window)

	// 使用Lua脚本保证原子性
	script := `
		-- 移除过期的请求记录
		redis.call('ZREMRANGEBYSCORE', KEYS[1], 0, ARGV[1])

		-- 获取当前窗口内的请求数
		local count = redis.call('ZCARD', KEYS[1])

		-- 检查是否超过限制
		if tonumber(count) < tonumber(ARGV[3]) then
			-- 添加当前请求
			redis.call('ZADD', KEYS[1], ARGV[2], ARGV[2])
			-- 设置过期时间
			redis.call('EXPIRE', KEYS[1], ARGV[4])
			return 1
		else
			return 0
		end
	`

	result, err := drl.client.Eval(ctx, script, []string{key}, windowStart, now, drl.limit, int(drl.window.Seconds())).Int()
	if err != nil {
		// 出错时降级为允许请求
		return true, err
	}

	return result == 1, nil
}

// GetRemaining 获取剩余可用请求数
func (drl *DistributedRateLimiter) GetRemaining(ctx context.Context, clientID string) (int, error) {
	if drl.client == nil {
		return drl.limit, nil
	}

	key := fmt.Sprintf("%s:%s", drl.prefix, clientID)
	now := time.Now().UnixNano()
	windowStart := now - int64(drl.window)

	// 移除过期记录并获取当前计数
	pipe := drl.client.Pipeline()
	pipe.ZRemRangeByScore(ctx, key, "0", fmt.Sprintf("%d", windowStart))
	countCmd := pipe.ZCard(ctx, key)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return 0, err
	}

	count := int(countCmd.Val())
	remaining := drl.limit - count
	if remaining < 0 {
		remaining = 0
	}

	return remaining, nil
}

// DistributedRateLimit 分布式限流中间件工厂函数
func DistributedRateLimit(client *redis.Client, limit int, window time.Duration, enabled bool) gin.HandlerFunc {
	if !enabled {
		return NoopRateLimit()
	}

	limiter := NewDistributedRateLimiter(client, limit, window, "ratelimit")

	return func(c *gin.Context) {
		clientID := resolveRateLimitClientID(c)

		ctx := c.Request.Context()
		allowed, err := limiter.Allow(ctx, clientID)

		if err != nil {
			// 限流器错误时记录日志但允许请求通过（优雅降级）
			c.Next()
			return
		}

		if !allowed {
			// 获取剩余可用次数（用于响应头）
			remaining, _ := limiter.GetRemaining(ctx, clientID)

			c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
			c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))
			c.Header("X-RateLimit-Reset", fmt.Sprintf("%d", time.Now().Add(window).Unix()))

			c.JSON(http.StatusTooManyRequests, gin.H{
				"code":        http.StatusTooManyRequests,
				"message":     "请求过于频繁，请稍后再试",
				"retry_after": int(window.Seconds()),
			})
			c.Abort()
			return
		}

		// 设置响应头
		remaining, _ := limiter.GetRemaining(ctx, clientID)
		c.Header("X-RateLimit-Limit", fmt.Sprintf("%d", limit))
		c.Header("X-RateLimit-Remaining", fmt.Sprintf("%d", remaining))

		c.Next()
	}
}

// APIRateLimit API限流中间件 - 每分钟300次请求
func APIRateLimit(client *redis.Client, limitPerMinute int, enabled bool) gin.HandlerFunc {
	return DistributedRateLimit(client, limitPerMinute, time.Minute, enabled)
}

// AuthRateLimit 认证接口限流 - 每分钟10次请求（防暴力破解）
// 此函数用于基于Redis的分布式限流，如果Redis不可用请使用MemoryAuthRateLimit
func AuthRateLimit(client *redis.Client, limitPerMinute int, enabled bool) gin.HandlerFunc {
	return DistributedRateLimit(client, limitPerMinute, time.Minute, enabled)
}

// WriteRateLimit 写操作限流 - 每分钟60次请求（发帖、评论等）
func WriteRateLimit(client *redis.Client, limitPerMinute int, enabled bool) gin.HandlerFunc {
	return DistributedRateLimit(client, limitPerMinute, time.Minute, enabled)
}

// UploadRateLimit 上传限流 - 每分钟10次请求
func UploadRateLimit(client *redis.Client, limitPerMinute int, enabled bool) gin.HandlerFunc {
	return DistributedRateLimit(client, limitPerMinute, time.Minute, enabled)
}

// ReadRateLimit 读操作限流 - 每分钟600次请求（浏览内容）
func ReadRateLimit(client *redis.Client, limitPerMinute int, enabled bool) gin.HandlerFunc {
	return DistributedRateLimit(client, limitPerMinute, time.Minute, enabled)
}
