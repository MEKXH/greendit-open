// Package vote 提供投票相关的应用层服务与用例实现
package vote

import (
	"context"

	domainvote "greendit-server/internal/domain/vote"
)

// Service 定义投票模块的应用层接口
type Service interface {
	// VotePost 对帖子投票（赞/踩）
	VotePost(ctx context.Context, userID, postID uint, voteType int) (*domainvote.Result, error)
	// VoteComment 对评论投票（赞/踩）
	VoteComment(ctx context.Context, userID, commentID uint, voteType int) (*domainvote.Result, error)
	// GetUserVoteOnPost 获取用户对帖子的投票状态
	GetUserVoteOnPost(ctx context.Context, userID, postID uint) (domainvote.UserVoteStatus, error)
	// GetUserVoteOnComment 获取用户对评论的投票状态
	GetUserVoteOnComment(ctx context.Context, userID, commentID uint) (domainvote.UserVoteStatus, error)
	// BatchGetUserVotesOnPosts 批量获取用户对帖子的投票状态
	BatchGetUserVotesOnPosts(ctx context.Context, userID uint, postIDs []uint) (map[uint]domainvote.UserVoteStatus, error)
	// RemoveVote 移除投票
	RemoveVote(ctx context.Context, userID uint, postID, commentID *uint) error
	// Shutdown 优雅关闭投票服务
	Shutdown(ctx context.Context) error
}
