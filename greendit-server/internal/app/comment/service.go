// Package comment 提供评论相关的应用层服务（当前为仓储适配器的薄封装）
package comment

import (
	"context"

	domaincomment "greendit-server/internal/domain/comment"
	"greendit-server/internal/ports"
)

// service 是评论模块的应用层服务实现
type service struct {
	repo ports.CommentRepository
}

// NewService 创建新的评论应用层服务
func NewService(repo ports.CommentRepository) Service {
	return &service{repo: repo}
}

// CreateComment 创建评论，校验输入后委派仓储层持久化
func (s *service) CreateComment(ctx context.Context, input domaincomment.CreateInput) (uint, error) {
	if err := validateCreateInput(input); err != nil {
		return 0, err
	}
	return s.repo.CreateComment(ctx, input)
}

// GetCommentByID 根据评论 ID 获取评论详情
func (s *service) GetCommentByID(ctx context.Context, id uint) (*domaincomment.View, error) {
	return s.repo.GetCommentByID(ctx, id)
}

// GetCommentsByPostID 获取指定帖子的评论列表
func (s *service) GetCommentsByPostID(ctx context.Context, postID uint, page, limit int) ([]domaincomment.View, int64, error) {
	return s.repo.GetCommentsByPostID(ctx, postID, page, limit)
}

// GetCommentsByPostIDWithQuery 带排序、搜索条件获取帖子评论列表
func (s *service) GetCommentsByPostIDWithQuery(ctx context.Context, postID uint, page, limit int, orderBy, orderDirection, search string, viewerID *uint) ([]domaincomment.View, int64, error) {
	return s.repo.GetCommentsByPostIDWithQuery(ctx, postID, page, limit, orderBy, orderDirection, search, viewerID)
}

// UpdateComment 更新评论内容，校验输入后委派仓储层持久化
func (s *service) UpdateComment(ctx context.Context, commentID uint, userID uint, content string) error {
	if err := validateUpdateInput(content); err != nil {
		return err
	}
	return s.repo.UpdateComment(ctx, commentID, userID, content)
}

// DeleteComment 删除评论
func (s *service) DeleteComment(ctx context.Context, commentID uint, userID uint) error {
	return s.repo.DeleteComment(ctx, commentID, userID)
}

// BatchCheckCommentsVoteStatus 批量检查用户对评论的投票状态
func (s *service) BatchCheckCommentsVoteStatus(ctx context.Context, userID uint, commentIDs []uint) (map[uint]int, error) {
	return s.repo.BatchCheckCommentsVoteStatus(ctx, userID, commentIDs)
}
