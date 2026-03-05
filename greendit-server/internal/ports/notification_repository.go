package ports

import (
	"context"

	domainnotification "greendit-server/internal/domain/notification"
)

// NotificationRepository 定义通知相关的数据访问接口（由适配器实现）
type NotificationRepository interface {
	// 基础持久化
	CreateNotification(ctx context.Context, notification *domainnotification.Notification) error
	GetNotificationByID(ctx context.Context, id uint, userID uint) (*domainnotification.Notification, error)
	UpdateNotification(ctx context.Context, notification *domainnotification.Notification) error
	DeleteNotification(ctx context.Context, notificationID uint, userID uint) error

	// 查询与列表
	GetUserNotifications(ctx context.Context, userID uint, page, limit int) ([]domainnotification.Notification, int64, error)
	GetUnreadNotifications(ctx context.Context, userID uint, limit int) ([]domainnotification.Notification, error)
	GetNotificationsByType(ctx context.Context, userID uint, notificationType domainnotification.NotificationType, page, limit int) ([]domainnotification.Notification, int64, error)

	// 状态变更
	MarkAsRead(ctx context.Context, notificationID uint, userID uint) error
	MarkAllAsRead(ctx context.Context, userID uint) error
	BulkMarkAsRead(ctx context.Context, notificationIDs []uint, userID uint) error
	BulkDelete(ctx context.Context, notificationIDs []uint, userID uint) error

	// 设置与统计
	GetUnreadCount(ctx context.Context, userID uint) (int64, error)
	GetNotificationSettings(ctx context.Context, userID uint) (map[string]bool, error)
	UpdateNotificationSettings(ctx context.Context, userID uint, settings map[string]bool) error
	GetNotificationStats(ctx context.Context, userID uint) (map[string]int64, error)

	// 清理
	DeleteOldNotifications(ctx context.Context, days int) error

	// 快捷Notification创建 (同步降级用)
	CreateVoteNotificationSync(ctx context.Context, voterID, targetUserID, postID, commentID uint, isUpvote bool, postTitle string) error
	CreateCommentNotificationSync(ctx context.Context, commenterID, targetUserID, commentID, postID uint, parentID *uint, content, postTitle, notificationType string) error

	// Offline推送支持
	PushPendingNotifications(ctx context.Context, userID uint) error

	// 广播能力
	BroadcastNotification(ctx context.Context, title, content string, notificationType domainnotification.NotificationType, metadata map[string]interface{}) error
	BroadcastToUsers(ctx context.Context, userIDs []uint, title, content string, notificationType domainnotification.NotificationType) error
}
