// Package dto 评论相关的数据传输对象
package dto

import (
	domaincomment "greendit-server/internal/domain/comment"
	"greendit-server/internal/models"
)

// CreateCommentRequest 创建评论请求结构体
// 定义创建评论时需要提供的数据
type CreateCommentRequest struct {
	Content  string `json:"content" binding:"required,min=1,max=2000" example:"This is a great post!"` // 评论内容（必填，最大2000字符）
	ParentID *uint  `json:"parent_id,omitempty" example:"123"`                                         // 父评论ID（可选，用于回复评论）
}

// UpdateCommentRequest 更新评论请求结构体
// 定义更新评论时可以修改的字段
type UpdateCommentRequest struct {
	Content string `json:"content" binding:"required,min=1,max=2000" example:"Updated comment content"` // 评论内容（必填，最大2000字符）
}

// CommentDTO 评论数据传输对象
// 用于API响应，包含评论的基本信息和关联数据
type CommentDTO struct {
	ID         uint   `json:"id"`           // 评论ID
	Content    string `json:"content"`      // 评论内容
	Score      int    `json:"score"`        // 评论得分
	Depth      int    `json:"depth"`        // 评论深度
	Upvotes    int    `json:"upvotes"`      // 点赞数
	Downvotes  int    `json:"downvotes"`    // 点踩数
	UserVote   int    `json:"user_vote"`    // 当前用户的投票状态
	UserID     uint   `json:"user_id"`      // 评论者ID
	PostID     uint   `json:"post_id"`      // 帖子ID
	ParentID   *uint  `json:"parent_id"`    // 父评论ID
	IsEdited   bool   `json:"is_edited"`    // 是否已编辑
	IsDeleted  bool   `json:"is_deleted"`   // 是否已删除
	IsBotReply bool   `json:"is_bot_reply"` // 是否为机器人回复
	CreatedAt  string `json:"created_at"`   // 创建时间
	UpdatedAt  string `json:"updated_at"`   // 更新时间

	// 关联信息
	User *UserSummaryDTO `json:"user,omitempty"` // 评论者信息
	Post *PostSummaryDTO `json:"post,omitempty"` // 帖子信息
}

// PostSummaryDTO 帖子摘要数据传输对象
type PostSummaryDTO struct {
	ID    uint   `json:"id"`    // 帖子ID
	Title string `json:"title"` // 帖子标题
}

// ToCommentDTOFromView 将domaincomment.View转换为CommentDTO
func ToCommentDTOFromView(view domaincomment.View) CommentDTO {
	dto := CommentDTO{
		ID:         view.ID,
		Content:    view.Content,
		Score:      view.Score,
		Depth:      view.Depth,
		Upvotes:    view.Upvotes,
		Downvotes:  view.Downvotes,
		UserVote:   view.UserVote,
		UserID:     view.UserID,
		PostID:     view.PostID,
		ParentID:   view.ParentID,
		IsEdited:   view.IsEdited,
		IsDeleted:  view.IsDeleted,
		IsBotReply: view.IsBotReply,
		CreatedAt:  view.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt:  view.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if view.User != nil {
		dto.User = &UserSummaryDTO{
			ID:         view.User.ID,
			Username:   view.User.Username,
			Avatar:     view.User.Avatar,
			Karma:      view.User.Karma,
			IsVerified: view.User.IsVerified,
			IsBot:      view.User.IsBot,
		}
	}

	if view.Post != nil {
		dto.Post = &PostSummaryDTO{
			ID:    view.Post.ID,
			Title: view.Post.Title,
		}
	}

	return dto
}

// ToCommentDTOsFromView 批量转换评论视图
func ToCommentDTOsFromView(views []domaincomment.View) []CommentDTO {
	result := make([]CommentDTO, len(views))
	for i, view := range views {
		result[i] = ToCommentDTOFromView(view)
	}
	return result
}

// ToCommentDTO 将models.Comment转换为CommentDTO
func ToCommentDTO(comment models.Comment, userVote int) CommentDTO {
	dto := CommentDTO{
		ID:        comment.ID,
		Content:   comment.Content,
		Score:     comment.Score,
		Depth:     comment.Depth,
		Upvotes:   comment.Upvotes,
		Downvotes: comment.Downvotes,
		UserVote:  userVote,
		UserID:    comment.UserID,
		PostID:    comment.PostID,
		ParentID:  comment.ParentID,
		IsEdited:  comment.IsEdited,
		IsDeleted: comment.IsDeleted,
		CreatedAt: comment.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		UpdatedAt: comment.UpdatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	// 转换User关联
	if comment.User != nil {
		dto.User = &UserSummaryDTO{
			ID:       comment.User.ID,
			Username: comment.User.Username,
			Avatar:   comment.User.Avatar,
			Karma:    comment.User.Karma,
		}
	}

	// 转换Post关联
	if comment.Post != nil {
		dto.Post = &PostSummaryDTO{
			ID:    comment.Post.ID,
			Title: comment.Post.Title,
		}
	}

	return dto
}
