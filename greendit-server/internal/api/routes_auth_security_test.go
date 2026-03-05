// Package api 提供API路由设置功能
// 包含认证路由安全性相关的单元测试
package api

import (
	"os"
	"regexp"
	"testing"
)

// TestAuthEndpointsHaveRateLimiting 验证敏感认证端点
// 是否已应用 authRateLimiter 中间件。
// 这是一个静态分析测试，确保安全控制措施存在。
func TestAuthEndpointsHaveRateLimiting(t *testing.T) {
	// 读取 routes_auth.go 文件
	content, err := os.ReadFile("routes_auth.go")
	if err != nil {
		t.Fatalf("Failed to read routes_auth.go: %v", err)
	}

	routesFile := string(content)

	// 定义期望匹配的模式
	// 检查 POST 路由是否包含 authRateLimiter
	expectedPatterns := []struct {
		name    string
		pattern string
	}{
		{
			name:    "Login",
			pattern: `auth\.POST\("/login",\s*authRateLimiter,\s*authHandler\.Login\)`,
		},
		{
			name:    "Register",
			pattern: `auth\.POST\("/register",\s*authRateLimiter,\s*authHandler\.Register\)`,
		},
		{
			name:    "Refresh Token",
			pattern: `auth\.POST\("/refresh",\s*authRateLimiter,\s*authHandler\.RefreshToken\)`,
		},
	}

	for _, tc := range expectedPatterns {
		t.Run(tc.name, func(t *testing.T) {
			matched, err := regexp.MatchString(tc.pattern, routesFile)
			if err != nil {
				t.Fatalf("Regex error: %v", err)
			}
			if !matched {
				t.Errorf("Endpoint %s is missing authRateLimiter or formatting is incorrect", tc.name)
			}
		})
	}
}
