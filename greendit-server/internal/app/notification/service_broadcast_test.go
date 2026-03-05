// Package notification 提供通知相关的应用层服务与用例实现
// 包含Notification广播相关的单元测试
package notification

import (
	"context"
	"errors"
	"testing"

	domainnotification "greendit-server/internal/domain/notification"

	"github.com/stretchr/testify/require"
)

type notificationRepoStub struct {
	broadcastNotificationFn func(ctx context.Context, title, content string, notificationType domainnotification.NotificationType, metadata map[string]interface{}) error
	broadcastToUsersFn      func(ctx context.Context, userIDs []uint, title, content string, notificationType domainnotification.NotificationType) error
}

func (s *notificationRepoStub) CreateNotification(ctx context.Context, notification *domainnotification.Notification) error {
	return nil
}
func (s *notificationRepoStub) GetNotificationByID(ctx context.Context, id uint, userID uint) (*domainnotification.Notification, error) {
	return nil, nil
}
func (s *notificationRepoStub) UpdateNotification(ctx context.Context, notification *domainnotification.Notification) error {
	return nil
}
func (s *notificationRepoStub) DeleteNotification(ctx context.Context, notificationID uint, userID uint) error {
	return nil
}
func (s *notificationRepoStub) GetUserNotifications(ctx context.Context, userID uint, page, limit int) ([]domainnotification.Notification, int64, error) {
	return nil, 0, nil
}
func (s *notificationRepoStub) GetUnreadNotifications(ctx context.Context, userID uint, limit int) ([]domainnotification.Notification, error) {
	return nil, nil
}
func (s *notificationRepoStub) GetNotificationsByType(ctx context.Context, userID uint, notificationType domainnotification.NotificationType, page, limit int) ([]domainnotification.Notification, int64, error) {
	return nil, 0, nil
}
func (s *notificationRepoStub) MarkAsRead(ctx context.Context, notificationID uint, userID uint) error {
	return nil
}
func (s *notificationRepoStub) MarkAllAsRead(ctx context.Context, userID uint) error {
	return nil
}
func (s *notificationRepoStub) BulkMarkAsRead(ctx context.Context, notificationIDs []uint, userID uint) error {
	return nil
}
func (s *notificationRepoStub) BulkDelete(ctx context.Context, notificationIDs []uint, userID uint) error {
	return nil
}
func (s *notificationRepoStub) GetUnreadCount(ctx context.Context, userID uint) (int64, error) {
	return 0, nil
}
func (s *notificationRepoStub) GetNotificationSettings(ctx context.Context, userID uint) (map[string]bool, error) {
	return nil, nil
}
func (s *notificationRepoStub) UpdateNotificationSettings(ctx context.Context, userID uint, settings map[string]bool) error {
	return nil
}
func (s *notificationRepoStub) GetNotificationStats(ctx context.Context, userID uint) (map[string]int64, error) {
	return nil, nil
}
func (s *notificationRepoStub) DeleteOldNotifications(ctx context.Context, days int) error {
	return nil
}
func (s *notificationRepoStub) CreateVoteNotificationSync(ctx context.Context, voterID, targetUserID, postID, commentID uint, isUpvote bool, postTitle string) error {
	return nil
}
func (s *notificationRepoStub) CreateCommentNotificationSync(ctx context.Context, commenterID, targetUserID, commentID, postID uint, parentID *uint, content, postTitle, notificationType string) error {
	return nil
}
func (s *notificationRepoStub) PushPendingNotifications(ctx context.Context, userID uint) error {
	return nil
}
func (s *notificationRepoStub) BroadcastNotification(ctx context.Context, title, content string, notificationType domainnotification.NotificationType, metadata map[string]interface{}) error {
	if s.broadcastNotificationFn != nil {
		return s.broadcastNotificationFn(ctx, title, content, notificationType, metadata)
	}
	return nil
}
func (s *notificationRepoStub) BroadcastToUsers(ctx context.Context, userIDs []uint, title, content string, notificationType domainnotification.NotificationType) error {
	if s.broadcastToUsersFn != nil {
		return s.broadcastToUsersFn(ctx, userIDs, title, content, notificationType)
	}
	return nil
}

func TestBroadcastNotification_PropagatesRepositoryError(t *testing.T) {
	expected := errors.New("repo failed")
	repo := &notificationRepoStub{
		broadcastNotificationFn: func(ctx context.Context, title, content string, notificationType domainnotification.NotificationType, metadata map[string]interface{}) error {
			return expected
		},
	}
	svc := NewService(repo)

	err := svc.BroadcastNotification(context.Background(), "标题", "内容", domainnotification.TypeSystem, nil)
	require.ErrorIs(t, err, expected)
}

func TestBroadcastNotification_ValidatesInput(t *testing.T) {
	called := false
	repo := &notificationRepoStub{
		broadcastNotificationFn: func(ctx context.Context, title, content string, notificationType domainnotification.NotificationType, metadata map[string]interface{}) error {
			called = true
			return nil
		},
	}
	svc := NewService(repo)

	err := svc.BroadcastNotification(context.Background(), "", "内容", domainnotification.TypeSystem, nil)
	require.Error(t, err)
	require.False(t, called)
}

func TestBroadcastToUsers_DoesNotSwallowErrors(t *testing.T) {
	expected := errors.New("partial failure")
	repo := &notificationRepoStub{
		broadcastToUsersFn: func(ctx context.Context, userIDs []uint, title, content string, notificationType domainnotification.NotificationType) error {
			return expected
		},
	}
	svc := NewService(repo)

	err := svc.BroadcastToUsers(context.Background(), []uint{1, 2}, "标题", "内容", domainnotification.TypeSystem)
	require.ErrorIs(t, err, expected)
}

func TestBroadcastToUsers_ValidatesInput(t *testing.T) {
	called := false
	repo := &notificationRepoStub{
		broadcastToUsersFn: func(ctx context.Context, userIDs []uint, title, content string, notificationType domainnotification.NotificationType) error {
			called = true
			return nil
		},
	}
	svc := NewService(repo)

	err := svc.BroadcastToUsers(context.Background(), []uint{1, 2}, "", "内容", domainnotification.TypeSystem)
	require.Error(t, err)
	require.False(t, called)
}

func TestBroadcastToUsers_SuccessForwardsArguments(t *testing.T) {
	repo := &notificationRepoStub{}
	svc := NewService(repo)

	expectedIDs := []uint{3, 5, 8}
	repo.broadcastToUsersFn = func(ctx context.Context, userIDs []uint, title, content string, notificationType domainnotification.NotificationType) error {
		require.Equal(t, expectedIDs, userIDs)
		require.Equal(t, "系统消息", title)
		require.Equal(t, "维护通知", content)
		require.Equal(t, domainnotification.TypeSystem, notificationType)
		return nil
	}

	err := svc.BroadcastToUsers(context.Background(), expectedIDs, "系统消息", "维护通知", domainnotification.TypeSystem)
	require.NoError(t, err)
}
