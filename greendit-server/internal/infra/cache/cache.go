// Package cache 提供缓存服务功能
// 支持多种缓存策略和数据类型的缓存操作
package cache

import (
	"context"
	"strconv"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

// CacheService 缓存服务接口
// 定义了缓存的基本操作方法
type CacheService interface {

	// 基础缓存操作
	Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error
	Get(ctx context.Context, key string, dest interface{}) error
	Delete(ctx context.Context, key string) error
	Exists(ctx context.Context, key string) bool
	Expire(ctx context.Context, key string, ttl time.Duration) error

	// 批量操作
	SetMultiple(ctx context.Context, items map[string]interface{}, ttl time.Duration) error
	GetMultiple(ctx context.Context, keys []string) (map[string]interface{}, error)
	GetMultipleRaw(ctx context.Context, keys []string) (map[string][]byte, error)
	DeleteMultiple(ctx context.Context, keys []string) error
	DeleteByPattern(ctx context.Context, pattern string) error

	// 高级操作
	Incr(ctx context.Context, key string) (int64, error)
	IncrBy(ctx context.Context, key string, value int64) (int64, error)
	Decr(ctx context.Context, key string) (int64, error)
	DecrBy(ctx context.Context, key string, value int64) (int64, error)

	// 集合操作
	SAdd(ctx context.Context, key string, members ...interface{}) error
	SRem(ctx context.Context, key string, members ...interface{}) error
	SMembers(ctx context.Context, key string) ([]string, error)
	SIsMember(ctx context.Context, key string, member interface{}) bool

	// 哈希操作
	HSet(ctx context.Context, key string, field string, value interface{}) error
	HGet(ctx context.Context, key string, field string) (string, error)
	HGetRaw(ctx context.Context, key string, field string, dest interface{}) error
	HGetAll(ctx context.Context, key string) (map[string]string, error)
	HGetAllRaw(ctx context.Context, key string) (map[string]interface{}, error)
	HDel(ctx context.Context, key string, fields ...string) error
	HIncrBy(ctx context.Context, key string, field string, value int64) (int64, error)
	// HGetAllAndDel 原子性获取并删除哈希表内容
	HGetAllAndDel(ctx context.Context, key string) (map[string]string, error)

	// 列表操作
	LPush(ctx context.Context, key string, values ...interface{}) error
	RPush(ctx context.Context, key string, values ...interface{}) error
	LPop(ctx context.Context, key string) (string, error)
	RPop(ctx context.Context, key string) (string, error)
	LRange(ctx context.Context, key string, start, stop int64) ([]string, error)

	// Sorted Set (ZSet) 操作
	ZAdd(ctx context.Context, key string, members ...redis.Z) error
	ZRevRange(ctx context.Context, key string, start, stop int64) ([]string, error)
	ZRem(ctx context.Context, key string, members ...interface{}) error

	// 缓存管理
	FlushAll(ctx context.Context) error
	FlushDB(ctx context.Context) error
	Ping(ctx context.Context) error
	Close() error
}

// CacheKeyBuilder 缓存键构建器
// 用于生成规范化的缓存键
type CacheKeyBuilder struct {
	prefix string
}

// NewCacheKeyBuilder 创建新的缓存键构建器
func NewCacheKeyBuilder(prefix string) *CacheKeyBuilder {
	return &CacheKeyBuilder{prefix: prefix}
}

// Build 构建缓存键，对特殊字符进行转义处理
func (b *CacheKeyBuilder) Build(parts ...string) string {
	var sb strings.Builder
	// 预估容量：prefix + (parts数 * (分隔符 + 平均part长度))
	// 这是一个保守估计，避免过大分配
	estimatedLen := len(b.prefix)
	for _, part := range parts {
		estimatedLen += 1 + len(part) + 4 // +4 为转义预留空间
	}
	sb.Grow(estimatedLen)

	sb.WriteString(b.prefix)
	for _, part := range parts {
		sb.WriteString(":")
		// 直接写入 Builder，避免中间字符串分配
		keyEscaper.WriteString(&sb, part)
	}
	return sb.String()
}

// keyEscaper 定义了缓存键的字符转义规则
var keyEscaper = strings.NewReplacer(
	":", "_COLON_",
	" ", "_SPACE_",
	"\n", "_NL_",
	"\r", "_CR_",
	"*", "_STAR_",
	"?", "_QM_",
	"[", "_LB_",
	"]", "_RB_",
)

// escapeKeyPart 对键的组成部分进行转义，处理特殊字符
func (b *CacheKeyBuilder) escapeKeyPart(part string) string {
	return keyEscaper.Replace(part)
}

// 预定义的缓存键模式
const (
	// User相关缓存键

	// UserProfileKey 定义用户资料缓存键前缀
	UserProfileKey = "user:profile"
	// UserPostsKey 用于用户发帖列表缓存键前缀
	UserPostsKey = "user:posts"
	// UserCommentsKey 用于用户评论列表缓存键前缀
	UserCommentsKey = "user:comments"
	// UserStatsKey 用于用户统计信息缓存键前缀
	UserStatsKey = "user:stats"

	// Post相关缓存键

	// PostDetailKey 定义帖子详情缓存键前缀
	PostDetailKey = "post:detail"
	// PostCommentsKey 用于帖子评论列表缓存键前缀
	PostCommentsKey = "post:comments"
	// PostVotesKey 用于帖子投票聚合缓存键前缀
	PostVotesKey = "post:votes"
	// PostsListKey 用于帖子列表缓存键前缀
	PostsListKey = "posts:list"

	// Community相关缓存键

	// CommunityDetailKey 定义社区详情缓存键前缀
	CommunityDetailKey = "community:detail"
	// CommunityPostsKey 用于社区帖子列表缓存键前缀
	CommunityPostsKey = "community:posts"
	// CommunitiesListKey 用于社区列表缓存键前缀
	CommunitiesListKey = "communities:list"
	// CommunityKey 用于社区基础对象缓存键前缀
	CommunityKey = "community"

	// Notification相关缓存键

	// NotificationUnreadKey 定义未读通知计数缓存键前缀
	NotificationUnreadKey = "notification:unread"
	// NotificationListKey 用于通知列表缓存键前缀
	NotificationListKey = "notification:list"

	// 投票相关缓存键

	// VoteKey 定义投票缓存键前缀
	VoteKey = "vote"

	// 收藏相关缓存键

	// SavedPostKey 定义帖子收藏缓存键前缀
	SavedPostKey = "saved_post"

	// Token相关缓存键

	// TokenBlacklistKey 定义令牌黑名单缓存键前缀
	TokenBlacklistKey = "token:blacklist"

	// 统计数据缓存键

	// StatsKey 定义统计数据缓存键前缀
	StatsKey = "stats"

	// Conversation相关缓存键

	// SessionKey 定义会话缓存键前缀
	SessionKey = "session"

	// Message相关缓存键

	// MessageConversationsKey 定义会话列表缓存键前缀
	MessageConversationsKey = "message:conversations"
	// MessageConversationKey 用于单个会话消息列表缓存键前缀
	MessageConversationKey = "message:conversation"
	// MessageUnreadCountKey 用于私信未读数量缓存键前缀
	MessageUnreadCountKey = "message:unread_count"
	// MessageOnlineUsersKey 用于在线用户集合缓存键前缀
	MessageOnlineUsersKey = "message:online_users"
	// MessageSendLimitKey 用于私信发送限流计数缓存键前缀
	MessageSendLimitKey = "message:send_limit"
	// VoteBufferKey 用于异步投票缓冲缓存键前缀
	VoteBufferKey = "vote:buffer"
)

// GetVoteBufferKey 获取投票缓冲区的 Redis 键
func (b *CacheKeyBuilder) GetVoteBufferKey() string {
	return b.Build(VoteBufferKey)
}

// GetUserProfileKey 获取用户资料缓存键
func (b *CacheKeyBuilder) GetUserProfileKey(userID uint) string {
	return b.Build(UserProfileKey, strconv.Itoa(int(userID)))
}

// GetUserPostsKey 获取用户帖子列表缓存键
func (b *CacheKeyBuilder) GetUserPostsKey(userID uint, page, limit int) string {
	return b.Build(UserPostsKey, strconv.Itoa(int(userID)), strconv.Itoa(page), strconv.Itoa(limit))
}

// GetPostDetailKey 获取帖子详情缓存键
func (b *CacheKeyBuilder) GetPostDetailKey(postID uint) string {
	return b.Build(PostDetailKey, strconv.Itoa(int(postID)))
}

// GetPostsListKey 获取帖子列表缓存键
func (b *CacheKeyBuilder) GetPostsListKey(communityID *uint, sortBy string, page, limit int) string {
	communityStr := "all"
	if communityID != nil {
		communityStr = strconv.Itoa(int(*communityID))
	}
	return b.Build(PostsListKey, communityStr, sortBy, strconv.Itoa(page), strconv.Itoa(limit))
}

// GetPostsListWithQueryKey 获取带查询参数的帖子列表缓存键
func (b *CacheKeyBuilder) GetPostsListWithQueryKey(communityID *uint, orderBy, orderDirection, search string, page, limit int) string {
	communityStr := "all"
	if communityID != nil {
		communityStr = strconv.Itoa(int(*communityID))
	}

	// 处理Empty值，避免缓存键中出现Empty字符串
	if orderBy == "" {
		orderBy = "default"
	}
	if orderDirection == "" {
		orderDirection = "desc"
	}
	if search == "" {
		search = "none"
	}

	return b.Build(PostsListKey, communityStr, orderBy, orderDirection, search, strconv.Itoa(page), strconv.Itoa(limit))
}

// GetCommunityDetailKey 获取社区详情缓存键
func (b *CacheKeyBuilder) GetCommunityDetailKey(communityName string) string {
	return b.Build(CommunityDetailKey, communityName)
}

// GetStatsKey 获取统计数据缓存键
func (b *CacheKeyBuilder) GetStatsKey(key string) string {
	return b.Build(StatsKey, key)
}

// GetSessionKey 获取会话缓存键
func (b *CacheKeyBuilder) GetSessionKey(sessionID string) string {
	return b.Build(SessionKey, sessionID)
}

// =============================================================================
// Message相关缓存键构建方法
// =============================================================================

// GetMessageConversationsKey 获取用户会话列表缓存键
func (b *CacheKeyBuilder) GetMessageConversationsKey(userID uint, page, limit int) string {
	return b.Build(MessageConversationsKey, strconv.Itoa(int(userID)), strconv.Itoa(page), strconv.Itoa(limit))
}

// GetMessageConversationsSetKey 获取用户会话有序集合缓存键（不含分页，用于ZSet）
func (b *CacheKeyBuilder) GetMessageConversationsSetKey(userID uint) string {
	return b.Build(MessageConversationsKey, strconv.Itoa(int(userID)))
}

// GetMessageConversationKey 获取对话消息缓存键
func (b *CacheKeyBuilder) GetMessageConversationKey(userID1, userID2 uint, page, limit int) string {
	// 确保ID顺序一致，避免缓存重复
	if userID1 > userID2 {
		userID1, userID2 = userID2, userID1
	}
	return b.Build(MessageConversationKey, strconv.Itoa(int(userID1)), strconv.Itoa(int(userID2)), strconv.Itoa(page), strconv.Itoa(limit))
}

// GetMessageUnreadCountKey 获取用户未读消息数缓存键
func (b *CacheKeyBuilder) GetMessageUnreadCountKey(userID uint) string {
	return b.Build(MessageUnreadCountKey, strconv.Itoa(int(userID)))
}

// GetMessageOnlineUsersKey 获取在线用户缓存键
func (b *CacheKeyBuilder) GetMessageOnlineUsersKey() string {
	return b.Build(MessageOnlineUsersKey)
}

// GetMessageUserOnlineKey 获取用户在线状态缓存键
func (b *CacheKeyBuilder) GetMessageUserOnlineKey(userID uint) string {
	return b.Build(MessageOnlineUsersKey, strconv.Itoa(int(userID)))
}

// GetMessageSendLimitKey 获取发送限制缓存键
func (b *CacheKeyBuilder) GetMessageSendLimitKey(userID uint) string {
	return b.Build(MessageSendLimitKey, strconv.Itoa(int(userID)))
}
