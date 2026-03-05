// Package middleware 提供HTTP中间件功能
// 安全头测试 - 验证 SecurityHeaders 中间件的正确性
package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"greendit-server/internal/infra/config"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

func TestSecurityHeaders(t *testing.T) {
	// 设置Gin为测试模式
	gin.SetMode(gin.TestMode)

	// 创建一个新的Gin引擎
	r := gin.New()

	// 应用安全头中间件
	r.Use(SecurityHeaders(&config.Config{}))

	// 添加一个测试路由
	r.GET("/test", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	// 创建一个请求
	req, _ := http.NewRequest("GET", "/test", nil)
	w := httptest.NewRecorder()

	// 处理请求
	r.ServeHTTP(w, req)

	// 验证状态码
	assert.Equal(t, http.StatusOK, w.Code)

	// 验证安全头
	assert.Equal(t, "nosniff", w.Header().Get("X-Content-Type-Options"))
	assert.Equal(t, "SAMEORIGIN", w.Header().Get("X-Frame-Options"))
	assert.Equal(t, "1; mode=block", w.Header().Get("X-XSS-Protection"))
	assert.Equal(t, "strict-origin-when-cross-origin", w.Header().Get("Referrer-Policy"))

	// 验证 内容-Security-Policy 头是否存在
	csp := w.Header().Get("Content-Security-Policy")
	assert.NotEmpty(t, csp, "Content-Security-Policy header should not be empty")
	assert.Contains(t, csp, "default-src 'self'", "CSP should contain default-src 'self'")
	assert.Contains(t, csp, "object-src 'none'", "CSP should contain object-src 'none'")
	assert.Contains(t, csp, "base-uri 'self'", "CSP should contain base-uri 'self'")

	// 验证 Permissions-Policy 头是否存在
	pp := w.Header().Get("Permissions-Policy")
	assert.NotEmpty(t, pp, "Permissions-Policy header should not be empty")
	assert.Contains(t, pp, "geolocation=()", "Permissions-Policy should disable geolocation")
	assert.Contains(t, pp, "microphone=()", "Permissions-Policy should disable microphone")
	assert.Contains(t, pp, "camera=()", "Permissions-Policy should disable camera")
	assert.Contains(t, pp, "payment=()", "Permissions-Policy should disable payment")
}
