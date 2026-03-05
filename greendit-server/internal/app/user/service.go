// Package user 提供用户相关的应用层服务（当前为仓储适配器的薄封装）
package user

import (
	"context"
	domaincomment "greendit-server/internal/domain/comment"
	domaincommunity "greendit-server/internal/domain/community"
	domainpost "greendit-server/internal/domain/post"
	domainuser "greendit-server/internal/domain/user"
	"greendit-server/internal/errx"
	"greendit-server/internal/ports"
)

// service 是用户模块的应用层服务实现
type service struct {
	repo ports.UserRepository
}

// NewService 创建新的用户应用层服务
func NewService(repo ports.UserRepository) Service {
	return &service{repo: repo}
}

// GetUserByUserName 根据用户名获取用户资料
func (s *service) GetUserByUsername(ctx context.Context, username string) (*domainuser.Profile, error) {
	return s.repo.GetUserByUsername(ctx, username)
}

// GetUserByID 根据用户 ID 获取用户资料
func (s *service) GetUserByID(ctx context.Context, id uint) (*domainuser.Profile, error) {
	return s.repo.GetUserByID(ctx, id)
}

// IsSystemAdmin 判断用户是否为系统管理员
func (s *service) IsSystemAdmin(ctx context.Context, userID uint) (bool, error) {
	role, err := s.repo.GetSystemRole(ctx, userID)
	if err != nil {
		return false, err
	}
	return role.IsAdmin(), nil
}

// UpdateProfile 更新用户资料
func (s *service) UpdateProfile(ctx context.Context, userID uint, updates map[string]interface{}) (*domainuser.Profile, error) {
	return s.repo.UpdateProfile(ctx, userID, updates)
}

// UpdatePrivacySettings 更新用户隐私设置
func (s *service) UpdatePrivacySettings(ctx context.Context, userID uint, req *domainuser.PrivacySettingsUpdate) (*domainuser.Profile, error) {
	return s.repo.UpdatePrivacySettings(ctx, userID, req)
}

// GetUserPosts 获取指定用户的帖子列表
func (s *service) GetUserPosts(ctx context.Context, username string, page, limit int) ([]domainpost.ListItem, int64, error) {
	return s.repo.GetUserPosts(ctx, username, page, limit)
}

// GetUserPostsWithQuery 带排序、搜索条件获取用户帖子列表
func (s *service) GetUserPostsWithQuery(ctx context.Context, username string, page, limit int, orderBy, orderDirection, search string) ([]domainpost.ListItem, int64, error) {
	return s.repo.GetUserPostsWithQuery(ctx, username, page, limit, orderBy, orderDirection, search)
}

// GetUserComments 获取指定用户的评论列表
func (s *service) GetUserComments(ctx context.Context, username string, page, limit int) ([]domaincomment.View, int64, error) {
	return s.repo.GetUserComments(ctx, username, page, limit)
}

// GetSavedPosts 获取用户收藏的帖子列表
func (s *service) GetSavedPosts(ctx context.Context, username string, currentUserID uint, page, limit int) ([]domainpost.ListItem, int64, error) {
	return s.repo.GetSavedPosts(ctx, username, currentUserID, page, limit)
}

// GetUserOwnedCommunities 获取用户拥有的社区列表
func (s *service) GetUserOwnedCommunities(ctx context.Context, username string) ([]domaincommunity.Community, error) {
	return s.repo.GetUserOwnedCommunities(ctx, username)
}

// UpdateLastActiveAt 更新用户最后活跃时间
func (s *service) UpdateLastActiveAt(ctx context.Context, userID uint) error {
	return s.repo.UpdateLastActiveAt(ctx, userID)
}

// SavePost 收藏帖子
func (s *service) SavePost(ctx context.Context, userID, postID uint) error {
	return s.repo.SavePost(ctx, userID, postID)
}

// UnsavePost 取消收藏帖子
func (s *service) UnsavePost(ctx context.Context, userID, postID uint) error {
	return s.repo.UnsavePost(ctx, userID, postID)
}

// IsPostSaved 检查帖子是否已被用户收藏
func (s *service) IsPostSaved(ctx context.Context, userID, postID uint) (bool, error) {
	return s.repo.IsPostSaved(ctx, userID, postID)
}

// BatchCheckPostsSaved 批量检查帖子是否已被用户收藏
func (s *service) BatchCheckPostsSaved(ctx context.Context, userID uint, postIDs []uint) (map[uint]bool, error) {
	return s.repo.BatchCheckPostsSaved(ctx, userID, postIDs)
}

// FollowUser 关注用户（计数更新在仓储事务内完成）
func (s *service) FollowUser(ctx context.Context, followerID, followingID uint) error {
	if followerID == followingID {
		return errx.NewValidationError("不能关注自己")
	}

	// 由仓储层事务保证幂等与计数一致性。
	if err := s.repo.AddFollow(ctx, followerID, followingID); err != nil {
		return err
	}

	return nil
}

// UnfollowUser 取消关注用户（计数更新在仓储事务内完成）
func (s *service) UnfollowUser(ctx context.Context, followerID, followingID uint) error {
	if followerID == followingID {
		return errx.NewValidationError("不能取消关注自己")
	}

	// 由仓储层事务保证存在性检查与计数一致性。
	if err := s.repo.RemoveFollow(ctx, followerID, followingID); err != nil {
		return err
	}

	return nil
}

// IsFollowing 检查是否已关注指定用户
func (s *service) IsFollowing(ctx context.Context, followerID, followingID uint) (bool, error) {
	return s.repo.IsFollowing(ctx, followerID, followingID)
}

// GetFollowers 获取用户的粉丝列表
func (s *service) GetFollowers(ctx context.Context, username string, page, limit int) ([]domainuser.Summary, int64, error) {
	return s.repo.GetFollowers(ctx, username, page, limit)
}

// GetFollowing 获取用户的关注列表
func (s *service) GetFollowing(ctx context.Context, username string, page, limit int) ([]domainuser.Summary, int64, error) {
	return s.repo.GetFollowing(ctx, username, page, limit)
}

// GetFollowStats 获取用户的关注/粉丝统计
func (s *service) GetFollowStats(ctx context.Context, userID uint) (*domainuser.FollowStats, error) {
	return s.repo.GetFollowStats(ctx, userID)
}

// UpdateFollowCounts 更新用户的关注/粉丝计数
func (s *service) UpdateFollowCounts(ctx context.Context, userID uint) error {
	return s.repo.UpdateFollowCounts(ctx, userID)
}
