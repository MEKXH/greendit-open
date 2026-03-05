package ports

import (
	"context"

	domainvote "greendit-server/internal/domain/vote"
)

// VoteRepository 定义投票相关的数据访问接口（由适配器实现）
type VoteRepository interface {
	VotePost(ctx context.Context, userID, postID uint, voteType int) (*domainvote.Result, error)
	VoteComment(ctx context.Context, userID, commentID uint, voteType int) (*domainvote.Result, error)
	GetUserVoteOnPost(ctx context.Context, userID, postID uint) (domainvote.UserVoteStatus, error)
	GetUserVoteOnComment(ctx context.Context, userID, commentID uint) (domainvote.UserVoteStatus, error)
	BatchGetUserVotesOnPosts(ctx context.Context, userID uint, postIDs []uint) (map[uint]domainvote.UserVoteStatus, error)
	RemoveVote(ctx context.Context, userID uint, postID, commentID *uint) error
	Shutdown(ctx context.Context) error
}
