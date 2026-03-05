// Package notification 定义通知相关的领域类型
package notification

import "time"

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

// Notification类型别名（兼容旧代码）
const (
	// TypeSystem 系统类型枚举值
	TypeSystem = NotificationTypeSystem
	// TypeNewPost 创建帖子类型枚举值
	TypeNewPost = NotificationTypeNewPost
	// TypeNewComment 创建评论类型枚举值
	TypeNewComment = NotificationTypeNewComment
	// TypePostVote 帖子投票类型枚举值
	TypePostVote = NotificationTypePostVote
	// TypeCommentVote 评论投票类型枚举值
	TypeCommentVote = NotificationTypeCommentVote
	// TypeWelcome 欢迎通知类型枚举值
	TypeWelcome = NotificationTypeWelcome
	// TypeModeration 审核通知类型枚举值
	TypeModeration = NotificationTypeModeration
)

// Notification优先级常量
const (
	// PriorityHigh 高优先级通知
	PriorityHigh = 2 // 高优先级
	// PriorityNormal 普通优先级通知
	PriorityNormal = 0 // 普通优先级
	// PriorityLow 低优先级通知
	PriorityLow = -2 // 低优先级
)

// Notification 通知领域实体
type Notification struct {
	ID               uint                   // 通知ID
	UserID           uint                   // 接收用户ID
	Type             NotificationType       // 通知类型
	Title            string                 // 通知标题
	Content          string                 // 通知内容
	Metadata         map[string]interface{} // 扩展元数据
	RelatedPostID    *uint                  // 相关帖子ID
	RelatedCommentID *uint                  // 相关评论ID
	IsRead           bool                   // 是否已读
	IsPushed         bool                   // 是否已推送
	Priority         int                    // 优先级
	CreatedAt        time.Time              // 创建时间
	ReadAt           *time.Time             // 阅读时间
}
