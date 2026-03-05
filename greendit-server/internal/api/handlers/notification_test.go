// Package handlers 通知处理器单元测试
package handlers_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"greendit-server/internal/api/handlers"
	appnotification "greendit-server/internal/app/notification"
	domainnotification "greendit-server/internal/domain/notification"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

type notificationServiceStub struct {
	appnotification.Service

	getUserNotificationsFn       func(ctx context.Context, userID uint, page, limit int) ([]domainnotification.Notification, int64, error)
	getNotificationByIDFn        func(ctx context.Context, id uint, userID uint) (*domainnotification.Notification, error)
	markAsReadFn                 func(ctx context.Context, notificationID uint, userID uint) error
	markAllAsReadFn              func(ctx context.Context, userID uint) error
	deleteNotificationFn         func(ctx context.Context, notificationID uint, userID uint) error
	getUnreadCountFn             func(ctx context.Context, userID uint) (int64, error)
	bulkMarkAsReadFn             func(ctx context.Context, notificationIDs []uint, userID uint) error
	bulkDeleteFn                 func(ctx context.Context, notificationIDs []uint, userID uint) error
	broadcastNotificationFn      func(ctx context.Context, title, content string, notificationType domainnotification.NotificationType, metadata map[string]interface{}) error
	broadcastToUsersFn           func(ctx context.Context, userIDs []uint, title, content string, notificationType domainnotification.NotificationType) error
	getNotificationSettingsFn    func(ctx context.Context, userID uint) (map[string]bool, error)
	updateNotificationSettingsFn func(ctx context.Context, userID uint, settings map[string]bool) error
	getNotificationStatsFn       func(ctx context.Context, userID uint) (map[string]int64, error)
}

func (s notificationServiceStub) GetUserNotifications(ctx context.Context, userID uint, page, limit int) ([]domainnotification.Notification, int64, error) {
	if s.getUserNotificationsFn != nil {
		return s.getUserNotificationsFn(ctx, userID, page, limit)
	}
	return nil, 0, nil
}

func (s notificationServiceStub) GetNotificationByID(ctx context.Context, id uint, userID uint) (*domainnotification.Notification, error) {
	if s.getNotificationByIDFn != nil {
		return s.getNotificationByIDFn(ctx, id, userID)
	}
	return nil, nil
}

func (s notificationServiceStub) MarkAsRead(ctx context.Context, notificationID uint, userID uint) error {
	if s.markAsReadFn != nil {
		return s.markAsReadFn(ctx, notificationID, userID)
	}
	return nil
}

func (s notificationServiceStub) MarkAllAsRead(ctx context.Context, userID uint) error {
	if s.markAllAsReadFn != nil {
		return s.markAllAsReadFn(ctx, userID)
	}
	return nil
}

func (s notificationServiceStub) DeleteNotification(ctx context.Context, notificationID uint, userID uint) error {
	if s.deleteNotificationFn != nil {
		return s.deleteNotificationFn(ctx, notificationID, userID)
	}
	return nil
}

func (s notificationServiceStub) GetUnreadCount(ctx context.Context, userID uint) (int64, error) {
	if s.getUnreadCountFn != nil {
		return s.getUnreadCountFn(ctx, userID)
	}
	return 0, nil
}

func (s notificationServiceStub) BulkMarkAsRead(ctx context.Context, notificationIDs []uint, userID uint) error {
	if s.bulkMarkAsReadFn != nil {
		return s.bulkMarkAsReadFn(ctx, notificationIDs, userID)
	}
	return nil
}

func (s notificationServiceStub) BulkDelete(ctx context.Context, notificationIDs []uint, userID uint) error {
	if s.bulkDeleteFn != nil {
		return s.bulkDeleteFn(ctx, notificationIDs, userID)
	}
	return nil
}

func (s notificationServiceStub) BroadcastNotification(ctx context.Context, title, content string, notificationType domainnotification.NotificationType, metadata map[string]interface{}) error {
	if s.broadcastNotificationFn != nil {
		return s.broadcastNotificationFn(ctx, title, content, notificationType, metadata)
	}
	return nil
}

func (s notificationServiceStub) BroadcastToUsers(ctx context.Context, userIDs []uint, title, content string, notificationType domainnotification.NotificationType) error {
	if s.broadcastToUsersFn != nil {
		return s.broadcastToUsersFn(ctx, userIDs, title, content, notificationType)
	}
	return nil
}

func (s notificationServiceStub) GetNotificationSettings(ctx context.Context, userID uint) (map[string]bool, error) {
	if s.getNotificationSettingsFn != nil {
		return s.getNotificationSettingsFn(ctx, userID)
	}
	return nil, nil
}

func (s notificationServiceStub) UpdateNotificationSettings(ctx context.Context, userID uint, settings map[string]bool) error {
	if s.updateNotificationSettingsFn != nil {
		return s.updateNotificationSettingsFn(ctx, userID, settings)
	}
	return nil
}

func (s notificationServiceStub) GetNotificationStats(ctx context.Context, userID uint) (map[string]int64, error) {
	if s.getNotificationStatsFn != nil {
		return s.getNotificationStatsFn(ctx, userID)
	}
	return nil, nil
}

func wrapWithAuth(userID uint, h gin.HandlerFunc) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("user_id", userID)
		h(c)
	}
}

func decodeJSONMap(t *testing.T, recorder *httptest.ResponseRecorder) map[string]interface{} {
	t.Helper()

	var body map[string]interface{}
	err := json.Unmarshal(recorder.Body.Bytes(), &body)
	if err != nil {
		t.Fatalf("decode json failed: %v", err)
	}
	return body
}

func TestNotificationHandler_RequireServiceUnavailable(t *testing.T) {
	handler := handlers.NewNotificationHandler(nil)
	router := setupTestRouter()
	router.GET("/notifications/unread/count", wrapWithAuth(1, handler.GetUnreadCount))

	req, _ := http.NewRequest("GET", "/notifications/unread/count", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestNotificationHandler_GetNotifications(t *testing.T) {
	t.Run("success with pagination", func(t *testing.T) {
		called := false
		handler := handlers.NewNotificationHandler(notificationServiceStub{
			getUserNotificationsFn: func(ctx context.Context, userID uint, page, limit int) ([]domainnotification.Notification, int64, error) {
				called = true
				assert.Equal(t, uint(1), userID)
				assert.Equal(t, 2, page)
				assert.Equal(t, 5, limit)
				return []domainnotification.Notification{
					{
						ID:        11,
						Title:     "title",
						Content:   "content",
						Type:      domainnotification.TypeSystem,
						CreatedAt: time.Date(2026, 2, 22, 1, 0, 0, 0, time.UTC),
					},
				}, 1, nil
			},
		})
		router := setupTestRouter()
		router.GET("/notifications", wrapWithAuth(1, handler.GetNotifications))

		req, _ := http.NewRequest("GET", "/notifications?page=2&limit=5", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.True(t, called)
		body := decodeJSONMap(t, w)
		pagination := body["pagination"].(map[string]interface{})
		assert.Equal(t, float64(2), pagination["page"])
		assert.Equal(t, float64(5), pagination["page_size"])
	})

	t.Run("invalid page", func(t *testing.T) {
		called := false
		handler := handlers.NewNotificationHandler(notificationServiceStub{
			getUserNotificationsFn: func(ctx context.Context, userID uint, page, limit int) ([]domainnotification.Notification, int64, error) {
				called = true
				return nil, 0, nil
			},
		})
		router := setupTestRouter()
		router.GET("/notifications", wrapWithAuth(1, handler.GetNotifications))

		req, _ := http.NewRequest("GET", "/notifications?page=0", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.False(t, called)
	})
}

func TestNotificationHandler_GetAndMarkAndDelete(t *testing.T) {
	t.Run("get notification success", func(t *testing.T) {
		postID := uint(99)
		readAt := time.Date(2026, 2, 22, 1, 30, 0, 0, time.UTC)
		createdAt := time.Date(2026, 2, 22, 1, 0, 0, 0, time.UTC)
		handler := handlers.NewNotificationHandler(notificationServiceStub{
			getNotificationByIDFn: func(ctx context.Context, id uint, userID uint) (*domainnotification.Notification, error) {
				assert.Equal(t, uint(12), id)
				assert.Equal(t, uint(1), userID)
				return &domainnotification.Notification{
					ID:            12,
					Title:         "hello",
					Content:       "world",
					Type:          domainnotification.TypeSystem,
					IsRead:        true,
					Priority:      domainnotification.PriorityHigh,
					RelatedPostID: &postID,
					CreatedAt:     createdAt,
					ReadAt:        &readAt,
				}, nil
			},
		})
		router := setupTestRouter()
		router.GET("/notifications/:id", wrapWithAuth(1, handler.GetNotification))

		req, _ := http.NewRequest("GET", "/notifications/12", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		body := decodeJSONMap(t, w)
		data := body["data"].(map[string]interface{})
		assert.Equal(t, float64(12), data["id"])
		assert.NotEmpty(t, data["created_at"])
		assert.NotEmpty(t, data["read_at"])
	})

	t.Run("get notification invalid id", func(t *testing.T) {
		handler := handlers.NewNotificationHandler(notificationServiceStub{})
		router := setupTestRouter()
		router.GET("/notifications/:id", wrapWithAuth(1, handler.GetNotification))

		req, _ := http.NewRequest("GET", "/notifications/invalid", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("mark as read and mark all as read success", func(t *testing.T) {
		markOneCalled := false
		markAllCalled := false
		handler := handlers.NewNotificationHandler(notificationServiceStub{
			markAsReadFn: func(ctx context.Context, notificationID uint, userID uint) error {
				markOneCalled = true
				assert.Equal(t, uint(22), notificationID)
				assert.Equal(t, uint(1), userID)
				return nil
			},
			markAllAsReadFn: func(ctx context.Context, userID uint) error {
				markAllCalled = true
				assert.Equal(t, uint(1), userID)
				return nil
			},
		})
		router := setupTestRouter()
		router.PUT("/notifications/:id/read", wrapWithAuth(1, handler.MarkAsRead))
		router.POST("/notifications/read-all", wrapWithAuth(1, handler.MarkAllAsRead))

		reqOne, _ := http.NewRequest("PUT", "/notifications/22/read", nil)
		wOne := httptest.NewRecorder()
		router.ServeHTTP(wOne, reqOne)
		assert.Equal(t, http.StatusOK, wOne.Code)
		assert.True(t, markOneCalled)

		reqAll, _ := http.NewRequest("POST", "/notifications/read-all", nil)
		wAll := httptest.NewRecorder()
		router.ServeHTTP(wAll, reqAll)
		assert.Equal(t, http.StatusOK, wAll.Code)
		assert.True(t, markAllCalled)
	})

	t.Run("delete notification success", func(t *testing.T) {
		called := false
		handler := handlers.NewNotificationHandler(notificationServiceStub{
			deleteNotificationFn: func(ctx context.Context, notificationID uint, userID uint) error {
				called = true
				assert.Equal(t, uint(33), notificationID)
				assert.Equal(t, uint(1), userID)
				return nil
			},
		})
		router := setupTestRouter()
		router.DELETE("/notifications/:id", wrapWithAuth(1, handler.DeleteNotification))

		req, _ := http.NewRequest("DELETE", "/notifications/33", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusNoContent, w.Code)
		assert.True(t, called)
	})
}

func TestNotificationHandler_UnreadAndBulkOperations(t *testing.T) {
	t.Run("get unread count success", func(t *testing.T) {
		handler := handlers.NewNotificationHandler(notificationServiceStub{
			getUnreadCountFn: func(ctx context.Context, userID uint) (int64, error) {
				assert.Equal(t, uint(1), userID)
				return 7, nil
			},
		})
		router := setupTestRouter()
		router.GET("/notifications/unread/count", wrapWithAuth(1, handler.GetUnreadCount))

		req, _ := http.NewRequest("GET", "/notifications/unread/count", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		body := decodeJSONMap(t, w)
		data := body["data"].(map[string]interface{})
		assert.Equal(t, float64(7), data["unread_count"])
	})

	t.Run("bulk mark as read and delete", func(t *testing.T) {
		bulkReadCalled := false
		bulkDeleteCalled := false
		handler := handlers.NewNotificationHandler(notificationServiceStub{
			bulkMarkAsReadFn: func(ctx context.Context, notificationIDs []uint, userID uint) error {
				bulkReadCalled = true
				assert.Equal(t, []uint{1, 2, 3}, notificationIDs)
				assert.Equal(t, uint(1), userID)
				return nil
			},
			bulkDeleteFn: func(ctx context.Context, notificationIDs []uint, userID uint) error {
				bulkDeleteCalled = true
				assert.Equal(t, []uint{4, 5}, notificationIDs)
				assert.Equal(t, uint(1), userID)
				return nil
			},
		})
		router := setupTestRouter()
		router.POST("/notifications/bulk/read", wrapWithAuth(1, handler.BulkMarkAsRead))
		router.POST("/notifications/bulk/delete", wrapWithAuth(1, handler.BulkDelete))

		reqRead, _ := http.NewRequest("POST", "/notifications/bulk/read", strings.NewReader(`{"notification_ids":[1,2,3]}`))
		reqRead.Header.Set("Content-Type", "application/json")
		wRead := httptest.NewRecorder()
		router.ServeHTTP(wRead, reqRead)
		assert.Equal(t, http.StatusOK, wRead.Code)
		assert.True(t, bulkReadCalled)

		reqDelete, _ := http.NewRequest("POST", "/notifications/bulk/delete", strings.NewReader(`{"notification_ids":[4,5]}`))
		reqDelete.Header.Set("Content-Type", "application/json")
		wDelete := httptest.NewRecorder()
		router.ServeHTTP(wDelete, reqDelete)
		assert.Equal(t, http.StatusOK, wDelete.Code)
		assert.True(t, bulkDeleteCalled)
	})
}

func TestNotificationHandler_BroadcastAndSettings(t *testing.T) {
	t.Run("broadcast all and selected users", func(t *testing.T) {
		allCalled := false
		selectedCalled := false
		handler := handlers.NewNotificationHandler(notificationServiceStub{
			broadcastNotificationFn: func(ctx context.Context, title, content string, notificationType domainnotification.NotificationType, metadata map[string]interface{}) error {
				allCalled = true
				assert.Equal(t, "系统通知", title)
				assert.Equal(t, "维护中", content)
				assert.Equal(t, domainnotification.TypeSystem, notificationType)
				assert.Equal(t, "ops", metadata["source"])
				return nil
			},
			broadcastToUsersFn: func(ctx context.Context, userIDs []uint, title, content string, notificationType domainnotification.NotificationType) error {
				selectedCalled = true
				assert.Equal(t, []uint{10, 20}, userIDs)
				assert.Equal(t, domainnotification.TypeSystem, notificationType)
				return nil
			},
		})
		router := setupTestRouter()
		router.POST("/notifications/broadcast", handler.BroadcastNotification)

		reqAll, _ := http.NewRequest("POST", "/notifications/broadcast", strings.NewReader(`{"title":"系统通知","content":"维护中","type":"system","metadata":{"source":"ops"}}`))
		reqAll.Header.Set("Content-Type", "application/json")
		wAll := httptest.NewRecorder()
		router.ServeHTTP(wAll, reqAll)
		assert.Equal(t, http.StatusOK, wAll.Code)
		assert.True(t, allCalled)

		reqSelected, _ := http.NewRequest("POST", "/notifications/broadcast", strings.NewReader(`{"title":"系统通知","content":"维护中","type":"system","user_ids":[10,20]}`))
		reqSelected.Header.Set("Content-Type", "application/json")
		wSelected := httptest.NewRecorder()
		router.ServeHTTP(wSelected, reqSelected)
		assert.Equal(t, http.StatusOK, wSelected.Code)
		assert.True(t, selectedCalled)
		body := decodeJSONMap(t, wSelected)
		data := body["data"].(map[string]interface{})
		assert.Equal(t, float64(2), data["user_count"])
	})

	t.Run("update settings and stats", func(t *testing.T) {
		settingsCalled := false
		statsCalled := false
		handler := handlers.NewNotificationHandler(notificationServiceStub{
			getNotificationSettingsFn: func(ctx context.Context, userID uint) (map[string]bool, error) {
				assert.Equal(t, uint(1), userID)
				return map[string]bool{"system": true}, nil
			},
			updateNotificationSettingsFn: func(ctx context.Context, userID uint, settings map[string]bool) error {
				settingsCalled = true
				assert.Equal(t, uint(1), userID)
				assert.Equal(t, true, settings["system"])
				return nil
			},
			getNotificationStatsFn: func(ctx context.Context, userID uint) (map[string]int64, error) {
				statsCalled = true
				assert.Equal(t, uint(1), userID)
				return map[string]int64{"total": 12, "unread": 3}, nil
			},
		})
		router := setupTestRouter()
		router.GET("/notifications/settings", wrapWithAuth(1, handler.GetNotificationSettings))
		router.PUT("/notifications/settings", wrapWithAuth(1, handler.UpdateNotificationSettings))
		router.GET("/notifications/stats", wrapWithAuth(1, handler.GetNotificationStats))

		reqSettings, _ := http.NewRequest("GET", "/notifications/settings", nil)
		wSettings := httptest.NewRecorder()
		router.ServeHTTP(wSettings, reqSettings)
		assert.Equal(t, http.StatusOK, wSettings.Code)

		reqUpdate, _ := http.NewRequest("PUT", "/notifications/settings", strings.NewReader(`{"settings":{"system":true}}`))
		reqUpdate.Header.Set("Content-Type", "application/json")
		wUpdate := httptest.NewRecorder()
		router.ServeHTTP(wUpdate, reqUpdate)
		assert.Equal(t, http.StatusOK, wUpdate.Code)
		assert.True(t, settingsCalled)

		reqStats, _ := http.NewRequest("GET", "/notifications/stats", nil)
		wStats := httptest.NewRecorder()
		router.ServeHTTP(wStats, reqStats)
		assert.Equal(t, http.StatusOK, wStats.Code)
		assert.True(t, statsCalled)

		statsBody := decodeJSONMap(t, wStats)
		statsData := statsBody["data"].(map[string]interface{})
		assert.Equal(t, float64(12), statsData["total_notifications"])
		assert.Equal(t, float64(3), statsData["unread_notifications"])
	})
}
