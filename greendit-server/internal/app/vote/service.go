// Package vote 提供投票相关的应用层服务（当前为仓储适配器的薄封装）
package vote

import (
	"context"

	domainvote "greendit-server/internal/domain/vote"
	"greendit-server/internal/ports"
)

// service 是投票模块的应用层服务实现
type service struct {
	repo ports.VoteRepository
}

// NewService 创建新的投票应用层服务
func NewService(repo ports.VoteRepository) Service {
	return &service{repo: repo}
}

// VotePost 对帖子投票
func (s *service) VotePost(ctx context.Context, userID, postID uint, voteType int) (*domainvote.Result, error) {
	return s.repo.VotePost(ctx, userID, postID, voteType)
}

// VoteComment 对评论投票
func (s *service) VoteComment(ctx context.Context, userID, commentID uint, voteType int) (*domainvote.Result, error) {
	return s.repo.VoteComment(ctx, userID, commentID, voteType)
}

// GetUserVoteOnPost 获取用户对帖子的投票状态
func (s *service) GetUserVoteOnPost(ctx context.Context, userID, postID uint) (domainvote.UserVoteStatus, error) {
	return s.repo.GetUserVoteOnPost(ctx, userID, postID)
}

// GetUserVoteOnComment 获取用户对评论的投票状态
func (s *service) GetUserVoteOnComment(ctx context.Context, userID, commentID uint) (domainvote.UserVoteStatus, error) {
	return s.repo.GetUserVoteOnComment(ctx, userID, commentID)
}

// BatchGetUserVotesOnPosts 批量获取用户对帖子的投票状态
func (s *service) BatchGetUserVotesOnPosts(ctx context.Context, userID uint, postIDs []uint) (map[uint]domainvote.UserVoteStatus, error) {
	return s.repo.BatchGetUserVotesOnPosts(ctx, userID, postIDs)
}

// RemoveVote 移除投票
func (s *service) RemoveVote(ctx context.Context, userID uint, postID, commentID *uint) error {
	return s.repo.RemoveVote(ctx, userID, postID, commentID)
}

// Shutdown 优雅关闭投票服务
func (s *service) Shutdown(ctx context.Context) error {
	return s.repo.Shutdown(ctx)
}
