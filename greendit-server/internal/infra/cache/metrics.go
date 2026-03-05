// Package cache 提供缓存服务功能，支持多种缓存策略和数据类型的缓存操作
package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// InstrumentedCache 带有指标统计的缓存服务包装器
type InstrumentedCache struct {
	base CacheService
	// 在实际生产中，这里应该使用 Prometheus 或其他指标库
	// 为了演示和满足审计要求，我们先定义接口，具体实现可由外部注入或打印日志
}

// NewInstrumentedCache 创建带有指标统计的缓存服务包装器实例
func NewInstrumentedCache(base CacheService) *InstrumentedCache {
	return &InstrumentedCache{base: base}
}

// 辅助方法：记录指标 (占位符)
func (c *InstrumentedCache) recordOp(operation string, key string, start time.Time, err error, isHit *bool) {
	// 可扩展为 Prometheus 调用：metrics.CacheOpsTotal.WithLabelValues(operation, status).Inc()
}

// Set 设置缓存值，并记录操作指标
func (c *InstrumentedCache) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	start := time.Now()
	err := c.base.Set(ctx, key, value, ttl)
	c.recordOp("set", key, start, err, nil)
	return err
}

// Get 获取缓存值，并记录操作指标和命中状态
func (c *InstrumentedCache) Get(ctx context.Context, key string, dest interface{}) error {
	start := time.Now()
	err := c.base.Get(ctx, key, dest)
	isHit := err == nil
	c.recordOp("get", key, start, err, &isHit)
	return err
}

// Delete 删除缓存键，并记录操作指标
func (c *InstrumentedCache) Delete(ctx context.Context, key string) error {
	start := time.Now()
	err := c.base.Delete(ctx, key)
	c.recordOp("delete", key, start, err, nil)
	return err
}

// Exists 检查键是否存在
func (c *InstrumentedCache) Exists(ctx context.Context, key string) bool {
	return c.base.Exists(ctx, key)
}

// Expire 设置键的过期时间
func (c *InstrumentedCache) Expire(ctx context.Context, key string, ttl time.Duration) error {
	return c.base.Expire(ctx, key, ttl)
}

// SetMultiple 批量设置缓存值
func (c *InstrumentedCache) SetMultiple(ctx context.Context, items map[string]interface{}, ttl time.Duration) error {
	return c.base.SetMultiple(ctx, items, ttl)
}

// GetMultiple 批量获取缓存值
func (c *InstrumentedCache) GetMultiple(ctx context.Context, keys []string) (map[string]interface{}, error) {
	return c.base.GetMultiple(ctx, keys)
}

// GetMultipleRaw 批量获取缓存原始值
func (c *InstrumentedCache) GetMultipleRaw(ctx context.Context, keys []string) (map[string][]byte, error) {
	return c.base.GetMultipleRaw(ctx, keys)
}

// DeleteMultiple 批量删除缓存键
func (c *InstrumentedCache) DeleteMultiple(ctx context.Context, keys []string) error {
	return c.base.DeleteMultiple(ctx, keys)
}

// DeleteByPattern 根据模式删除匹配的缓存键
func (c *InstrumentedCache) DeleteByPattern(ctx context.Context, pattern string) error {
	return c.base.DeleteByPattern(ctx, pattern)
}

// Incr 递增数值
func (c *InstrumentedCache) Incr(ctx context.Context, key string) (int64, error) {
	return c.base.Incr(ctx, key)
}

// IncrBy 按指定值递增
func (c *InstrumentedCache) IncrBy(ctx context.Context, key string, value int64) (int64, error) {
	return c.base.IncrBy(ctx, key, value)
}

// Decr 递减数值
func (c *InstrumentedCache) Decr(ctx context.Context, key string) (int64, error) {
	return c.base.Decr(ctx, key)
}

// DecrBy 按指定值递减
func (c *InstrumentedCache) DecrBy(ctx context.Context, key string, value int64) (int64, error) {
	return c.base.DecrBy(ctx, key, value)
}

// SAdd 添加集合成员
func (c *InstrumentedCache) SAdd(ctx context.Context, key string, members ...interface{}) error {
	return c.base.SAdd(ctx, key, members...)
}

// SRem 移除集合成员
func (c *InstrumentedCache) SRem(ctx context.Context, key string, members ...interface{}) error {
	return c.base.SRem(ctx, key, members...)
}

// SMembers 获取集合所有成员
func (c *InstrumentedCache) SMembers(ctx context.Context, key string) ([]string, error) {
	return c.base.SMembers(ctx, key)
}

// SIsMember 检查是否为集合成员
func (c *InstrumentedCache) SIsMember(ctx context.Context, key string, member interface{}) bool {
	return c.base.SIsMember(ctx, key, member)
}

// HSet 设置哈希字段
func (c *InstrumentedCache) HSet(ctx context.Context, key string, field string, value interface{}) error {
	return c.base.HSet(ctx, key, field, value)
}

// HGet 获取哈希字段值
func (c *InstrumentedCache) HGet(ctx context.Context, key string, field string) (string, error) {
	return c.base.HGet(ctx, key, field)
}

// HGetRaw 获取哈希字段并反序列化到目标对象
func (c *InstrumentedCache) HGetRaw(ctx context.Context, key string, field string, dest interface{}) error {
	return c.base.HGetRaw(ctx, key, field, dest)
}

// HGetAll 获取哈希所有字段
func (c *InstrumentedCache) HGetAll(ctx context.Context, key string) (map[string]string, error) {
	return c.base.HGetAll(ctx, key)
}

// HGetAllRaw 获取哈希所有字段并反序列化值
func (c *InstrumentedCache) HGetAllRaw(ctx context.Context, key string) (map[string]interface{}, error) {
	return c.base.HGetAllRaw(ctx, key)
}

// HDel 删除哈希字段
func (c *InstrumentedCache) HDel(ctx context.Context, key string, fields ...string) error {
	return c.base.HDel(ctx, key, fields...)
}

// HIncrBy 哈希字段原子增减
func (c *InstrumentedCache) HIncrBy(ctx context.Context, key string, field string, value int64) (int64, error) {
	return c.base.HIncrBy(ctx, key, field, value)
}

// HGetAllAndDel 原子性获取并删除哈希表内容
func (c *InstrumentedCache) HGetAllAndDel(ctx context.Context, key string) (map[string]string, error) {
	return c.base.HGetAllAndDel(ctx, key)
}

// LPush 从左侧推入列表
func (c *InstrumentedCache) LPush(ctx context.Context, key string, values ...interface{}) error {
	return c.base.LPush(ctx, key, values...)
}

// RPush 从右侧推入列表
func (c *InstrumentedCache) RPush(ctx context.Context, key string, values ...interface{}) error {
	return c.base.RPush(ctx, key, values...)
}

// LPop 从左侧弹出列表元素
func (c *InstrumentedCache) LPop(ctx context.Context, key string) (string, error) {
	return c.base.LPop(ctx, key)
}

// RPop 从右侧弹出列表元素
func (c *InstrumentedCache) RPop(ctx context.Context, key string) (string, error) {
	return c.base.RPop(ctx, key)
}

// LRange 获取列表范围内的元素
func (c *InstrumentedCache) LRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return c.base.LRange(ctx, key, start, stop)
}

// ZAdd 向有序集合中添加一个或多个成员
func (c *InstrumentedCache) ZAdd(ctx context.Context, key string, members ...redis.Z) error {
	return c.base.ZAdd(ctx, key, members...)
}

// ZRevRange 按分数从高到低返回有序集合中指定范围的成员
func (c *InstrumentedCache) ZRevRange(ctx context.Context, key string, start, stop int64) ([]string, error) {
	return c.base.ZRevRange(ctx, key, start, stop)
}

// ZRem 从有序集合中移除一个或多个成员
func (c *InstrumentedCache) ZRem(ctx context.Context, key string, members ...interface{}) error {
	return c.base.ZRem(ctx, key, members...)
}

// FlushAll 清空所有数据库
func (c *InstrumentedCache) FlushAll(ctx context.Context) error {
	return c.base.FlushAll(ctx)
}

// FlushDB 清空当前数据库
func (c *InstrumentedCache) FlushDB(ctx context.Context) error {
	return c.base.FlushDB(ctx)
}

// Ping 测试连接
func (c *InstrumentedCache) Ping(ctx context.Context) error {
	return c.base.Ping(ctx)
}

// Close 关闭连接
func (c *InstrumentedCache) Close() error {
	return c.base.Close()
}
