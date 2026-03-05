// Package notification 提供通知相关的应用层服务与用例实现
package notification

import (
	"context"

	domainnotification "greendit-server/internal/domain/notification"
)

// Service 定义通知模块的应用层接口
type Service interface {
	CreateNotification(ctx context.Context, notification *domainnotification.Notification) error
	GetNotificationByID(ctx context.Context, id uint, userID uint) (*domainnotification.Notification, error)
	UpdateNotification(ctx context.Context, notification *domainnotification.Notification) error
	DeleteNotification(ctx context.Context, notificationID uint, userID uint) error
	GetUserNotifications(ctx context.Context, userID uint, page, limit int) ([]domainnotification.Notification, int64, error)
	GetUnreadNotifications(ctx context.Context, userID uint, limit int) ([]domainnotification.Notification, error)
	GetNotificationsByType(ctx context.Context, userID uint, notificationType domainnotification.NotificationType, page, limit int) ([]domainnotification.Notification, int64, error)
	MarkAsRead(ctx context.Context, notificationID uint, userID uint) error
	MarkAllAsRead(ctx context.Context, userID uint) error
	GetUnreadCount(ctx context.Context, userID uint) (int64, error)
	BulkMarkAsRead(ctx context.Context, notificationIDs []uint, userID uint) error
	BulkDelete(ctx context.Context, notificationIDs []uint, userID uint) error
	CreateSystemNotification(ctx context.Context, userID uint, title, content string, metadata map[string]interface{}) error
	CreatePostNotification(ctx context.Context, userID uint, postID uint, notificationType domainnotification.NotificationType, content string) error
	CreateCommentNotification(ctx context.Context, userID uint, commentID uint, postID uint, content string) error
	CreateVoteNotification(ctx context.Context, userID uint, relatedID uint, notificationType domainnotification.NotificationType, content string) error
	BroadcastNotification(ctx context.Context, title, content string, notificationType domainnotification.NotificationType, metadata map[string]interface{}) error
	BroadcastToUsers(ctx context.Context, userIDs []uint, title, content string, notificationType domainnotification.NotificationType) error
	GetNotificationSettings(ctx context.Context, userID uint) (map[string]bool, error)
	UpdateNotificationSettings(ctx context.Context, userID uint, settings map[string]bool) error
	DeleteOldNotifications(ctx context.Context, days int) error
	GetNotificationStats(ctx context.Context, userID uint) (map[string]int64, error)
	PushPendingNotifications(ctx context.Context, userID uint) error
}
