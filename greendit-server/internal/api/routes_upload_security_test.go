// Package api 提供API路由设置功能
// 包含上传路由安全性相关的单元测试
package api

import (
	"os"
	"regexp"
	"testing"
)

// TestUploadEndpointsHaveRateLimiting 验证敏感上传端点
// 是否已应用 uploadRateLimiter 中间件。
// 这是一个静态分析测试，确保安全控制措施存在。
func TestUploadEndpointsHaveRateLimiting(t *testing.T) {
	// 读取 routes_upload.go 文件
	content, err := os.ReadFile("routes_upload.go")
	if err != nil {
		t.Fatalf("Failed to read routes_upload.go: %v", err)
	}

	routesFile := string(content)

	// 定义期望匹配的模式
	// 检查 POST 路由是否包含 uploadRateLimiter
	expectedPatterns := []struct {
		name    string
		pattern string
	}{
		{
			name:    "Image Upload",
			pattern: `upload\.POST\("/image",\s*authRequired,\s*uploadRateLimiter,\s*middleware\.ImageUpload\(\),\s*uploadHandler\.UploadImage\)`,
		},
		{
			name:    "File Upload",
			pattern: `upload\.POST\("/file",\s*authRequired,\s*uploadRateLimiter,\s*middleware\.SmartFileUpload\(\),\s*uploadHandler\.UploadFile\)`,
		},
	}

	for _, tc := range expectedPatterns {
		t.Run(tc.name, func(t *testing.T) {
			matched, err := regexp.MatchString(tc.pattern, routesFile)
			if err != nil {
				t.Fatalf("Regex error: %v", err)
			}
			if !matched {
				t.Errorf("Endpoint %s is missing uploadRateLimiter or formatting is incorrect", tc.name)
			}
		})
	}
}
