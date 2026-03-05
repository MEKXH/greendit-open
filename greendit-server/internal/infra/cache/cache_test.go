// Package cache 缓存功能测试
package cache

import (
	"context"
	"os"
	"strconv"
	"testing"
	"time"

	"greendit-server/internal/infra/config"
)

func getEnvOrDefault(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvIntOrDefault(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			return parsed
		}
	}
	return fallback
}

func redisTestConfig(defaultDB int) *config.RedisConfig {
	return &config.RedisConfig{
		Host:     getEnvOrDefault("TEST_REDIS_HOST", "127.0.0.1"),
		Port:     getEnvIntOrDefault("TEST_REDIS_PORT", 6379),
		Password: os.Getenv("TEST_REDIS_PASSWORD"),
		DB:       getEnvIntOrDefault("TEST_REDIS_DB", defaultDB),
		Enabled:  true,
	}
}

// TestRedisCache Redis缓存测试
func TestRedisCache(t *testing.T) {
	// 注意：运行此测试需要Redis服务器运行
	// 可以通过设置环境变量或修改配置来启用测试

	cfg := redisTestConfig(1)

	cache, err := NewRedisCache(cfg)
	if err != nil {
		t.Skipf("Redis not available, skipping test: %v", err)
		return
	}
	defer cache.Close()

	ctx := context.Background()

	t.Run("BasicSetGet", func(t *testing.T) {
		key := "test:key"
		value := map[string]interface{}{
			"id":   123,
			"name": "test user",
		}

		// 设置缓存
		err := cache.Set(ctx, key, value, time.Minute)
		if err != nil {
			t.Fatalf("Failed to set cache: %v", err)
		}

		// 获取缓存
		var result map[string]interface{}
		err = cache.Get(ctx, key, &result)
		if err != nil {
			t.Fatalf("Failed to get cache: %v", err)
		}

		if result["id"] != float64(123) || result["name"] != "test user" {
			t.Errorf("Cache value mismatch: got %+v", result)
		}
	})

	t.Run("CacheMiss", func(t *testing.T) {
		key := "test:nonexistent"

		var result map[string]interface{}
		err := cache.Get(ctx, key, &result)
		if err == nil {
			t.Error("Expected cache miss error, but got none")
		}
	})

	t.Run("CacheExpiration", func(t *testing.T) {
		key := "test:expire"
		value := "temporary data"

		// 设置2秒过期
		err := cache.Set(ctx, key, value, 2*time.Second)
		if err != nil {
			t.Fatalf("Failed to set cache: %v", err)
		}

		// 立即获取
		var result string
		err = cache.Get(ctx, key, &result)
		if err != nil {
			t.Fatalf("Failed to get cache: %v", err)
		}

		if result != value {
			t.Errorf("Expected %s, got %s", value, result)
		}

		// 等待过期
		time.Sleep(3 * time.Second)

		// 再次获取应该失败
		err = cache.Get(ctx, key, &result)
		if err == nil {
			t.Error("Expected cache expiration error, but got none")
		}
	})

	t.Run("DeleteCache", func(t *testing.T) {
		key := "test:delete"
		value := "data to delete"

		// 设置缓存
		err := cache.Set(ctx, key, value, time.Minute)
		if err != nil {
			t.Fatalf("Failed to set cache: %v", err)
		}

		// 删除缓存
		err = cache.Delete(ctx, key)
		if err != nil {
			t.Fatalf("Failed to delete cache: %v", err)
		}

		// 验证已删除
		var result string
		err = cache.Get(ctx, key, &result)
		if err == nil {
			t.Error("Expected cache miss after delete, but got data")
		}
	})

	t.Run("Exists", func(t *testing.T) {
		key := "test:exists"
		value := "test data"

		// 检查不存在的键
		if cache.Exists(ctx, key) {
			t.Error("Expected key to not exist")
		}

		// 设置缓存
		err := cache.Set(ctx, key, value, time.Minute)
		if err != nil {
			t.Fatalf("Failed to set cache: %v", err)
		}

		// 检查存在的键
		if !cache.Exists(ctx, key) {
			t.Error("Expected key to exist")
		}
	})

	t.Run("SetGetMultiple", func(t *testing.T) {
		items := map[string]interface{}{
			"multi:1": "value1",
			"multi:2": "value2",
			"multi:3": 123,
		}

		err := cache.SetMultiple(ctx, items, time.Minute)
		if err != nil {
			t.Fatalf("Failed to SetMultiple: %v", err)
		}

		keys := []string{"multi:1", "multi:2", "multi:3", "multi:missing"}
		results, err := cache.GetMultiple(ctx, keys)
		if err != nil {
			t.Fatalf("Failed to GetMultiple: %v", err)
		}

		if results["multi:1"] != "value1" {
			t.Errorf("Expected value1, got %v", results["multi:1"])
		}
		if results["multi:2"] != "value2" {
			t.Errorf("Expected value2, got %v", results["multi:2"])
		}
		// JSON unmarshal numbers to float64
		if results["multi:3"] != float64(123) {
			t.Errorf("Expected 123, got %v", results["multi:3"])
		}
		if _, ok := results["multi:missing"]; ok {
			t.Errorf("Expected missing key to be absent")
		}
	})

	t.Run("GetMultipleRaw", func(t *testing.T) {
		items := map[string]interface{}{
			"raw:1": "value1",
			"raw:2": 123,
		}

		err := cache.SetMultiple(ctx, items, time.Minute)
		if err != nil {
			t.Fatalf("Failed to SetMultiple: %v", err)
		}

		keys := []string{"raw:1", "raw:2", "raw:missing"}
		results, err := cache.GetMultipleRaw(ctx, keys)
		if err != nil {
			t.Fatalf("Failed to GetMultipleRaw: %v", err)
		}

		// Redis stores strings as "string" (JSON) and numbers as number (JSON)
		if string(results["raw:1"]) != "\"value1\"" {
			t.Errorf("Expected \"value1\", got %s", string(results["raw:1"]))
		}
		if string(results["raw:2"]) != "123" {
			t.Errorf("Expected 123, got %s", string(results["raw:2"]))
		}
		if _, ok := results["raw:missing"]; ok {
			t.Errorf("Expected missing key to be absent")
		}
	})

	// 清理测试数据
	t.Cleanup(func() {
		cache.FlushDB(ctx) // 清空测试数据库
	})
}

func TestRedisCacheHashOperations(t *testing.T) {
	cfg := redisTestConfig(1)

	cache, err := NewRedisCache(cfg)
	if err != nil {
		t.Skipf("Redis not available, skipping test: %v", err)
		return
	}
	defer cache.Close()

	ctx := context.Background()

	t.Run("HashRawOperations", func(t *testing.T) {
		key := "test:hash:raw"

		// 设置哈希字段
		testData := map[string]interface{}{
			"name": "John",
			"age":  30,
		}

		for field, value := range testData {
			err := cache.HSet(ctx, key, field, value)
			if err != nil {
				t.Fatalf("Failed to set hash field: %v", err)
			}
		}

		// 使用 HGetRaw 获取反序列化后的值
		var name string
		err = cache.HGetRaw(ctx, key, "name", &name)
		if err != nil {
			t.Fatalf("Failed to get hash field raw: %v", err)
		}
		if name != "John" {
			t.Errorf("Expected name 'John', got '%s'", name)
		}

		// 使用 HGetAllRaw 获取所有字段
		allData, err := cache.HGetAllRaw(ctx, key)
		if err != nil {
			t.Fatalf("Failed to get all hash fields raw: %v", err)
		}

		// 验证获取的数据
		if len(allData) != 2 {
			t.Errorf("Expected 2 fields, got %d", len(allData))
		}

		// 清理测试数据
		err = cache.Delete(ctx, key)
		if err != nil {
			t.Fatalf("Failed to delete hash: %v", err)
		}
	})
}

// TestNoOpCache 无操作缓存测试
func TestNoOpCache(t *testing.T) {
	cache := NewNoOpCache()
	ctx := context.Background()

	t.Run("NoOpOperations", func(t *testing.T) {
		key := "test:key"
		value := "test value"

		// 所有操作都应该成功但不做任何事情
		err := cache.Set(ctx, key, value, time.Minute)
		if err != nil {
			t.Errorf("NoOp cache Set should not return error: %v", err)
		}

		err = cache.Get(ctx, key, &value)
		if err == nil {
			t.Error("NoOp cache Get should return error")
		}

		err = cache.Delete(ctx, key)
		if err != nil {
			t.Errorf("NoOp cache Delete should not return error: %v", err)
		}

		if cache.Exists(ctx, key) {
			t.Error("NoOp cache Exists should return false")
		}

		// 测试 HGetRaw
		var hashValue string
		err = cache.HGetRaw(ctx, key, "field", &hashValue)
		if err == nil {
			t.Error("NoOp cache HGetRaw should return error")
		}

		// 测试 HGetAllRaw
		_, err = cache.HGetAllRaw(ctx, key)
		if err != nil {
			t.Errorf("NoOp cache HGetAllRaw should not return error: %v", err)
		}
	})
}

// BenchmarkRedisCache Redis缓存性能测试
func BenchmarkRedisCache(b *testing.B) {
	cfg := redisTestConfig(2)

	cache, err := NewRedisCache(cfg)
	if err != nil {
		b.Skipf("Redis not available, skipping benchmark: %v", err)
		return
	}
	defer cache.Close()

	ctx := context.Background()

	b.Run("Set", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			key := "bench:set:" + string(rune(i))
			value := map[string]interface{}{"id": i, "data": "benchmark data"}
			cache.Set(ctx, key, value, time.Minute)
		}
	})

	b.Run("Get", func(b *testing.B) {
		// 预先设置一些数据
		for i := 0; i < 1000; i++ {
			key := "bench:get:" + string(rune(i))
			value := map[string]interface{}{"id": i, "data": "benchmark data"}
			cache.Set(ctx, key, value, time.Minute)
		}

		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			key := "bench:get:" + string(rune(i%1000))
			var value map[string]interface{}
			cache.Get(ctx, key, &value)
		}
	})

	// 清理测试数据
	b.Cleanup(func() {
		cache.FlushDB(ctx)
	})
}
