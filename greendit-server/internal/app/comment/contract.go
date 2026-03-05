// Package comment 提供评论相关的应用层服务与用例实现
package comment

import (
	"context"

	domaincomment "greendit-server/internal/domain/comment"
)

// Service 定义评论模块的应用层接口
type Service interface {
	// CreateComment 创建评论
	CreateComment(ctx context.Context, input domaincomment.CreateInput) (uint, error)
	// GetCommentByID 根据评论 ID 获取评论详情
	GetCommentByID(ctx context.Context, id uint) (*domaincomment.View, error)
	// GetCommentsByPostID 获取指定帖子的评论列表（分页）
	GetCommentsByPostID(ctx context.Context, postID uint, page, limit int) ([]domaincomment.View, int64, error)
	// GetCommentsByPostIDWithQuery 带排序、搜索条件获取帖子评论列表
	GetCommentsByPostIDWithQuery(ctx context.Context, postID uint, page, limit int, orderBy, orderDirection, search string, viewerID *uint) ([]domaincomment.View, int64, error)
	// UpdateComment 更新评论内容
	UpdateComment(ctx context.Context, commentID uint, userID uint, content string) error
	// DeleteComment 删除评论
	DeleteComment(ctx context.Context, commentID uint, userID uint) error
	// BatchCheckCommentsVoteStatus 批量检查用户对评论的投票状态
	BatchCheckCommentsVoteStatus(ctx context.Context, userID uint, commentIDs []uint) (map[uint]int, error)
}
