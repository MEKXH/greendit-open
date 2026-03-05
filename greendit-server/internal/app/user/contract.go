// Package user 提供用户相关的应用层服务与用例实现
package user

import (
	"context"
	domaincomment "greendit-server/internal/domain/comment"
	domaincommunity "greendit-server/internal/domain/community"
	domainpost "greendit-server/internal/domain/post"
	domainuser "greendit-server/internal/domain/user"
)

// Service 定义用户模块的应用层接口
type Service interface {
	// GetUserByUserName 根据用户名获取用户资料
	GetUserByUsername(ctx context.Context, username string) (*domainuser.Profile, error)
	// GetUserByID 根据用户 ID 获取用户资料
	GetUserByID(ctx context.Context, id uint) (*domainuser.Profile, error)
	// IsSystemAdmin 判断用户是否为系统管理员
	IsSystemAdmin(ctx context.Context, userID uint) (bool, error)
	// UpdateProfile 更新用户资料，返回更新后的资料
	UpdateProfile(ctx context.Context, userID uint, updates map[string]interface{}) (*domainuser.Profile, error)
	// UpdatePrivacySettings 更新用户隐私设置
	UpdatePrivacySettings(ctx context.Context, userID uint, req *domainuser.PrivacySettingsUpdate) (*domainuser.Profile, error)
	// GetUserPosts 获取指定用户的帖子列表（分页）
	GetUserPosts(ctx context.Context, username string, page, limit int) ([]domainpost.ListItem, int64, error)
	// GetUserPostsWithQuery 带排序、搜索条件获取用户帖子列表
	GetUserPostsWithQuery(ctx context.Context, username string, page, limit int, orderBy, orderDirection, search string) ([]domainpost.ListItem, int64, error)
	// GetUserComments 获取指定用户的评论列表（分页）
	GetUserComments(ctx context.Context, username string, page, limit int) ([]domaincomment.View, int64, error)
	// GetSavedPosts 获取用户收藏的帖子列表（分页）
	GetSavedPosts(ctx context.Context, username string, currentUserID uint, page, limit int) ([]domainpost.ListItem, int64, error)
	// GetUserOwnedCommunities 获取用户拥有的社区列表
	GetUserOwnedCommunities(ctx context.Context, username string) ([]domaincommunity.Community, error)
	// UpdateLastActiveAt 更新用户最后活跃时间
	UpdateLastActiveAt(ctx context.Context, userID uint) error
	// SavePost 收藏帖子
	SavePost(ctx context.Context, userID, postID uint) error
	// UnsavePost 取消收藏帖子
	UnsavePost(ctx context.Context, userID, postID uint) error
	// IsPostSaved 检查帖子是否已被用户收藏
	IsPostSaved(ctx context.Context, userID, postID uint) (bool, error)
	// BatchCheckPostsSaved 批量检查帖子是否已被用户收藏
	BatchCheckPostsSaved(ctx context.Context, userID uint, postIDs []uint) (map[uint]bool, error)
	// FollowUser 关注用户
	FollowUser(ctx context.Context, followerID, followingID uint) error
	// UnfollowUser 取消关注用户
	UnfollowUser(ctx context.Context, followerID, followingID uint) error
	// IsFollowing 检查是否已关注指定用户
	IsFollowing(ctx context.Context, followerID, followingID uint) (bool, error)
	// GetFollowers 获取用户的粉丝列表（分页）
	GetFollowers(ctx context.Context, username string, page, limit int) ([]domainuser.Summary, int64, error)
	// GetFollowing 获取用户的关注列表（分页）
	GetFollowing(ctx context.Context, username string, page, limit int) ([]domainuser.Summary, int64, error)
	// GetFollowStats 获取用户的关注/粉丝统计
	GetFollowStats(ctx context.Context, userID uint) (*domainuser.FollowStats, error)
	// UpdateFollowCounts 更新用户的关注/粉丝计数
	UpdateFollowCounts(ctx context.Context, userID uint) error
}
