// Package models 包含投票相关的数据模型定义
// 投票模型用于实现Reddit风格的点赞/点踩系统，支持对Post和评论进行投票
package models

import (
	"errors" // 错误处理包
	"fmt"    // 格式化输出包
	"time"   // 时间处理包

	"gorm.io/gorm" // GORM ORM库
)

// Vote 投票数据模型结构体
// 该结构体定义了User对Post或评论的投票记录
// 每个User对每个Post/评论只能投一票（点赞或点踩）
type Vote struct {
	// 基础字段
	ID        uint  `json:"id" gorm:"primaryKey"`                                                   // 投票唯一标识符（主键，自增）
	UserID    uint  `json:"user_id" gorm:"not null;index:idx_user_post_vote,idx_user_comment_vote"` // 投票用户ID（外键，指向users表，复合索引）
	PostID    *uint `json:"post_id" gorm:"index:idx_user_post_vote,idx_post_votes"`                 // 被投票的帖子ID（可选，与CommentID互斥，复合索引）
	CommentID *uint `json:"comment_id" gorm:"index:idx_user_comment_vote,idx_comment_votes"`        // 被投票的评论ID（可选，与PostID互斥，复合索引）
	IsUpvote  bool  `json:"is_upvote" gorm:"not null"`                                              // 投票类型：true=点赞，false=点踩

	// 时间戳字段
	CreatedAt time.Time      `json:"created_at" gorm:"index"` // 投票创建时间（自动设置，有索引用于时间排序）
	UpdatedAt time.Time      `json:"updated_at"`              // 投票修改时间（用户修改投票时更新）
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`          // 软删除时间戳（撤销投票时设置）

	// 关联关系（数据库外键关联）
	User    *User    `json:"user,omitempty" gorm:"foreignKey:UserID"`       // 投票用户信息（多对一关联）
	Post    *Post    `json:"post,omitempty" gorm:"foreignKey:PostID"`       // 被投票的帖子信息（可选，多对一关联）
	Comment *Comment `json:"comment,omitempty" gorm:"foreignKey:CommentID"` // 被投票的评论信息（可选，多对一关联）
}

// TableName 设置表名为votes并添加唯一约束
// 注意：在生产环境中，需要通过SQL添加部分唯一约束：
// CREATE UNIQUE INDEX idx_unique_user_post_vote ON votes (user_id, post_id) WHERE post_id IS NOT NULL;
// CREATE UNIQUE INDEX idx_unique_user_comment_vote ON votes (user_id, comment_id) WHERE comment_id IS NOT NULL;
func (Vote) TableName() string {
	return "votes"
}

// BeforeCreate GORM钩子方法：在创庺投票记录前执行数据验证
// 该方法确保一票只能投给Post或评论中的一个，并检查重复投票
// 这是业务Rules约束，防止Invalid的投票记录
// 参数：tx - GORM数据库事务对象
// 返回：error - 验证失败时返回错误，成功时返回nil
func (v *Vote) BeforeCreate(tx *gorm.DB) error {
	// 验证投票目标：必须且仅能指定PostID或评论ID中的一个
	if (v.PostID == nil && v.CommentID == nil) || (v.PostID != nil && v.CommentID != nil) {
		return errors.New("vote must target either a post or a comment, not both or neither")
	}

	// 检查User是否已经对该Post或评论投过票（防重复投票）
	var existingVote Vote
	var query *gorm.DB

	if v.PostID != nil {
		// 检查Post投票
		query = tx.Where("user_id = ? AND post_id = ?", v.UserID, *v.PostID)
	} else {
		// 检查评论投票
		query = tx.Where("user_id = ? AND comment_id = ?", v.UserID, *v.CommentID)
	}

	if err := query.First(&existingVote).Error; err == nil {
		// 如果找到了已存在的投票，返回友好的错误信息
		targetType := "post"
		if v.CommentID != nil {
			targetType = "comment"
		}
		return fmt.Errorf("user has already voted on this %s", targetType)
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		// 如果不是"记录未找到"错误，说明查询出现了其他问题
		return fmt.Errorf("failed to check existing vote: %w", err)
	}

	return nil
}

// BeforeUpdate GORM钩子方法：在更新投票记录前执行数据验证
// 该方法确保更新时也遵循业务Rules，但不检查重复投票（因为是更新现有记录）
// 返回：error - 验证失败时返回错误，成功时返回nil
func (v *Vote) BeforeUpdate(*gorm.DB) error {
	// 验证投票目标：必须且仅能指定PostID或评论ID中的一个
	if (v.PostID == nil && v.CommentID == nil) || (v.PostID != nil && v.CommentID != nil) {
		return errors.New("vote must target either a post or a comment, not both or neither")
	}
	return nil
}

// GetTargetType 获取投票目标类型
// 返回 "post"、"comment" 或 "unknown"
func (v *Vote) GetTargetType() string {
	if v.PostID != nil {
		return "post"
	}
	if v.CommentID != nil {
		return "comment"
	}
	return "unknown"
}

// GetTargetID 获取投票目标ID
// 返回被投票的Post或评论的ID，如果都为Empty则返回0
func (v *Vote) GetTargetID() uint {
	if v.PostID != nil {
		return *v.PostID
	}
	if v.CommentID != nil {
		return *v.CommentID
	}
	return 0
}

// IsPost 检查是否为帖子投票
func (v *Vote) IsPost() bool {
	return v.PostID != nil
}

// IsComment 检查是否为评论投票
func (v *Vote) IsComment() bool {
	return v.CommentID != nil
}

// GetVoteTypeString 获取投票类型的字符串
func (v *Vote) GetVoteTypeString() string {
	if v.IsUpvote {
		return "upvote"
	}
	return "downvote"
}

// ToggleVote 切换投票类型（点赞变点踩，点踩变点赞）
func (v *Vote) ToggleVote() {
	v.IsUpvote = !v.IsUpvote
}

// String 实现Stringer接口，用于调试和日志
func (v *Vote) String() string {
	targetType := v.GetTargetType()
	targetID := v.GetTargetID()
	voteType := v.GetVoteTypeString()

	return fmt.Sprintf("Vote{ID:%d, UserID:%d, %s:%d, Type:%s}",
		v.ID, v.UserID, targetType, targetID, voteType)
}
