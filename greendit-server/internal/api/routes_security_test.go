// Package api 提供API路由设置功能
// 包含路由安全性相关的单元测试
package api

import (
	"os"
	"regexp"
	"testing"
)

// TestSensitiveEndpointsHaveRateLimiting 验证敏感的 PUT/DELETE 端点
// 是否已应用 writeRateLimiter 中间件。
// 这是一个静态分析测试，确保安全控制措施存在。
func TestSensitiveEndpointsHaveRateLimiting(t *testing.T) {
	routeFiles := []string{
		"routes_community.go",
		"routes_post.go",
		"routes_tag.go",
		"routes_bot.go",
	}

	var routesFile string
	for _, file := range routeFiles {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("Failed to read %s: %v", file, err)
		}
		routesFile += string(content) + "\n"
	}

	// 定义期望匹配的模式
	// 检查 PUT/DELETE 路由是否包含 writeRateLimiter
	expectedPatterns := []struct {
		name    string
		pattern string
	}{
		{
			name:    "Community Update",
			pattern: `communities\.PUT\("/:name",\s*authRequired,\s*writeRateLimiter,\s*communityHandler\.UpdateCommunity\)`,
		},
		{
			name:    "Community Delete",
			pattern: `communities\.DELETE\("/:name",\s*authRequired,\s*writeRateLimiter,\s*communityHandler\.DeleteCommunity\)`,
		},
		{
			name:    "Post Update",
			pattern: `posts\.PUT\("/:id",\s*authRequired,\s*writeRateLimiter,\s*postHandler\.UpdatePost\)`,
		},
		{
			name:    "Post Delete",
			pattern: `posts\.DELETE\("/:id",\s*authRequired,\s*writeRateLimiter,\s*postHandler\.DeletePost\)`,
		},
		{
			name:    "Comment Update",
			pattern: `comments\.PUT\("/:id",\s*authRequired,\s*writeRateLimiter,\s*commentHandler\.UpdateComment\)`,
		},
		{
			name:    "Comment Delete",
			pattern: `comments\.DELETE\("/:id",\s*authRequired,\s*writeRateLimiter,\s*commentHandler\.DeleteComment\)`,
		},
		{
			name:    "Tag Update",
			pattern: `tags\.PUT\("/:id",\s*authRequired,\s*writeRateLimiter,\s*tagHandler\.UpdateTag\)`,
		},
		{
			name:    "Tag Delete",
			pattern: `tags\.DELETE\("/:id",\s*authRequired,\s*writeRateLimiter,\s*tagHandler\.DeleteTag\)`,
		},
		{
			name:    "Admin Communities",
			pattern: `admin\.GET\("/communities",\s*authRequired,\s*middleware\.AdminRequired\(userService\),\s*writeRateLimiter,\s*communityHandler\.GetAllCommunities\)`,
		},
		{
			name:    "Bot Stats",
			pattern: `bots\.GET\("/stats",\s*authRequired,\s*middleware\.AdminRequired\(userService\),\s*writeRateLimiter,\s*botHandler\.GetBotStats\)`,
		},
	}

	for _, tc := range expectedPatterns {
		t.Run(tc.name, func(t *testing.T) {
			matched, err := regexp.MatchString(tc.pattern, routesFile)
			if err != nil {
				t.Fatalf("Regex error: %v", err)
			}
			if !matched {
				t.Errorf("Endpoint %s is missing writeRateLimiter or formatting is incorrect", tc.name)
			}
		})
	}
}
