package ports

import (
	"context"
	"time"

	domaincommunity "greendit-server/internal/domain/community"
	domainpost "greendit-server/internal/domain/post"
)

// CommunityRepository 定义社区相关的数据访问接口（由适配器实现）
type CommunityRepository interface {
	CreateCommunity(ctx context.Context, input domaincommunity.CreateInput) (uint, error)
	GetCommunityByName(ctx context.Context, name string) (*domaincommunity.Community, error)
	GetCommunityByID(ctx context.Context, id uint) (*domaincommunity.Community, error)
	GetCommunities(ctx context.Context, page, limit int, userID *uint) ([]domaincommunity.Community, int64, error)
	GetCommunitiesWithQuery(ctx context.Context, page, limit int, orderBy, orderDirection, search string, userID *uint) ([]domaincommunity.Community, int64, error)
	GetAllCommunities(ctx context.Context, page, limit int) ([]domaincommunity.Community, int64, error)
	UpdateCommunity(ctx context.Context, communityID uint, userID uint, updates map[string]interface{}) error
	DeleteCommunity(ctx context.Context, communityID uint, userID uint) error
	GetCommunityPosts(ctx context.Context, communityID uint, sortBy string, page, limit int) ([]domainpost.ListItem, int64, error)
	GetCommunityPostsWithQuery(ctx context.Context, communityID uint, sortBy, orderBy, orderDirection, search string, page, limit int) ([]domainpost.ListItem, int64, error)
	SubscribeCommunity(ctx context.Context, userID uint, communityName string, notificationEnabled bool) error
	UnsubscribeCommunity(ctx context.Context, userID uint, communityName string) error
	IsSubscribed(ctx context.Context, userID uint, communityName string) (bool, error)
	GetSubscribers(ctx context.Context, communityName string, page, limit int) ([]domaincommunity.UserSummary, int64, error)
	GetSubscribersWithQuery(ctx context.Context, communityName string, page, limit int, orderBy, orderDirection, search string) ([]domaincommunity.UserSummary, int64, error)
	GetUserSubscriptions(ctx context.Context, userID uint, page, limit int) ([]domaincommunity.Community, int64, error)
	UpdateSubscriptionSettings(ctx context.Context, userID uint, communityName string, notificationEnabled bool, muteUntil *time.Time) error
	GetSubscriptionStats(ctx context.Context, communityName string) (*domaincommunity.SubscriptionStats, error)
	UpdateSubscriptionCounts(ctx context.Context, communityID uint) error
}
