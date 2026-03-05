// Package community 提供社区相关的应用层服务与用例实现
package community

import (
	"context"
	"time"

	domaincommunity "greendit-server/internal/domain/community"
	domainpost "greendit-server/internal/domain/post"
)

// Service 定义社区模块的应用层接口
type Service interface {
	// CreateCommunity 创建社区
	CreateCommunity(ctx context.Context, input domaincommunity.CreateInput) (uint, error)
	// GetCommunityByName 根据社区名称获取社区详情
	GetCommunityByName(ctx context.Context, name string) (*domaincommunity.Community, error)
	// GetCommunityByID 根据社区 ID 获取社区详情
	GetCommunityByID(ctx context.Context, id uint) (*domaincommunity.Community, error)
	// GetCommunities 获取社区列表（分页）
	GetCommunities(ctx context.Context, page, limit int, userID *uint) ([]domaincommunity.Community, int64, error)
	// GetCommunitiesWithQuery 带排序、搜索条件获取社区列表
	GetCommunitiesWithQuery(ctx context.Context, page, limit int, orderBy, orderDirection, search string, userID *uint) ([]domaincommunity.Community, int64, error)
	// GetAllCommunities 获取所有社区列表（分页，不区分用户）
	GetAllCommunities(ctx context.Context, page, limit int) ([]domaincommunity.Community, int64, error)
	// UpdateCommunity 更新社区信息
	UpdateCommunity(ctx context.Context, communityID uint, userID uint, updates map[string]interface{}) error
	// DeleteCommunity 删除社区
	DeleteCommunity(ctx context.Context, communityID uint, userID uint) error
	// GetCommunityPosts 获取社区内的帖子列表（分页）
	GetCommunityPosts(ctx context.Context, communityID uint, sortBy string, page, limit int) ([]domainpost.ListItem, int64, error)
	// GetCommunityPostsWithQuery 带排序、搜索条件获取社区内帖子列表
	GetCommunityPostsWithQuery(ctx context.Context, communityID uint, sortBy, orderBy, orderDirection, search string, page, limit int) ([]domainpost.ListItem, int64, error)
	// SubscribeCommunity 订阅社区
	SubscribeCommunity(ctx context.Context, userID uint, communityName string, notificationEnabled bool) error
	// UnsubscribeCommunity 取消订阅社区
	UnsubscribeCommunity(ctx context.Context, userID uint, communityName string) error
	// IsSubscribed 检查用户是否已订阅指定社区
	IsSubscribed(ctx context.Context, userID uint, communityName string) (bool, error)
	// GetSubscribers 获取社区订阅者列表（分页）
	GetSubscribers(ctx context.Context, communityName string, page, limit int) ([]domaincommunity.UserSummary, int64, error)
	// GetSubscribersWithQuery 带排序、搜索条件获取社区订阅者列表
	GetSubscribersWithQuery(ctx context.Context, communityName string, page, limit int, orderBy, orderDirection, search string) ([]domaincommunity.UserSummary, int64, error)
	// GetUserSubscriptions 获取用户订阅的社区列表（分页）
	GetUserSubscriptions(ctx context.Context, userID uint, page, limit int) ([]domaincommunity.Community, int64, error)
	// UpdateSubscriptionSettings 更新订阅设置（通知开关、静音截止时间等）
	UpdateSubscriptionSettings(ctx context.Context, userID uint, communityName string, notificationEnabled bool, muteUntil *time.Time) error
	// GetSubscriptionStats 获取社区订阅统计
	GetSubscriptionStats(ctx context.Context, communityName string) (*domaincommunity.SubscriptionStats, error)
	// UpdateSubscriptionCounts 更新社区订阅计数
	UpdateSubscriptionCounts(ctx context.Context, communityID uint) error
}
