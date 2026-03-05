// Package models 包含评论相关的数据模型定义
// 评论模型支持多级嵌套评论结构，用于实现Reddit风格的评论系统
package models

import (
	"errors"
	"time" // 时间处理包

	"gorm.io/gorm" // GORM ORM库
)

// Comment 评论数据模型结构体
// 该结构体定义了评论的所有字段、数据库约束和关联关系
// 支持嵌套评论功能，允许User回复其他评论
type Comment struct {
	// 基础字段
	ID      uint   `json:"id" gorm:"primaryKey"`                       // 评论唯一标识符（主键，自增）
	Content string `json:"content" gorm:"not null;type:varchar(2000)"` // 评论内容（必填，最大2000字符）
	Score   int    `json:"score" gorm:"default:0;index"`               // 评论得分（点赞数-点踩数，默认0，有索引用于排序）
	Depth   int    `json:"depth" gorm:"default:0;check:depth <= 10"`   // 评论深度（防止过深嵌套，最大10层）

	// 统计字段（缓存计算结果）
	Upvotes       int `json:"upvotes" gorm:"default:0"`        // 点赞数缓存
	Downvotes     int `json:"downvotes" gorm:"default:0"`      // 点踩数缓存
	ChildrenCount int `json:"children_count" gorm:"default:0"` // 子评论数量缓存

	// 关联外键（添加索引）
	UserID   uint  `json:"user_id" gorm:"not null;index:idx_user_created"` // 评论作者ID（外键，指向users表，用于用户评论列表）
	PostID   uint  `json:"post_id" gorm:"not null;index:idx_post_created"` // 所属帖子ID（外键，指向posts表，用于帖子评论列表）
	ParentID *uint `json:"parent_id" gorm:"index"`                         // 父评论ID（可选，用于嵌套评论，null表示顶级评论，有索引用于子评论查询）

	// 状态字段
	IsEdited  bool `json:"is_edited" gorm:"default:false"`  // 是否已编辑
	IsDeleted bool `json:"is_deleted" gorm:"default:false"` // 是否已删除（软删除标记）

	// Bot 回复字段
	IsBotReply       bool   `json:"is_bot_reply" gorm:"default:false;index"`                          // 是否为机器人回复
	TriggerCommentID *uint  `json:"trigger_comment_id,omitempty" gorm:"index"`                        // 触发此回复的评论ID
	AIProvider       string `json:"ai_provider,omitempty" gorm:"column:ai_provider;type:varchar(50)"` // AI提供商
	AIModel          string `json:"ai_model,omitempty" gorm:"column:ai_model;type:varchar(100)"`      // AI模型
	AITokensUsed     int    `json:"ai_tokens_used,omitempty" gorm:"column:ai_tokens_used;default:0"`  // Token消耗

	// 时间戳字段
	CreatedAt time.Time      `json:"created_at" gorm:"index:idx_user_created,idx_post_created"` // 评论创建时间（自动设置，复合索引）
	UpdatedAt time.Time      `json:"updated_at"`                                                // 评论最后修改时间（自动更新）
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`                                            // 软删除时间戳（删除时设置，不在JSON中返回）

	// 关联关系（数据库外键关联）(指针类型避免循环引用)
	User     *User      `json:"user,omitempty" gorm:"foreignKey:UserID"`       // 评论作者信息（一对一关联）
	Post     *Post      `json:"post,omitempty" gorm:"foreignKey:PostID"`       // 所属帖子信息（多对一关联）
	Parent   *Comment   `json:"parent,omitempty" gorm:"foreignKey:ParentID"`   // 父评论信息（可选，用于嵌套结构）
	Children []*Comment `json:"children,omitempty" gorm:"foreignKey:ParentID"` // 子评论列表（一对多关联，获取回复）
	Votes    []*Vote    `json:"votes,omitempty" gorm:"foreignKey:CommentID"`   // 该评论的所有投票记录（一对多关联）
}

// GetUpvotes 获取评论的点赞数
// 该方法遍历评论的所有投票记录，统计点赞数量
// 返回值：int - 该评论获得的点赞总数
func (c *Comment) GetUpvotes() int {
	count := 0
	// 遍历所有投票记录
	for _, vote := range c.Votes {
		if vote.IsUpvote { // 如果是点赞投票
			count++
		}
	}
	return count
}

// GetDownvotes 获取评论的点踩数
// 该方法遍历评论的所有投票记录，统计点踩数量
// 返回值：int - 该评论获得的点踩总数
func (c *Comment) GetDownvotes() int {
	count := 0
	// 遍历所有投票记录
	for _, vote := range c.Votes {
		if !vote.IsUpvote { // 如果是点踩投票
			count++
		}
	}
	return count
}

// BeforeCreate GORM钩子，在创建评论前自动计算深度
func (c *Comment) BeforeCreate(tx *gorm.DB) error {
	// 如果不是回复评论（顶级评论），深度为0
	if c.ParentID == nil {
		c.Depth = 0
		return nil
	}

	if c.Depth > 0 {
		return nil
	}

	// 查找父评论获取其深度
	var parent Comment
	if err := tx.First(&parent, *c.ParentID).Error; err != nil {
		return errors.New("父评论不存在")
	}

	// 检查深度限制
	if parent.Depth >= 10 {
		return errors.New("评论嵌套层数过深，最多支持10层")
	}

	// 设置当前评论深度为父评论深度+1
	c.Depth = parent.Depth + 1
	return nil
}
