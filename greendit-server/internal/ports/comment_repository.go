package ports

import (
	"context"

	domaincomment "greendit-server/internal/domain/comment"
)

// CommentRepository 定义评论相关的数据访问接口（由适配器实现）
type CommentRepository interface {
	CreateComment(ctx context.Context, input domaincomment.CreateInput) (uint, error)
	GetCommentByID(ctx context.Context, id uint) (*domaincomment.View, error)
	GetCommentsByPostID(ctx context.Context, postID uint, page, limit int) ([]domaincomment.View, int64, error)
	GetCommentsByPostIDWithQuery(ctx context.Context, postID uint, page, limit int, orderBy, orderDirection, search string, viewerID *uint) ([]domaincomment.View, int64, error)
	UpdateComment(ctx context.Context, commentID uint, userID uint, content string) error
	DeleteComment(ctx context.Context, commentID uint, userID uint) error
	BatchCheckCommentsVoteStatus(ctx context.Context, userID uint, commentIDs []uint) (map[uint]int, error)
}
