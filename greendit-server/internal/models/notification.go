// Package models 包含通知相关的数据模型定义
package models

import (
	"time"

	"gorm.io/gorm"
)

// NotificationType 通知类型枚举
type NotificationType string

const (
	// NotificationTypeSystem 通知系统类型枚举值
	NotificationTypeSystem NotificationType = "system" // 系统通知
	// NotificationTypeNewPost 通知创建帖子类型枚举值
	NotificationTypeNewPost NotificationType = "new_post" // 新帖子通知
	// NotificationTypeNewComment 通知创建评论类型枚举值
	NotificationTypeNewComment NotificationType = "new_comment" // 新评论通知
	// NotificationTypePostVote 通知帖子投票类型枚举值
	NotificationTypePostVote NotificationType = "post_vote" // 帖子投票通知
	// NotificationTypeCommentVote 通知评论投票类型枚举值
	NotificationTypeCommentVote NotificationType = "comment_vote" // 评论投票通知
	// NotificationTypeWelcome 欢迎通知类型枚举值
	NotificationTypeWelcome NotificationType = "welcome" // 欢迎通知
	// NotificationTypeModeration 审核通知类型枚举值
	NotificationTypeModeration NotificationType = "moderation" // 审核通知
)

// Notification 通知数据模型结构体
type Notification struct {
	ID     uint             `json:"id" gorm:"primaryKey"`
	UserID uint             `json:"user_id" gorm:"not null;index"`
	Type   NotificationType `json:"type" gorm:"not null;type:varchar(20);index"`

	// NotificationContent
	Title   string `json:"title" gorm:"not null;type:varchar(200)"`
	Content string `json:"content" gorm:"not null;type:text"`

	// 元数据和关联
	Metadata         string `json:"metadata,omitempty" gorm:"type:text"`
	RelatedPostID    *uint  `json:"related_post_id,omitempty"`
	RelatedCommentID *uint  `json:"related_comment_id,omitempty"`

	// 状态和优先级
	IsRead   bool `json:"is_read" gorm:"default:false;index"`
	IsPushed bool `json:"is_pushed" gorm:"default:false;index"` // 是否已通过 WebSocket 推送
	Priority int  `json:"priority" gorm:"default:0;index"`

	// 时间戳
	CreatedAt time.Time      `json:"created_at" gorm:"index"`
	ReadAt    *time.Time     `json:"read_at,omitempty"`
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`

	// 关联关系
	User           *User    `json:"user,omitempty" gorm:"foreignKey:UserID"`
	RelatedPost    *Post    `json:"related_post,omitempty" gorm:"foreignKey:RelatedPostID"`
	RelatedComment *Comment `json:"related_comment,omitempty" gorm:"foreignKey:RelatedCommentID"`
}

// TableName 指定表名
func (Notification) TableName() string {
	return "notifications"
}

// MarkAsRead 标记通知为已读
func (n *Notification) MarkAsRead() {
	if !n.IsRead {
		n.IsRead = true
		now := time.Now()
		n.ReadAt = &now
	}
}

// IsHighPriority 检查是否为高优先级通知
func (n *Notification) IsHighPriority() bool {
	return n.Priority > 0
}

// IsSystemNotification 检查是否为系统通知
func (n *Notification) IsSystemNotification() bool {
	return n.Type == NotificationTypeSystem || n.Type == NotificationTypeWelcome || n.Type == NotificationTypeModeration
}

// SetPriority 设置通知优先级
func (n *Notification) SetPriority(priority int) {
	if priority > 2 {
		priority = 2
	} else if priority < -2 {
		priority = -2
	}
	n.Priority = priority
}

// GetAge 获取通知的年龄（距离创建时间）
func (n *Notification) GetAge() time.Duration {
	return time.Since(n.CreatedAt)
}
