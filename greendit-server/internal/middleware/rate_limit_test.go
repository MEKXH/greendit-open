// Package middleware 提供HTTP中间件功能
// 限流器测试 - 验证内存限流器的各项功能
package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

// TestRateLimiter_Allow 测试限流器的基本限流功能
// 验证在时间窗口内请求数超过限制时会被阻止
func TestRateLimiter_Allow(t *testing.T) {
	// Window 1 second, limit 2
	rl := NewRateLimiter(2, time.Second)
	defer rl.Stop()

	if !rl.Allow("client1") {
		t.Errorf("Expected first request to be allowed")
	}
	if !rl.Allow("client1") {
		t.Errorf("Expected second request to be allowed")
	}
	if rl.Allow("client1") {
		t.Errorf("Expected third request to be blocked")
	}

	// 等待时间窗口过期
	time.Sleep(1100 * time.Millisecond)

	if !rl.Allow("client1") {
		t.Errorf("Expected request after window to be allowed")
	}
}

func TestRateLimiter_Cleanup(t *testing.T) {
	// Window 100ms
	rl := NewRateLimiter(10, 100*time.Millisecond)
	defer rl.Stop()

	rl.Allow("client1")
	rl.Allow("client2")

	rl.mu.Lock()
	if len(rl.clients) != 2 {
		t.Errorf("Expected 2 clients, got %d", len(rl.clients))
	}
	rl.mu.Unlock()

	// 等待时间窗口过期
	time.Sleep(200 * time.Millisecond)

	// 手动触发清理
	rl.cleanup()

	rl.mu.Lock()
	if len(rl.clients) != 0 {
		t.Errorf("Expected 0 clients after cleanup, got %d", len(rl.clients))
	}
	rl.mu.Unlock()
}

func TestRateLimiter_PartialCleanup(t *testing.T) {
	// Window 200ms
	rl := NewRateLimiter(10, 200*time.Millisecond)
	defer rl.Stop()

	rl.Allow("client1")

	// Wait 100ms
	time.Sleep(100 * time.Millisecond)
	rl.Allow("client2") // client2 is fresh

	// Wait 150ms. Total 250ms from start.
	// client1 (0ms) -> expired (>200ms)
	// client2 (100ms) -> valid (<200ms age is 150ms)
	time.Sleep(150 * time.Millisecond)

	rl.cleanup()

	rl.mu.Lock()
	if _, ok := rl.clients["client1"]; ok {
		t.Errorf("Expected client1 to be cleaned up")
	}
	if _, ok := rl.clients["client2"]; !ok {
		t.Errorf("Expected client2 to remain")
	}
	rl.mu.Unlock()
}

func TestMemoryAuthRateLimit_DisabledBypassesLimits(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/auth", MemoryAuthRateLimit(10, false), func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	for i := 0; i < 30; i++ {
		req := httptest.NewRequest(http.MethodPost, "/auth", nil)
		req.RemoteAddr = "203.0.113.10:12345"
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected disabled rate limit to bypass all requests, got status=%d at iteration=%d", w.Code, i)
		}
	}
}

func TestMemoryAuthRateLimit_AnonymousIdentifiedByIP(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.POST("/auth", MemoryAuthRateLimit(10, true), func(c *gin.Context) { c.Status(http.StatusOK) })

	// 认证限流器限制为 10次/分钟。
	// 使用 IP "198.51.100.1" 请求10次，应全部通过
	ip1 := "198.51.100.1:12345"
	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodPost, "/auth", nil)
		req.RemoteAddr = ip1
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK {
			t.Fatalf("expected request %d from ip1 to pass, got status=%d", i+1, w.Code)
		}
	}

	// 第11次使用同一IP (ip1)，应被限流
	req1 := httptest.NewRequest(http.MethodPost, "/auth", nil)
	req1.RemoteAddr = ip1
	w1 := httptest.NewRecorder()
	r.ServeHTTP(w1, req1)
	if w1.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 11th request from ip1 to be limited, got status=%d", w1.Code)
	}

	// 使用不同IP (ip2)，应允许通过（验证不再受全局桶限制）
	ip2 := "198.51.100.2:54321"
	req2 := httptest.NewRequest(http.MethodPost, "/auth", nil)
	req2.RemoteAddr = ip2
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusOK {
		t.Fatalf("expected request from ip2 to pass despite ip1 being limited, got status=%d", w2.Code)
	}
}
