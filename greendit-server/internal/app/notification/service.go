// Package notification 提供通知相关的应用层服务（当前为仓储适配器的薄封装）
package notification

import (
	"context"

	domainnotification "greendit-server/internal/domain/notification"
	"greendit-server/internal/ports"
)

// service 是通知模块的应用层服务实现
type service struct {
	repo ports.NotificationRepository
}

// NewService 创建新的通知应用层服务
func NewService(repo ports.NotificationRepository) Service {
	return &service{
		repo: repo,
	}
}

// CreateNotification 创建通知校验输入 → 优先级钳位 → 持久化
func (s *service) CreateNotification(ctx context.Context, notification *domainnotification.Notification) error {
	if err := validateNotification(notification); err != nil {
		return err
	}
	notification.ApplyPriorityClamp()

	// 1. 持久化
	if err := s.repo.CreateNotification(ctx, notification); err != nil {
		return err
	}

	return nil
}

// GetNotificationByID 根据通知 ID 获取通知详情
func (s *service) GetNotificationByID(ctx context.Context, id uint, userID uint) (*domainnotification.Notification, error) {
	return s.repo.GetNotificationByID(ctx, id, userID)
}

// UpdateNotification 更新通知校验输入 → 优先级钳位 → 持久化
func (s *service) UpdateNotification(ctx context.Context, notification *domainnotification.Notification) error {
	if err := validateNotification(notification); err != nil {
		return err
	}
	notification.ApplyPriorityClamp()
	return s.repo.UpdateNotification(ctx, notification)
}

// DeleteNotification 删除通知
func (s *service) DeleteNotification(ctx context.Context, notificationID uint, userID uint) error {
	return s.repo.DeleteNotification(ctx, notificationID, userID)
}

// GetUserNotifications 获取用户的通知列表
func (s *service) GetUserNotifications(ctx context.Context, userID uint, page, limit int) ([]domainnotification.Notification, int64, error) {
	return s.repo.GetUserNotifications(ctx, userID, page, limit)
}

// GetUnreadNotifications 获取用户的未读通知列表
func (s *service) GetUnreadNotifications(ctx context.Context, userID uint, limit int) ([]domainnotification.Notification, error) {
	return s.repo.GetUnreadNotifications(ctx, userID, limit)
}

// GetNotificationsByType 按通知类型获取通知列表
func (s *service) GetNotificationsByType(ctx context.Context, userID uint, notificationType domainnotification.NotificationType, page, limit int) ([]domainnotification.Notification, int64, error) {
	return s.repo.GetNotificationsByType(ctx, userID, notificationType, page, limit)
}

// MarkAsRead 将单条通知标记为已读
func (s *service) MarkAsRead(ctx context.Context, notificationID uint, userID uint) error {
	return s.repo.MarkAsRead(ctx, notificationID, userID)
}

// MarkAllAsRead 将用户所有通知标记为已读
func (s *service) MarkAllAsRead(ctx context.Context, userID uint) error {
	return s.repo.MarkAllAsRead(ctx, userID)
}

// GetUnreadCount 获取用户未读通知数量
func (s *service) GetUnreadCount(ctx context.Context, userID uint) (int64, error) {
	return s.repo.GetUnreadCount(ctx, userID)
}

// BulkMarkAsRead 批量标记通知为已读
func (s *service) BulkMarkAsRead(ctx context.Context, notificationIDs []uint, userID uint) error {
	return s.repo.BulkMarkAsRead(ctx, notificationIDs, userID)
}

// BulkDelete 批量删除通知
func (s *service) BulkDelete(ctx context.Context, notificationIDs []uint, userID uint) error {
	return s.repo.BulkDelete(ctx, notificationIDs, userID)
}

// CreateSystemNotification 创建系统通知
func (s *service) CreateSystemNotification(ctx context.Context, userID uint, title, content string, metadata map[string]interface{}) error {
	notification := &domainnotification.Notification{
		UserID:   userID,
		Title:    title,
		Content:  content,
		Type:     domainnotification.TypeSystem,
		Priority: domainnotification.PriorityHigh,
		Metadata: metadata,
	}
	return s.CreateNotification(ctx, notification)
}

// CreatePostNotification 创建帖子相关通知
func (s *service) CreatePostNotification(ctx context.Context, userID uint, postID uint, notificationType domainnotification.NotificationType, content string) error {
	notification := &domainnotification.Notification{
		UserID:   userID,
		Title:    "帖子相关通知",
		Content:  content,
		Type:     notificationType,
		Priority: domainnotification.PriorityNormal,
		Metadata: map[string]interface{}{"post_id": postID},
	}
	return s.CreateNotification(ctx, notification)
}

// CreateCommentNotification 创建评论相关通知
func (s *service) CreateCommentNotification(ctx context.Context, userID uint, commentID uint, postID uint, content string) error {
	notification := &domainnotification.Notification{
		UserID:   userID,
		Title:    "评论相关通知",
		Content:  content,
		Type:     domainnotification.TypeNewComment,
		Priority: domainnotification.PriorityNormal,
		Metadata: map[string]interface{}{"comment_id": commentID, "post_id": postID},
	}
	return s.CreateNotification(ctx, notification)
}

// CreateVoteNotification 创建投票相关通知
func (s *service) CreateVoteNotification(ctx context.Context, userID uint, relatedID uint, notificationType domainnotification.NotificationType, content string) error {
	notification := &domainnotification.Notification{
		UserID:   userID,
		Title:    "收到新投票",
		Content:  content,
		Type:     notificationType,
		Priority: domainnotification.PriorityLow,
		Metadata: map[string]interface{}{"related_id": relatedID},
	}
	return s.CreateNotification(ctx, notification)
}

// BroadcastNotification 向所有用户广播通知
func (s *service) BroadcastNotification(ctx context.Context, title, content string, notificationType domainnotification.NotificationType, metadata map[string]interface{}) error {
	// 广播也需要基础语义校验，避免EmptyTitle/EmptyContent被静默成功
	if err := validateNotification(&domainnotification.Notification{
		Title:   title,
		Content: content,
	}); err != nil {
		return err
	}
	return s.repo.BroadcastNotification(ctx, title, content, notificationType, metadata)
}

// BroadcastToUsers 向指定用户列表广播通知
func (s *service) BroadcastToUsers(ctx context.Context, userIDs []uint, title, content string, notificationType domainnotification.NotificationType) error {
	if err := validateNotification(&domainnotification.Notification{
		Title:   title,
		Content: content,
	}); err != nil {
		return err
	}
	return s.repo.BroadcastToUsers(ctx, userIDs, title, content, notificationType)
}

// GetNotificationSettings 获取用户通知设置
func (s *service) GetNotificationSettings(ctx context.Context, userID uint) (map[string]bool, error) {
	return s.repo.GetNotificationSettings(ctx, userID)
}

// UpdateNotificationSettings 更新用户通知设置
func (s *service) UpdateNotificationSettings(ctx context.Context, userID uint, settings map[string]bool) error {
	return s.repo.UpdateNotificationSettings(ctx, userID, settings)
}

// DeleteOldNotifications 删除指定天数之前的旧通知
func (s *service) DeleteOldNotifications(ctx context.Context, days int) error {
	return s.repo.DeleteOldNotifications(ctx, days)
}

// GetNotificationStats 获取用户通知统计
func (s *service) GetNotificationStats(ctx context.Context, userID uint) (map[string]int64, error) {
	return s.repo.GetNotificationStats(ctx, userID)
}

// PushPendingNotifications 推送用户待处理的通知
func (s *service) PushPendingNotifications(ctx context.Context, userID uint) error {
	return s.repo.PushPendingNotifications(ctx, userID)
}
