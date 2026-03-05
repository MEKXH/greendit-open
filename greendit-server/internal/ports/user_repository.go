package ports

import (
	"context"
	domaincomment "greendit-server/internal/domain/comment"
	domaincommunity "greendit-server/internal/domain/community"
	domainpost "greendit-server/internal/domain/post"
	domainuser "greendit-server/internal/domain/user"
	"greendit-server/internal/models"
)

// UserRepository 定义用户相关的数据访问接口（由适配器实现）
type UserRepository interface {
	CreateUser(ctx context.Context, input domainuser.RegisterInput, hashedPassword string) (*domainuser.Profile, error)
	GetUserByUsername(ctx context.Context, username string) (*domainuser.Profile, error)
	GetUserByID(ctx context.Context, id uint) (*domainuser.Profile, error)
	GetSystemRole(ctx context.Context, userID uint) (domainuser.SystemRole, error)
	UpdateProfile(ctx context.Context, userID uint, updates map[string]interface{}) (*domainuser.Profile, error)
	UpdatePrivacySettings(ctx context.Context, userID uint, req *domainuser.PrivacySettingsUpdate) (*domainuser.Profile, error)
	GetUserPosts(ctx context.Context, username string, page, limit int) ([]domainpost.ListItem, int64, error)
	GetUserPostsWithQuery(ctx context.Context, username string, page, limit int, orderBy, orderDirection, search string) ([]domainpost.ListItem, int64, error)
	GetUserComments(ctx context.Context, username string, page, limit int) ([]domaincomment.View, int64, error)
	GetSavedPosts(ctx context.Context, username string, currentUserID uint, page, limit int) ([]domainpost.ListItem, int64, error)
	GetUserOwnedCommunities(ctx context.Context, username string) ([]domaincommunity.Community, error)
	UpdateLastActiveAt(ctx context.Context, userID uint) error
	SavePost(ctx context.Context, userID, postID uint) error
	UnsavePost(ctx context.Context, userID, postID uint) error
	IsPostSaved(ctx context.Context, userID, postID uint) (bool, error)
	BatchCheckPostsSaved(ctx context.Context, userID uint, postIDs []uint) (map[uint]bool, error)
	AddFollow(ctx context.Context, followerID, followingID uint) error
	RemoveFollow(ctx context.Context, followerID, followingID uint) error
	GetFollowRecord(ctx context.Context, followerID, followingID uint) (*models.Follow, error)
	IsFollowing(ctx context.Context, followerID, followingID uint) (bool, error)
	GetFollowers(ctx context.Context, username string, page, limit int) ([]domainuser.Summary, int64, error)
	GetFollowing(ctx context.Context, username string, page, limit int) ([]domainuser.Summary, int64, error)
	GetFollowStats(ctx context.Context, userID uint) (*domainuser.FollowStats, error)
	UpdateFollowCounts(ctx context.Context, userID uint) error
}
