// Package tests 性能基准测试
package tests

import (
	"context"
	"fmt"
	"greendit-server/internal/adapters/repository"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/config"
	"greendit-server/internal/infra/database"
	"greendit-server/internal/models"
	"greendit-server/internal/services"
	"math/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"gorm.io/gorm"
)

// ==================================================
// 测试配置
// ==================================================

var (
	testDB    *gorm.DB
	testCache cache.CacheService
	testCfg   *config.Config
	initOnce  sync.Once
)

// initTestConfig 初始化测试配置（从 .env 加载）
func initTestConfig() {
	initOnce.Do(func() {
		// 尝试多个可能的项目根目录
		possibleRoots := []string{
			".",   // 当前目录
			"..",  // 上级目录
			"../", // 上级目录
			"D:/Work/Self_Projects/GoProjects/MEKXH/greendit/greendit-server",
		}

		originalWd, _ := os.Getwd()
		for _, root := range possibleRoots {
			if _, err := os.Stat(filepath.Join(root, ".env")); err == nil {
				os.Chdir(root)
				break
			}
		}
		testCfg = config.Load()
		os.Chdir(originalWd)
	})
}

// setupTestDB 初始化测试数据库
func setupTestDB(b *testing.B) *gorm.DB {
	if testDB != nil {
		return testDB
	}

	initTestConfig()
	db, err := database.Connect(&testCfg.Database)
	if err != nil {
		b.Skipf("Database not available: %v", err)
		return nil
	}
	testDB = db
	return db
}

// setupTestCache 初始化测试缓存
func setupTestCache(b *testing.B) cache.CacheService {
	if testCache != nil {
		return testCache
	}

	initTestConfig()
	if !testCfg.Redis.Enabled {
		b.Logf("Redis disabled in config, using NoOp cache")
		return cache.NewNoOpCache()
	}

	c, err := cache.NewRedisCache(&testCfg.Redis)
	if err != nil {
		b.Logf("Redis not available, using NoOp cache: %v", err)
		return cache.NewNoOpCache()
	}
	testCache = c
	return c
}

// ==================================================
// 缓存键生成性能测试
// ==================================================

// BenchmarkCacheKeyBuilder 测试缓存键构建性能
func BenchmarkCacheKeyBuilder(b *testing.B) {
	builder := cache.NewCacheKeyBuilder("greendit")

	b.Run("Simple_Key", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			builder.Build("post", "detail", "123")
		}
	})

	b.Run("Complex_Key", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			builder.Build("user", "posts", "list", "1", "10", "hot", "desc")
		}
	})

	b.Run("Key_With_Special_Chars", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			builder.Build("search", "query:test", "page*1", "filter[active]")
		}
	})

	// 测试转义性能
	testCases := []struct {
		name  string
		input string
	}{
		{"NoEscape", "simple_key_without_special"},
		{"WithColon", "key:with:colons:here"},
		{"WithSpace", "key with spaces here"},
		{"WithMixed", "key:with spaces\nand\rnewlines*?[]"},
		{"LongString", strings.Repeat("test:key ", 100)},
	}

	for _, tc := range testCases {
		b.Run("Escape_"+tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				builder.Build("test", tc.input)
			}
		})
	}
}

// ==================================================
// Post服务性能测试
// ==================================================

// BenchmarkPostService 测试帖子服务性能
func BenchmarkPostService(b *testing.B) {
	db := setupTestDB(b)
	if db == nil {
		return
	}
	cacheService := setupTestCache(b)
	service := services.NewPostService(db, cacheService, nil, nil)

	// 获取一个存在的Post
	var post models.Post
	if err := db.First(&post).Error; err != nil {
		b.Skipf("No posts available: %v", err)
		return
	}

	ctx := context.Background()

	b.Run("GetPostByID_CacheHit", func(b *testing.B) {
		// 预热缓存
		service.GetPostByID(ctx, post.ID, nil)
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			service.GetPostByID(ctx, post.ID, nil)
		}
	})

	b.Run("GetPostByID_CacheMiss", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			cacheService.Delete(ctx, fmt.Sprintf("greendit:post:detail:%d", post.ID))
			service.GetPostByID(ctx, post.ID, nil)
		}
	})

	b.Run("GetPostByID_WithViewer", func(b *testing.B) {
		viewerID := uint(1)
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			service.GetPostByID(ctx, post.ID, &viewerID)
		}
	})

	// 测试列表查询
	sortOptions := []string{"new", "hot", "top"}
	for _, sortBy := range sortOptions {
		b.Run(fmt.Sprintf("GetPosts_Sort_%s", sortBy), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				service.GetPosts(ctx, nil, nil, sortBy, 20, "", nil)
			}
		})
	}

	// 深分页测试
	b.Run("GetPostsWithQuery_Page1", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			service.GetPostsWithQuery(ctx, nil, nil, "created_at", "desc", "", "", 1, 20, nil)
		}
	})

	b.Run("GetPostsWithQuery_Page50", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			service.GetPostsWithQuery(ctx, nil, nil, "created_at", "desc", "", "", 50, 20, nil)
		}
	})

	b.Run("GetPostsWithQuery_WithSearch", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			service.GetPostsWithQuery(ctx, nil, nil, "created_at", "desc", "test", "", 1, 20, nil)
		}
	})
}

// ==================================================
// 评论服务性能测试
// ==================================================

// BenchmarkCommentService 测试评论服务性能
func BenchmarkCommentService(b *testing.B) {
	db := setupTestDB(b)
	if db == nil {
		return
	}
	cacheService := setupTestCache(b)
	service := services.NewCommentService(db, cacheService, nil, nil, nil)

	// 获取有评论的Post
	var post models.Post
	err := db.Joins("JOIN comments ON comments.post_id = posts.id").
		Where("comments.deleted_at IS NULL").
		First(&post).Error
	if err != nil {
		b.Skipf("No posts with comments: %v", err)
		return
	}

	ctx := context.Background()

	b.Run("GetCommentsByPostID", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			service.GetCommentsByPostID(ctx, post.ID, 1, 20)
		}
	})

	b.Run("GetCommentsByPostID_Limit50", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			service.GetCommentsByPostID(ctx, post.ID, 1, 50)
		}
	})

	b.Run("GetCommentsByPostIDWithQuery", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			service.GetCommentsByPostIDWithQuery(ctx, post.ID, 1, 20, "score", "desc", "", nil)
		}
	})

	b.Run("GetCommentsByPostIDWithQuery_WithViewer", func(b *testing.B) {
		viewerID := uint(1)
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			service.GetCommentsByPostIDWithQuery(ctx, post.ID, 1, 20, "score", "desc", "", &viewerID)
		}
	})
}

// ==================================================
// User服务性能测试
// ==================================================

// BenchmarkUserService 测试用户服务性能
func BenchmarkUserService(b *testing.B) {
	db := setupTestDB(b)
	if db == nil {
		return
	}
	cacheService := setupTestCache(b)
	service := services.NewUserService(db, cacheService, nil)

	var user models.User
	if err := db.First(&user).Error; err != nil {
		b.Skipf("No users available: %v", err)
		return
	}

	// 获取PostID列表
	var posts []models.Post
	db.Limit(100).Find(&posts)
	postIDs := make([]uint, len(posts))
	for i, p := range posts {
		postIDs[i] = p.ID
	}

	ctx := context.Background()

	// 批量检查收藏
	batchSizes := []int{10, 50, 100}
	for _, size := range batchSizes {
		if size > len(postIDs) {
			size = len(postIDs)
		}
		b.Run(fmt.Sprintf("BatchCheckPostsSaved_Size%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				service.BatchCheckPostsSaved(ctx, user.ID, postIDs[:size])
			}
		})
	}

	b.Run("GetSavedPosts", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			service.GetSavedPosts(ctx, user.Username, user.ID, 1, 20)
		}
	})

	b.Run("GetFollowers", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			service.GetFollowers(ctx, user.Username, 1, 20)
		}
	})

	b.Run("GetFollowing", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			service.GetFollowing(ctx, user.Username, 1, 20)
		}
	})
}

// ==================================================
// Community服务性能测试
// ==================================================

// BenchmarkCommunityService 测试社区服务性能
func BenchmarkCommunityService(b *testing.B) {
	db := setupTestDB(b)
	if db == nil {
		return
	}
	cacheService := setupTestCache(b)
	service := services.NewCommunityService(db, cacheService, nil)

	var community models.Community
	if err := db.First(&community).Error; err != nil {
		b.Skipf("No communities available: %v", err)
		return
	}

	ctx := context.Background()

	sortOptions := []string{"new", "hot", "active"}
	for _, sortBy := range sortOptions {
		b.Run(fmt.Sprintf("GetCommunityPosts_Sort_%s", sortBy), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				service.GetCommunityPosts(ctx, community.ID, sortBy, 1, 20)
			}
		})
	}

	b.Run("GetSubscribers", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			service.GetSubscribers(ctx, community.Name, 1, 20)
		}
	})

	b.Run("GetSubscribersWithQuery_Search", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			service.GetSubscribersWithQuery(ctx, community.Name, 1, 20, "created_at", "desc", "test")
		}
	})
}

// ==================================================
// 投票服务性能测试
// ==================================================

// BenchmarkVoteService 测试投票服务性能
func BenchmarkVoteService(b *testing.B) {
	db := setupTestDB(b)
	if db == nil {
		return
	}
	cacheService := setupTestCache(b)
	service := services.NewVoteService(db, cacheService, nil)

	var user models.User
	if err := db.First(&user).Error; err != nil {
		b.Skipf("No users available: %v", err)
		return
	}

	var posts []models.Post
	db.Limit(100).Find(&posts)
	postIDs := make([]uint, len(posts))
	for i, p := range posts {
		postIDs[i] = p.ID
	}

	ctx := context.Background()

	batchSizes := []int{10, 50, 100}
	for _, size := range batchSizes {
		if size > len(postIDs) {
			size = len(postIDs)
		}
		b.Run(fmt.Sprintf("BatchGetUserVotesOnPosts_Size%d", size), func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				service.BatchGetUserVotesOnPosts(ctx, user.ID, postIDs[:size])
			}
		})
	}
}

// ==================================================
// 数据库查询模式性能测试
// ==================================================

// BenchmarkDatabasePatterns 测试数据库查询模式
func BenchmarkDatabasePatterns(b *testing.B) {
	db := setupTestDB(b)
	if db == nil {
		return
	}

	// N+1 查询问题对比
	b.Run("N+1_Problem", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var posts []models.Post
			db.Limit(20).Find(&posts)
			for _, post := range posts {
				var user models.User
				db.First(&user, post.UserID)
				var community models.Community
				db.First(&community, post.CommunityID)
			}
		}
	})

	b.Run("Preload_Solution", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var posts []models.Post
			db.Preload("User").Preload("Community").Limit(20).Find(&posts)
		}
	})

	b.Run("Joins_Solution", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var posts []models.Post
			db.Joins("User").Joins("Community").Limit(20).Find(&posts)
		}
	})

	// COUNT 查询性能
	b.Run("Count_Simple", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var count int64
			db.Model(&models.Post{}).Count(&count)
		}
	})

	b.Run("Count_WithConditions", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var count int64
			db.Model(&models.Post{}).
				Where("deleted_at IS NULL").
				Where("score > ?", 0).
				Count(&count)
		}
	})

	// 分页性能
	b.Run("Pagination_Offset_Page1", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var posts []models.Post
			db.Offset(0).Limit(20).Find(&posts)
		}
	})

	b.Run("Pagination_Offset_Page50", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var posts []models.Post
			db.Offset(980).Limit(20).Find(&posts)
		}
	})

	b.Run("Pagination_Cursor", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			var posts []models.Post
			db.Where("id > ?", 1000).Order("id ASC").Limit(20).Find(&posts)
		}
	})
}

// ==================================================
// 缓存操作性能测试
// ==================================================

// BenchmarkCacheOperations 测试缓存操作
func BenchmarkCacheOperations(b *testing.B) {
	cacheService := setupTestCache(b)
	if _, ok := cacheService.(*cache.NoOpCache); ok {
		b.Skip("Redis not available")
		return
	}

	ctx := context.Background()

	b.Run("Set_SmallObject", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			key := fmt.Sprintf("bench:set:small:%d", i)
			value := map[string]interface{}{"id": i, "name": "test"}
			cacheService.Set(ctx, key, value, time.Minute)
		}
	})

	b.Run("Set_LargeObject", func(b *testing.B) {
		largeValue := make([]map[string]interface{}, 50)
		for i := range largeValue {
			largeValue[i] = map[string]interface{}{
				"id":        i,
				"title":     "Test Post " + strings.Repeat("x", 100),
				"content":   strings.Repeat("content ", 100),
				"score":     rand.Intn(1000),
				"createdAt": time.Now(),
			}
		}
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			key := fmt.Sprintf("bench:set:large:%d", i)
			cacheService.Set(ctx, key, largeValue, time.Minute)
		}
	})

	b.Run("Get_Hit", func(b *testing.B) {
		for i := 0; i < 1000; i++ {
			key := fmt.Sprintf("bench:get:%d", i)
			cacheService.Set(ctx, key, map[string]interface{}{"id": i}, time.Minute*10)
		}
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			key := fmt.Sprintf("bench:get:%d", i%1000)
			var value map[string]interface{}
			cacheService.Get(ctx, key, &value)
		}
	})

	b.Run("Get_Miss", func(b *testing.B) {
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			key := fmt.Sprintf("bench:miss:%d", i)
			var value map[string]interface{}
			cacheService.Get(ctx, key, &value)
		}
	})

	b.Run("Delete", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			key := fmt.Sprintf("bench:del:%d", i)
			cacheService.Set(ctx, key, "test", time.Minute)
		}
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			key := fmt.Sprintf("bench:del:%d", i)
			cacheService.Delete(ctx, key)
		}
	})

	b.Run("Exists_Mixed", func(b *testing.B) {
		for i := 0; i < 500; i++ {
			key := fmt.Sprintf("bench:exists:%d", i)
			cacheService.Set(ctx, key, "test", time.Minute*10)
		}
		b.ResetTimer()
		b.ReportAllocs()
		for i := 0; i < b.N; i++ {
			key := fmt.Sprintf("bench:exists:%d", i%1000)
			cacheService.Exists(ctx, key)
		}
	})

	b.Cleanup(func() {
		if rc, ok := cacheService.(*cache.RedisCache); ok {
			rc.FlushDB(ctx)
		}
	})
}

// ==================================================
// 并发性能测试
// ==================================================

// BenchmarkConcurrency 测试并发性能
func BenchmarkConcurrency(b *testing.B) {
	cacheService := setupTestCache(b)
	if _, ok := cacheService.(*cache.NoOpCache); ok {
		b.Skip("Redis not available")
		return
	}

	ctx := context.Background()

	// 预热
	for i := 0; i < 1000; i++ {
		key := fmt.Sprintf("concurrent:key:%d", i)
		cacheService.Set(ctx, key, map[string]interface{}{"id": i}, time.Minute*10)
	}

	b.Run("Parallel_Get", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			i := 0
			for pb.Next() {
				key := fmt.Sprintf("concurrent:key:%d", i%1000)
				var value map[string]interface{}
				cacheService.Get(ctx, key, &value)
				i++
			}
		})
	})

	b.Run("Parallel_Set", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			i := 0
			for pb.Next() {
				key := fmt.Sprintf("concurrent:set:%d", i)
				cacheService.Set(ctx, key, map[string]interface{}{"id": i}, time.Minute)
				i++
			}
		})
	})

	b.Run("Parallel_Mixed", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			i := 0
			for pb.Next() {
				if i%2 == 0 {
					key := fmt.Sprintf("concurrent:key:%d", i%1000)
					var value map[string]interface{}
					cacheService.Get(ctx, key, &value)
				} else {
					key := fmt.Sprintf("concurrent:mixed:%d", i)
					cacheService.Set(ctx, key, map[string]interface{}{"id": i}, time.Minute)
				}
				i++
			}
		})
	})

	b.Cleanup(func() {
		if rc, ok := cacheService.(*cache.RedisCache); ok {
			rc.FlushDB(ctx)
		}
	})
}

// BenchmarkConcurrentDB 测试数据库并发性能
func BenchmarkConcurrentDB(b *testing.B) {
	db := setupTestDB(b)
	if db == nil {
		return
	}

	b.Run("Parallel_Read", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				var post models.Post
				db.First(&post)
			}
		})
	})

	b.Run("Parallel_Count", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				var count int64
				db.Model(&models.Post{}).Count(&count)
			}
		})
	})

	b.Run("Parallel_List", func(b *testing.B) {
		b.ReportAllocs()
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				var posts []models.Post
				db.Preload("User").Limit(20).Find(&posts)
			}
		})
	})
}

// ==================================================
// ValidateOrderBy 性能测试
// ==================================================

// BenchmarkValidateOrderBy 测试排序验证性能
func BenchmarkValidateOrderBy(b *testing.B) {
	allowedFields := map[string]bool{
		"created_at":      true,
		"updated_at":      true,
		"score":           true,
		"view_count":      true,
		"comment_count":   true,
		"last_comment_at": true,
		"id":              true,
	}

	cases := []struct {
		name    string
		orderBy string
	}{
		{"Valid_First", "created_at"},
		{"Valid_Middle", "score"},
		{"Valid_Last", "id"},
		{"Invalid", "invalid_field"},
		{"Empty", ""},
	}

	for _, tc := range cases {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for i := 0; i < b.N; i++ {
				repository.ValidateOrderBy(tc.orderBy, allowedFields)
			}
		})
	}
}
