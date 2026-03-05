package notification

import (
	"context"
	"errors"
	"testing"

	domainnotification "greendit-server/internal/domain/notification"
	"greendit-server/internal/ports"
)

type notificationRepoCaptureStub struct {
	ports.NotificationRepository

	createFn               func(ctx context.Context, notification *domainnotification.Notification) error
	updateFn               func(ctx context.Context, notification *domainnotification.Notification) error
	getByIDFn              func(ctx context.Context, id uint, userID uint) (*domainnotification.Notification, error)
	deleteFn               func(ctx context.Context, notificationID uint, userID uint) error
	getUserNotificationsFn func(ctx context.Context, userID uint, page, limit int) ([]domainnotification.Notification, int64, error)
	getUnreadFn            func(ctx context.Context, userID uint, limit int) ([]domainnotification.Notification, error)
	getByTypeFn            func(ctx context.Context, userID uint, notificationType domainnotification.NotificationType, page, limit int) ([]domainnotification.Notification, int64, error)
	markAsReadFn           func(ctx context.Context, notificationID uint, userID uint) error
	markAllAsReadFn        func(ctx context.Context, userID uint) error
	getUnreadCountFn       func(ctx context.Context, userID uint) (int64, error)
	bulkMarkAsReadFn       func(ctx context.Context, notificationIDs []uint, userID uint) error
	bulkDeleteFn           func(ctx context.Context, notificationIDs []uint, userID uint) error
	getSettingsFn          func(ctx context.Context, userID uint) (map[string]bool, error)
	updateSettingsFn       func(ctx context.Context, userID uint, settings map[string]bool) error
	deleteOldFn            func(ctx context.Context, days int) error
	getStatsFn             func(ctx context.Context, userID uint) (map[string]int64, error)
	pushPendingFn          func(ctx context.Context, userID uint) error
}

func (s *notificationRepoCaptureStub) CreateNotification(ctx context.Context, notification *domainnotification.Notification) error {
	return s.createFn(ctx, notification)
}
func (s *notificationRepoCaptureStub) GetNotificationByID(ctx context.Context, id uint, userID uint) (*domainnotification.Notification, error) {
	return s.getByIDFn(ctx, id, userID)
}
func (s *notificationRepoCaptureStub) UpdateNotification(ctx context.Context, notification *domainnotification.Notification) error {
	return s.updateFn(ctx, notification)
}
func (s *notificationRepoCaptureStub) DeleteNotification(ctx context.Context, notificationID uint, userID uint) error {
	return s.deleteFn(ctx, notificationID, userID)
}
func (s *notificationRepoCaptureStub) GetUserNotifications(ctx context.Context, userID uint, page, limit int) ([]domainnotification.Notification, int64, error) {
	return s.getUserNotificationsFn(ctx, userID, page, limit)
}
func (s *notificationRepoCaptureStub) GetUnreadNotifications(ctx context.Context, userID uint, limit int) ([]domainnotification.Notification, error) {
	return s.getUnreadFn(ctx, userID, limit)
}
func (s *notificationRepoCaptureStub) GetNotificationsByType(ctx context.Context, userID uint, notificationType domainnotification.NotificationType, page, limit int) ([]domainnotification.Notification, int64, error) {
	return s.getByTypeFn(ctx, userID, notificationType, page, limit)
}
func (s *notificationRepoCaptureStub) MarkAsRead(ctx context.Context, notificationID uint, userID uint) error {
	return s.markAsReadFn(ctx, notificationID, userID)
}
func (s *notificationRepoCaptureStub) MarkAllAsRead(ctx context.Context, userID uint) error {
	return s.markAllAsReadFn(ctx, userID)
}
func (s *notificationRepoCaptureStub) BulkMarkAsRead(ctx context.Context, notificationIDs []uint, userID uint) error {
	return s.bulkMarkAsReadFn(ctx, notificationIDs, userID)
}
func (s *notificationRepoCaptureStub) BulkDelete(ctx context.Context, notificationIDs []uint, userID uint) error {
	return s.bulkDeleteFn(ctx, notificationIDs, userID)
}
func (s *notificationRepoCaptureStub) GetUnreadCount(ctx context.Context, userID uint) (int64, error) {
	return s.getUnreadCountFn(ctx, userID)
}
func (s *notificationRepoCaptureStub) GetNotificationSettings(ctx context.Context, userID uint) (map[string]bool, error) {
	return s.getSettingsFn(ctx, userID)
}
func (s *notificationRepoCaptureStub) UpdateNotificationSettings(ctx context.Context, userID uint, settings map[string]bool) error {
	return s.updateSettingsFn(ctx, userID, settings)
}
func (s *notificationRepoCaptureStub) GetNotificationStats(ctx context.Context, userID uint) (map[string]int64, error) {
	return s.getStatsFn(ctx, userID)
}
func (s *notificationRepoCaptureStub) DeleteOldNotifications(ctx context.Context, days int) error {
	return s.deleteOldFn(ctx, days)
}
func (s *notificationRepoCaptureStub) CreateVoteNotificationSync(ctx context.Context, voterID, targetUserID, postID, commentID uint, isUpvote bool, postTitle string) error {
	return nil
}
func (s *notificationRepoCaptureStub) CreateCommentNotificationSync(ctx context.Context, commenterID, targetUserID, commentID, postID uint, parentID *uint, content, postTitle, notificationType string) error {
	return nil
}
func (s *notificationRepoCaptureStub) PushPendingNotifications(ctx context.Context, userID uint) error {
	return s.pushPendingFn(ctx, userID)
}
func (s *notificationRepoCaptureStub) BroadcastNotification(ctx context.Context, title, content string, notificationType domainnotification.NotificationType, metadata map[string]interface{}) error {
	return nil
}
func (s *notificationRepoCaptureStub) BroadcastToUsers(ctx context.Context, userIDs []uint, title, content string, notificationType domainnotification.NotificationType) error {
	return nil
}

func newNotificationRepoCaptureStub() *notificationRepoCaptureStub {
	return &notificationRepoCaptureStub{
		createFn: func(ctx context.Context, notification *domainnotification.Notification) error { return nil },
		updateFn: func(ctx context.Context, notification *domainnotification.Notification) error { return nil },
		getByIDFn: func(ctx context.Context, id uint, userID uint) (*domainnotification.Notification, error) {
			return &domainnotification.Notification{ID: id}, nil
		},
		deleteFn: func(ctx context.Context, notificationID uint, userID uint) error { return nil },
		getUserNotificationsFn: func(ctx context.Context, userID uint, page, limit int) ([]domainnotification.Notification, int64, error) {
			return []domainnotification.Notification{{ID: 1}}, 1, nil
		},
		getUnreadFn: func(ctx context.Context, userID uint, limit int) ([]domainnotification.Notification, error) {
			return []domainnotification.Notification{{ID: 2}}, nil
		},
		getByTypeFn: func(ctx context.Context, userID uint, notificationType domainnotification.NotificationType, page, limit int) ([]domainnotification.Notification, int64, error) {
			return []domainnotification.Notification{{ID: 3}}, 1, nil
		},
		markAsReadFn:     func(ctx context.Context, notificationID uint, userID uint) error { return nil },
		markAllAsReadFn:  func(ctx context.Context, userID uint) error { return nil },
		getUnreadCountFn: func(ctx context.Context, userID uint) (int64, error) { return 10, nil },
		bulkMarkAsReadFn: func(ctx context.Context, notificationIDs []uint, userID uint) error { return nil },
		bulkDeleteFn:     func(ctx context.Context, notificationIDs []uint, userID uint) error { return nil },
		getSettingsFn: func(ctx context.Context, userID uint) (map[string]bool, error) {
			return map[string]bool{"system": true}, nil
		},
		updateSettingsFn: func(ctx context.Context, userID uint, settings map[string]bool) error { return nil },
		deleteOldFn:      func(ctx context.Context, days int) error { return nil },
		getStatsFn: func(ctx context.Context, userID uint) (map[string]int64, error) {
			return map[string]int64{"unread": 1}, nil
		},
		pushPendingFn: func(ctx context.Context, userID uint) error { return nil },
	}
}

func TestCreateAndUpdateNotification_ValidateAndClampPriority(t *testing.T) {
	repo := newNotificationRepoCaptureStub()
	svc := NewService(repo)

	capturedPriority := 0
	repo.createFn = func(ctx context.Context, notification *domainnotification.Notification) error {
		capturedPriority = notification.Priority
		return nil
	}
	err := svc.CreateNotification(context.Background(), &domainnotification.Notification{
		Title:    "title",
		Content:  "content",
		Priority: domainnotification.MaxPriority + 10,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if capturedPriority != domainnotification.MaxPriority {
		t.Fatalf("expected clamped priority %d, got %d", domainnotification.MaxPriority, capturedPriority)
	}

	if err := svc.CreateNotification(context.Background(), nil); err == nil {
		t.Fatalf("expected validation error")
	}

	repo.updateFn = func(ctx context.Context, notification *domainnotification.Notification) error {
		capturedPriority = notification.Priority
		return nil
	}
	err = svc.UpdateNotification(context.Background(), &domainnotification.Notification{
		Title:    "title",
		Content:  "content",
		Priority: domainnotification.MinPriority - 10,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if capturedPriority != domainnotification.MinPriority {
		t.Fatalf("expected clamped priority %d, got %d", domainnotification.MinPriority, capturedPriority)
	}
}

func TestCreateNotification_RepoError(t *testing.T) {
	repo := newNotificationRepoCaptureStub()
	svc := NewService(repo)

	repoErr := errors.New("create failed")
	repo.createFn = func(ctx context.Context, notification *domainnotification.Notification) error {
		return repoErr
	}

	err := svc.CreateNotification(context.Background(), &domainnotification.Notification{
		Title:    "title",
		Content:  "content",
		Priority: domainnotification.PriorityNormal,
	})
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected repo error, got %v", err)
	}
}

func TestUpdateNotification_ValidationAndRepoError(t *testing.T) {
	repo := newNotificationRepoCaptureStub()
	svc := NewService(repo)

	updateCalled := false
	repo.updateFn = func(ctx context.Context, notification *domainnotification.Notification) error {
		updateCalled = true
		return nil
	}

	err := svc.UpdateNotification(context.Background(), &domainnotification.Notification{
		Title:   "",
		Content: "content",
	})
	if err == nil {
		t.Fatalf("expected validation error")
	}
	if updateCalled {
		t.Fatalf("update repository should not be called on validation failure")
	}

	repoErr := errors.New("update failed")
	repo.updateFn = func(ctx context.Context, notification *domainnotification.Notification) error {
		return repoErr
	}
	err = svc.UpdateNotification(context.Background(), &domainnotification.Notification{
		Title:   "title",
		Content: "content",
	})
	if !errors.Is(err, repoErr) {
		t.Fatalf("expected repo error, got %v", err)
	}
}

func TestCreateNotificationShortcuts(t *testing.T) {
	repo := newNotificationRepoCaptureStub()
	svc := NewService(repo)

	var captured *domainnotification.Notification
	repo.createFn = func(ctx context.Context, notification *domainnotification.Notification) error {
		captured = notification
		return nil
	}

	if err := svc.CreateSystemNotification(context.Background(), 1, "系统标题", "内容", map[string]interface{}{"a": 1}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if captured == nil || captured.Type != domainnotification.TypeSystem || captured.Priority != domainnotification.PriorityHigh {
		t.Fatalf("unexpected system notification: %+v", captured)
	}

	if err := svc.CreatePostNotification(context.Background(), 1, 2, domainnotification.TypeNewPost, "帖子内容"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if captured == nil || captured.Title == "" || captured.Type != domainnotification.TypeNewPost {
		t.Fatalf("unexpected post notification: %+v", captured)
	}

	if err := svc.CreateCommentNotification(context.Background(), 1, 2, 3, "评论内容"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if captured == nil || captured.Title == "" || captured.Type != domainnotification.TypeNewComment {
		t.Fatalf("unexpected comment notification: %+v", captured)
	}

	if err := svc.CreateVoteNotification(context.Background(), 1, 2, domainnotification.TypePostVote, "投票内容"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if captured == nil || captured.Title == "" || captured.Type != domainnotification.TypePostVote {
		t.Fatalf("unexpected vote notification: %+v", captured)
	}
}

func TestNotificationService_PassThroughMethods(t *testing.T) {
	repo := newNotificationRepoCaptureStub()
	svc := NewService(repo)

	if _, err := svc.GetNotificationByID(context.Background(), 1, 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.DeleteNotification(context.Background(), 1, 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.GetUserNotifications(context.Background(), 1, 1, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.GetUnreadNotifications(context.Background(), 1, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, _, err := svc.GetNotificationsByType(context.Background(), 1, domainnotification.TypeSystem, 1, 10); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.MarkAsRead(context.Background(), 1, 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.MarkAllAsRead(context.Background(), 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.GetUnreadCount(context.Background(), 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.BulkMarkAsRead(context.Background(), []uint{1, 2}, 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.BulkDelete(context.Background(), []uint{1, 2}, 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.GetNotificationSettings(context.Background(), 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.UpdateNotificationSettings(context.Background(), 1, map[string]bool{"system": true}); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.DeleteOldNotifications(context.Background(), 7); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := svc.GetNotificationStats(context.Background(), 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := svc.PushPendingNotifications(context.Background(), 1); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
