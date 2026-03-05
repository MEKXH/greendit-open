// Package cache Redis缓存实现
package cache

import (
	"context"
	"errors"
	"fmt"
	"time"

	json "github.com/bytedance/sonic"

	"greendit-server/internal/infra/config"
	"greendit-server/internal/infra/logger"

	"github.com/redis/go-redis/v9"
)

// RedisCache Redis缓存实现结构体
type RedisCache struct {
	client *redis.Client
	config *config.RedisConfig
}

// NewRedisCache 创建新的Redis缓存实例
func NewRedisCache(cfg *config.RedisConfig) (CacheService, error) {
	// 如果缓存未启用，返回nil
	if !cfg.Enabled {
		logger.Info("Redis cache is disabled")
		return &NoOpCache{}, nil
	}

	// 创建Redis客户端，配置完整的超时和重试参数
	rdb := redis.NewClient(&redis.Options{
		Addr:         fmt.Sprintf("%s:%d", cfg.Host, cfg.Port),
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,

		// 连接超时配置
		DialTimeout:  time.Duration(cfg.DialTimeout) * time.Second,
		ReadTimeout:  time.Duration(cfg.ReadTimeout) * time.Second,
		WriteTimeout: time.Duration(cfg.WriteTimeout) * time.Second,
		PoolTimeout:  time.Duration(cfg.PoolTimeout) * time.Second,

		// 连接池配置
		ConnMaxIdleTime: time.Duration(cfg.IdleTimeout) * time.Second,
		ConnMaxLifetime: time.Duration(cfg.MaxConnAge) * time.Second,

		// 重试配置
		MaxRetries:      cfg.MaxRetries,
		MinRetryBackoff: time.Duration(cfg.MinRetryBackoff) * time.Millisecond,
		MaxRetryBackoff: time.Duration(cfg.MaxRetryBackoff) * time.Millisecond,
	})

	// 测试连接，使用带超时的context
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := rdb.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	logger.LogStartup("redis", map[string]interface{}{
		"host":           cfg.Host,
		"port":           cfg.Port,
		"db":             cfg.DB,
		"pool_size":      cfg.PoolSize,
		"min_idle_conns": cfg.MinIdleConns,
		"dial_timeout":   cfg.DialTimeout,
		"read_timeout":   cfg.ReadTimeout,
		"write_timeout":  cfg.WriteTimeout,
		"max_retries":    cfg.MaxRetries,
	})

	return &RedisCache{
		client: rdb,
		config: cfg,
	}, nil
}

// Set 设置缓存值
func (r *RedisCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal value: %w", err)
	}

	return r.client.Set(ctx, key, data, ttl).Err()
}

// Get 获取缓存值
func (r *RedisCache) Get(ctx context.Context, key string, dest interface{}) error {
	data, err := r.client.Get(ctx, key).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return fmt.Errorf("key not found: %s", key)
		}
		return fmt.Errorf("failed to get value: %w", err)
	}

	if err := json.Unmarshal([]byte(data), dest); err != nil {
		return fmt.Errorf("failed to unmarshal value: %w", err)
	}

	return nil
}

// Delete 删除缓存键
func (r *RedisCache) Delete(ctx context.Context, key string) error {
	return r.client.Del(ctx, key).Err()
}

// Exists 检查键是否存在
func (r *RedisCache) Exists(ctx context.Context, key string) bool {
	count, err := r.client.Exists(ctx, key).Result()
	return err == nil && count > 0
}

// Expire 设置键的过期时间
func (r *RedisCache) Expire(ctx context.Context, key string, ttl time.Duration) error {
	return r.client.Expire(ctx, key, ttl).Err()
}

// SetMultiple 批量设置缓存值
func (r *RedisCache) SetMultiple(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	pipe := r.client.Pipeline()
	for key, value := range items {
		data, err := json.Marshal(value)
		if err != nil {
			return fmt.Errorf("failed to marshal value for key %s: %w", key, err)
		}
		pipe.Set(ctx, key, data, ttl)
	}
	_, err := pipe.Exec(ctx)
	return err
}

// GetMultiple 批量获取缓存值
func (r *RedisCache) GetMultiple(ctx context.Context, keys []string) (map[string]interface{}, error) {
	if len(keys) == 0 {
		return make(map[string]interface{}), nil
	}

	pipe := r.client.Pipeline()
	cmds := make(map[string]*redis.StringCmd)
	for _, key := range keys {
		cmds[key] = pipe.Get(ctx, key)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, fmt.Errorf("failed to execute pipeline: %w", err)
	}

	result := make(map[string]interface{})
	for key, cmd := range cmds {
		data, err := cmd.Result()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				continue // 键不存在，跳过
			}
			return nil, fmt.Errorf("failed to get value for key %s: %w", key, err)
		}

		var value interface{}
		if err := json.Unmarshal([]byte(data), &value); err != nil {
			return nil, fmt.Errorf("failed to unmarshal value for key %s: %w", key, err)
		}
		result[key] = value
	}

	return result, nil
}

// GetMultipleRaw 批量获取缓存原始值（不进行反序列化）
func (r *RedisCache) GetMultipleRaw(ctx context.Context, keys []string) (map[string][]byte, error) {
	if len(keys) == 0 {
		return make(map[string][]byte), nil
	}

	pipe := r.client.Pipeline()
	cmds := make(map[string]*redis.StringCmd)
	for _, key := range keys {
		cmds[key] = pipe.Get(ctx, key)
	}

	_, err := pipe.Exec(ctx)
	if err != nil && !errors.Is(err, redis.Nil) {
		return nil, fmt.Errorf("failed to execute pipeline: %w", err)
	}

	result := make(map[string][]byte)
	for key, cmd := range cmds {
		data, err := cmd.Bytes()
		if err != nil {
			if errors.Is(err, redis.Nil) {
				continue // 键不存在，跳过
			}
			return nil, fmt.Errorf("failed to get value for key %s: %w", key, err)
		}
		result[key] = data
	}

	return result, nil
}

// DeleteMultiple 批量删除缓存键
func (r *RedisCache) DeleteMultiple(ctx context.Context, keys []string) error {
	if len(keys) == 0 {
		return nil
	}
	return r.client.Del(ctx, keys...).Err()
}

// Incr 递增数值
func (r *RedisCache) Incr(ctx context.Context, key string) (int64, error) {
	return r.client.Incr(ctx, key).Result()
}

// IncrBy 按指定值递增
func (r *RedisCache) IncrBy(ctx context.Context, key string, value int64) (int64, error) {
	return r.client.IncrBy(ctx, key, value).Result()
}

// Decr 递减数值
func (r *RedisCache) Decr(ctx context.Context, key string) (int64, error) {
	return r.client.Decr(ctx, key).Result()
}

// DecrBy 按指定值递减
func (r *RedisCache) DecrBy(ctx context.Context, key string, value int64) (int64, error) {
	return r.client.DecrBy(ctx, key, value).Result()
}

// SAdd 添加集合成员
func (r *RedisCache) SAdd(ctx context.Context, key string, members ...interface{}) error {
	return r.client.SAdd(ctx, key, members...).Err()
}

// SRem 移除集合成员
func (r *RedisCache) SRem(ctx context.Context, key string, members ...interface{}) error {
	return r.client.SRem(ctx, key, members...).Err()
}

// SMembers 获取集合所有成员
func (r *RedisCache) SMembers(ctx context.Context, key string) ([]string, error) {
	return r.client.SMembers(ctx, key).Result()
}

// SIsMember 检查是否为集合成员
func (r *RedisCache) SIsMember(ctx context.Context, key string, member interface{}) bool {
	result, err := r.client.SIsMember(ctx, key, member).Result()
	return err == nil && result
}

// HSet 设置哈希字段
func (r *RedisCache) HSet(ctx context.Context, key string, field string, value interface{}) error {
	data, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("failed to marshal hash value: %w", err)
	}
	return r.client.HSet(ctx, key, field, data).Err()
}

// HGet 获取哈希字段（只返回原始字符串，不进行反序列化）
func (r *RedisCache) HGet(ctx context.Context, key string, field string) (string, error) {
	return r.client.HGet(ctx, key, field).Result()
}

// HGetRaw 获取哈希字段并反序列化到目标对象
func (r *RedisCache) HGetRaw(ctx context.Context, key string, field string, dest interface{}) error {
	data, err := r.client.HGet(ctx, key, field).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return fmt.Errorf("hash field not found: %s:%s", key, field)
		}
		return fmt.Errorf("failed to get hash field: %w", err)
	}

	if err := json.Unmarshal([]byte(data), dest); err != nil {
		return fmt.Errorf("failed to unmarshal hash field value: %w", err)
	}

	return nil
}

// HGetAll 获取哈希所有字段
func (r *RedisCache) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	return r.client.HGetAll(ctx, key).Result()
}

// HGetAllRaw 获取哈希所有字段并反序列化值
func (r *RedisCache) HGetAllRaw(ctx context.Context, key string) (map[string]interface{}, error) {
	result, err := r.client.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get hash all: %w", err)
	}

	parsedResult := make(map[string]interface{})
	for field, data := range result {
		var value interface{}
		if err := json.Unmarshal([]byte(data), &value); err != nil {
			// 如果反序列化失败，保持原始字符串值
			parsedResult[field] = data
		} else {
			parsedResult[field] = value
		}
	}

	return parsedResult, nil
}

// HDel 删除哈希字段
func (r *RedisCache) HDel(ctx context.Context, key string, fields ...string) error {
	return r.client.HDel(ctx, key, fields...).Err()
}

// HIncrBy 哈希字段原子增减
func (r *RedisCache) HIncrBy(ctx context.Context, key string, field string, value int64) (int64, error) {
	return r.client.HIncrBy(ctx, key, field, value).Result()
}

// HGetAllAndDel 原子性获取并删除哈希表内容
// 使用Lua脚本保证原子性：获取所有字段后立即删除Key
func (r *RedisCache) HGetAllAndDel(ctx context.Context, key string) (map[string]string, error) {
	script := redis.NewScript(`
		local data = redis.call('HGETALL', KEYS[1])
		if #data > 0 then
			redis.call('DEL', KEYS[1])
		end
		return data
	`)

	result, err := script.Run(ctx, r.client, []string{key}).Result()
	if err != nil {
		return nil, err
	}

	// Lua返回的是 []interface{}，格式为 [key1, val1, key2, val2...]
	// 需要转换为 map[string]string
	rawSlice, ok := result.([]interface{})
	if !ok {
		return make(map[string]string), nil
	}

	resultMap := make(map[string]string)
	for i := 0; i < len(rawSlice); i += 2 {
		k, ok1 := rawSlice[i].(string)
		v, ok2 := rawSlice[i+1].(string)
		if ok1 && ok2 {
			resultMap[k] = v
		}
	}

	return resultMap, nil
}

// LPush 从左侧推入列表
func (r *RedisCache) LPush(ctx context.Context, key string, values ...interface{}) error {
	return r.client.LPush(ctx, key, values...).Err()
}

// RPush 从右侧推入列表
func (r *RedisCache) RPush(ctx context.Context, key string, values ...interface{}) error {
	return r.client.RPush(ctx, key, values...).Err()
}

// LPop 从左侧弹出列表元素
func (r *RedisCache) LPop(ctx context.Context, key string) (string, error) {
	return r.client.LPop(ctx, key).Result()
}

// RPop 从右侧弹出列表元素
func (r *RedisCache) RPop(ctx context.Context, key string) (string, error) {
	return r.client.RPop(ctx, key).Result()
}

// LRange 获取列表范围内的元素
func (r *RedisCache) LRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return r.client.LRange(ctx, key, start, stop).Result()
}

// ZAdd 向有序集合中添加一个或多个成员，如果成员已存在则更新其分数
func (r *RedisCache) ZAdd(ctx context.Context, key string, members ...redis.Z) error {
	return r.client.ZAdd(ctx, key, members...).Err()
}

// ZRevRange 按分数从高到低返回有序集合中指定范围的成员
func (r *RedisCache) ZRevRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return r.client.ZRevRange(ctx, key, start, stop).Result()
}

// ZRem 从有序集合中移除一个或多个成员
func (r *RedisCache) ZRem(ctx context.Context, key string, members ...interface{}) error {
	return r.client.ZRem(ctx, key, members...).Err()
}

// FlushAll 清空所有数据库
func (r *RedisCache) FlushAll(ctx context.Context) error {
	return r.client.FlushAll(ctx).Err()
}

// FlushDB 清空当前数据库
func (r *RedisCache) FlushDB(ctx context.Context) error {
	return r.client.FlushDB(ctx).Err()
}

// Ping 测试连接
func (r *RedisCache) Ping(ctx context.Context) error {
	return r.client.Ping(ctx).Err()
}

// Close 关闭连接
func (r *RedisCache) Close() error {
	return r.client.Close()
}

// PoolStats 获取连接池统计信息
func (r *RedisCache) PoolStats() *redis.PoolStats {
	return r.client.PoolStats()
}

// HealthCheck 健康检查，检查Redis连接状态
func (r *RedisCache) HealthCheck(ctx context.Context) error {
	// 执行Ping测试连接
	if err := r.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis health check failed: %w", err)
	}

	// 检查连接池状态
	stats := r.client.PoolStats()
	if stats.TotalConns == 0 {
		return fmt.Errorf("no active redis connections")
	}

	return nil
}

// GetClient 获取底层Redis客户端（慎用，仅用于特殊场景）
func (r *RedisCache) GetClient() *redis.Client {
	return r.client
}

// =============================================================================
// Message缓存专用方法
// =============================================================================

// GetKeysByPattern 根据模式获取所有匹配的键
// 使用 SCAN 游标迭代，避免 KEYS 命令阻塞 Redis
func (r *RedisCache) GetKeysByPattern(ctx context.Context, pattern string) ([]string, error) {
	var allKeys []string
	var cursor uint64
	for {
		keys, nextCursor, err := r.client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return nil, err
		}
		allKeys = append(allKeys, keys...)
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
	return allKeys, nil
}

// DeleteByPattern 根据模式删除键
// 使用 SCAN 游标迭代查找匹配键，分批删除避免阻塞
func (r *RedisCache) DeleteByPattern(ctx context.Context, pattern string) error {
	var cursor uint64
	for {
		keys, nextCursor, err := r.client.Scan(ctx, cursor, pattern, 100).Result()
		if err != nil {
			return err
		}
		if len(keys) > 0 {
			if err := r.client.Del(ctx, keys...).Err(); err != nil {
				return err
			}
		}
		cursor = nextCursor
		if cursor == 0 {
			break
		}
	}
	return nil
}

// IncrementAtomic 原子性递增操作（带过期时间）
func (r *RedisCache) IncrementAtomic(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	pipe := r.client.Pipeline()
	incrCmd := pipe.Incr(ctx, key)
	pipe.Expire(ctx, key, ttl)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return 0, err
	}

	return incrCmd.Val(), nil
}

// decrAtomicScript 原子性递减 Lua 脚本
// 保证 check-and-decrement 的原子性，避免并发 TOCTOU 竞态
var decrAtomicScript = redis.NewScript(`
	local current = tonumber(redis.call('GET', KEYS[1]) or 0)
	if current <= 0 then
		return 0
	end
	local new_val = redis.call('DECR', KEYS[1])
	if new_val < 0 then
		redis.call('SET', KEYS[1], 0)
		redis.call('EXPIRE', KEYS[1], ARGV[1])
		return 0
	end
	redis.call('EXPIRE', KEYS[1], ARGV[1])
	return new_val
`)

// DecrementAtomic 原子性递减操作（带过期时间，避免负数）
// 使用 Lua 脚本保证 check-and-decrement 的原子性
func (r *RedisCache) DecrementAtomic(ctx context.Context, key string, ttl time.Duration) (int64, error) {
	result, err := decrAtomicScript.Run(ctx, r.client, []string{key}, int(ttl.Seconds())).Int64()
	if err != nil {
		// key 不存在时 Lua 中 GET 返回 false，tonumber(false or 0) = 0，不会报错
		// 此处仅处理 Redis 连接等异常
		return 0, err
	}
	return result, nil
}

// NoOpCache 无操作缓存实现（当缓存被禁用时使用）
type NoOpCache struct{}

// NewNoOpCache 创建无操作缓存实例
func NewNoOpCache() *NoOpCache {
	return &NoOpCache{}
}

// NoOpCache 空实现，缓存关闭时使用

// Set 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	return nil
}

// Get 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) Get(ctx context.Context, key string, dest interface{}) error {
	return fmt.Errorf("cache disabled")
}

// Delete 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) Delete(ctx context.Context, key string) error { return nil }

// Exists 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) Exists(ctx context.Context, key string) bool { return false }

// Expire 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) Expire(ctx context.Context, key string, ttl time.Duration) error { return nil }

// SetMultiple 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) SetMultiple(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	return nil
}

// GetMultiple 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) GetMultiple(ctx context.Context, keys []string) (map[string]interface{}, error) {
	return make(map[string]interface{}), nil
}

// GetMultipleRaw 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) GetMultipleRaw(ctx context.Context, keys []string) (map[string][]byte, error) {
	return make(map[string][]byte), nil
}

// DeleteMultiple 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) DeleteMultiple(ctx context.Context, keys []string) error { return nil }

// DeleteByPattern 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) DeleteByPattern(ctx context.Context, pattern string) error { return nil }

// Incr 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) Incr(ctx context.Context, key string) (int64, error) {
	return 0, fmt.Errorf("cache disabled")
}

// IncrBy 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) IncrBy(ctx context.Context, key string, value int64) (int64, error) {
	return 0, fmt.Errorf("cache disabled")
}

// Decr 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) Decr(ctx context.Context, key string) (int64, error) {
	return 0, fmt.Errorf("cache disabled")
}

// DecrBy 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) DecrBy(ctx context.Context, key string, value int64) (int64, error) {
	return 0, fmt.Errorf("cache disabled")
}

// SAdd 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) SAdd(ctx context.Context, key string, members ...interface{}) error { return nil }

// SRem 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) SRem(ctx context.Context, key string, members ...interface{}) error { return nil }

// SMembers 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) SMembers(ctx context.Context, key string) ([]string, error) {
	return []string{}, nil
}

// SIsMember 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) SIsMember(ctx context.Context, key string, member interface{}) bool { return false }

// HSet 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) HSet(ctx context.Context, key string, field string, value interface{}) error {
	return nil
}

// HGet 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) HGet(ctx context.Context, key string, field string) (string, error) {
	return "", fmt.Errorf("cache disabled")
}

// HGetAll 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	return make(map[string]string), nil
}

// HGetRaw 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) HGetRaw(ctx context.Context, key string, field string, dest interface{}) error {
	return fmt.Errorf("cache disabled")
}

// HDel 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) HDel(ctx context.Context, key string, fields ...string) error { return nil }

// HIncrBy 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) HIncrBy(ctx context.Context, key string, field string, value int64) (int64, error) {
	return 0, fmt.Errorf("cache disabled")
}

// HGetAllAndDel 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) HGetAllAndDel(ctx context.Context, key string) (map[string]string, error) {
	return make(map[string]string), nil
}

// LPush 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) LPush(ctx context.Context, key string, values ...interface{}) error { return nil }

// RPush 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) RPush(ctx context.Context, key string, values ...interface{}) error { return nil }

// LPop 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) LPop(ctx context.Context, key string) (string, error) {
	return "", fmt.Errorf("cache disabled")
}

// RPop 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) RPop(ctx context.Context, key string) (string, error) {
	return "", fmt.Errorf("cache disabled")
}

// LRange 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) LRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return []string{}, nil
}

// ZAdd 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) ZAdd(ctx context.Context, key string, members ...redis.Z) error { return nil }

// ZRevRange 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) ZRevRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return []string{}, nil
}

// ZRem 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) ZRem(ctx context.Context, key string, members ...interface{}) error { return nil }

// HGetAllRaw 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) HGetAllRaw(ctx context.Context, key string) (map[string]interface{}, error) {
	return make(map[string]interface{}), nil
}

// FlushAll 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) FlushAll(ctx context.Context) error { return nil }

// FlushDB 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) FlushDB(ctx context.Context) error { return nil }

// Ping 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) Ping(ctx context.Context) error { return nil }

// Close 是 NoOp 实现，缓存关闭时不执行实际操作
func (n *NoOpCache) Close() error { return nil }
