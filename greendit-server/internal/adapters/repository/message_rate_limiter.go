// Package repository 消息发送频率限制
// 实现基于滑动窗口的限流策略，支持 fail-open 到 fail-close 的降级机制
package repository

import (
	"sync"
	"time"
)

const (
	// defaultRateLimitFailOpenWindowSeconds 当限流依赖（Redis）连续异常达到阈值时，从 fail-open 升级为临时 fail-close 防止风控失效
	defaultRateLimitFailOpenWindowSeconds = 60
	// defaultRateLimitFailOpenThreshold 窗口内允许连续失败的阈值
	defaultRateLimitFailOpenThreshold = 20
	// defaultRateLimitFailOpenWarnEveryN 失败计数日志的采样步长
	defaultRateLimitFailOpenWarnEveryN = 5
	// defaultRateLimitFailCloseErrorHints 是 fail-close 时返回给客户端的提示语
	defaultRateLimitFailCloseErrorHints = "限流服务暂不可用，请稍后再试"
	// defaultMessageSendPerMinute 私信发送限流阈值
	defaultMessageSendPerMinute = 30
)

// rateLimitFailureState 限流失败状态跟踪器
// 在限流依赖（Redis）不可用时，记录连续失败次数以决定降级策略
type rateLimitFailureState struct {
	mu          sync.Mutex
	windowStart time.Time
	failCount   int
}

// trackRateLimitFailOpen 跟踪限流失败次数，返回当前失败计数及是否应升级为 fail-close
func (s *messageRepository) trackRateLimitFailOpen(now time.Time) (count int, shouldFailClose bool) {
	return s.rateLimitFailureState.track(now, s.rateLimitFailOpenWindow, s.rateLimitFailOpenThreshold)
}

// resetRateLimitFailOpen 重置限流失败计数（Redis恢复可用时调用）
func (s *messageRepository) resetRateLimitFailOpen() {
	s.rateLimitFailureState.reset()
}

// track 记录一次限流失败，在窗口内累加计数；超出窗口则重置
func (s *rateLimitFailureState) track(now time.Time, window time.Duration, threshold int) (count int, shouldFailClose bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if window <= 0 {
		window = time.Duration(defaultRateLimitFailOpenWindowSeconds) * time.Second
	}
	if threshold <= 0 {
		threshold = defaultRateLimitFailOpenThreshold
	}

	if s.windowStart.IsZero() || now.Sub(s.windowStart) >= window {
		s.windowStart = now
		s.failCount = 0
	}
	s.failCount++

	return s.failCount, s.failCount > threshold
}

// reset 重置失败计数和窗口起始时间
func (s *rateLimitFailureState) reset() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.failCount = 0
	s.windowStart = time.Time{}
}
