package handlers_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"greendit-server/internal/api/handlers"
	appmessage "greendit-server/internal/app/message"
	domainmessage "greendit-server/internal/domain/message"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/config"
	ws "greendit-server/internal/infra/websocket"

	"github.com/stretchr/testify/assert"
	"gorm.io/gorm"
)

type messageServiceStub struct {
	appmessage.Service

	sendRealtimeMessageFn     func(ctx context.Context, senderID, recipientID uint, content, subject string) (*domainmessage.Message, error)
	maybeReplyAsBotFn         func(ctx context.Context, trigger appmessage.BotReplyTrigger) error
	createMessageFn           func(ctx context.Context, message *domainmessage.Message) (*domainmessage.Message, error)
	getConversationsFn        func(ctx context.Context, userID uint, page, limit int) ([]domainmessage.ConversationWithMinimalUser, int64, error)
	getMessageByIDFn          func(ctx context.Context, id uint, userID uint) (*domainmessage.Message, error)
	markAsReadFn              func(ctx context.Context, messageID, userID uint) error
	deleteMessageFn           func(ctx context.Context, messageID uint, userID uint) error
	getConversationFn         func(ctx context.Context, userID, otherUserID uint, page, limit int) ([]domainmessage.MessageWithMinimalUser, int64, error)
	getUnreadCountFn          func(ctx context.Context, userID uint) (int64, error)
	bulkMarkAsReadFn          func(ctx context.Context, messageIDs []uint, userID uint) error
	bulkDeleteFn              func(ctx context.Context, messageIDs []uint, userID uint) error
	markConversationAsReadFn  func(ctx context.Context, userID, otherUserID uint) error
	getOrCreateConversationFn func(ctx context.Context, user1ID, user2ID uint) (*domainmessage.Conversation, error)
	deleteConversationFn      func(ctx context.Context, conversationID, userID uint) error
	revokeMessageFn           func(ctx context.Context, messageID, userID uint, reason string) error
	batchRevokeMessagesFn     func(ctx context.Context, messageIDs []uint, userID uint, reason string) error
	getRevokedMessagesFn      func(ctx context.Context, userID uint, page, limit int) ([]domainmessage.Message, int64, error)
	searchMessagesFn          func(ctx context.Context, userID uint, keyword string, page, limit int) ([]domainmessage.Message, int64, error)
	getMessagesByDateRangeFn  func(ctx context.Context, userID uint, startDate, endDate string, page, limit int) ([]domainmessage.Message, int64, error)
}

type cacheServiceStub struct {
	cache.CacheService
	existsFn func(ctx context.Context, key string) bool
}

func (s cacheServiceStub) Exists(ctx context.Context, key string) bool {
	if s.existsFn != nil {
		return s.existsFn(ctx, key)
	}
	return false
}

func (s messageServiceStub) CreateMessage(ctx context.Context, message *domainmessage.Message) (*domainmessage.Message, error) {
	if s.createMessageFn != nil {
		return s.createMessageFn(ctx, message)
	}
	return nil, nil
}

func (s messageServiceStub) SendRealtimeMessage(ctx context.Context, senderID, recipientID uint, content, subject string) (*domainmessage.Message, error) {
	if s.sendRealtimeMessageFn != nil {
		return s.sendRealtimeMessageFn(ctx, senderID, recipientID, content, subject)
	}
	return nil, nil
}

func (s messageServiceStub) MaybeReplyAsBot(ctx context.Context, trigger appmessage.BotReplyTrigger) error {
	if s.maybeReplyAsBotFn != nil {
		return s.maybeReplyAsBotFn(ctx, trigger)
	}
	return nil
}

func (s messageServiceStub) GetConversations(ctx context.Context, userID uint, page, limit int) ([]domainmessage.ConversationWithMinimalUser, int64, error) {
	if s.getConversationsFn != nil {
		return s.getConversationsFn(ctx, userID, page, limit)
	}
	return nil, 0, nil
}

func (s messageServiceStub) GetMessageByID(ctx context.Context, id uint, userID uint) (*domainmessage.Message, error) {
	if s.getMessageByIDFn != nil {
		return s.getMessageByIDFn(ctx, id, userID)
	}
	return nil, nil
}

func (s messageServiceStub) MarkAsRead(ctx context.Context, messageID, userID uint) error {
	if s.markAsReadFn != nil {
		return s.markAsReadFn(ctx, messageID, userID)
	}
	return nil
}

func (s messageServiceStub) DeleteMessage(ctx context.Context, messageID uint, userID uint) error {
	if s.deleteMessageFn != nil {
		return s.deleteMessageFn(ctx, messageID, userID)
	}
	return nil
}

func (s messageServiceStub) GetConversation(ctx context.Context, userID, otherUserID uint, page, limit int) ([]domainmessage.MessageWithMinimalUser, int64, error) {
	if s.getConversationFn != nil {
		return s.getConversationFn(ctx, userID, otherUserID, page, limit)
	}
	return nil, 0, nil
}

func (s messageServiceStub) GetUnreadCount(ctx context.Context, userID uint) (int64, error) {
	if s.getUnreadCountFn != nil {
		return s.getUnreadCountFn(ctx, userID)
	}
	return 0, nil
}

func (s messageServiceStub) BulkMarkAsRead(ctx context.Context, messageIDs []uint, userID uint) error {
	if s.bulkMarkAsReadFn != nil {
		return s.bulkMarkAsReadFn(ctx, messageIDs, userID)
	}
	return nil
}

func (s messageServiceStub) BulkDelete(ctx context.Context, messageIDs []uint, userID uint) error {
	if s.bulkDeleteFn != nil {
		return s.bulkDeleteFn(ctx, messageIDs, userID)
	}
	return nil
}

func (s messageServiceStub) MarkConversationAsRead(ctx context.Context, userID, otherUserID uint) error {
	if s.markConversationAsReadFn != nil {
		return s.markConversationAsReadFn(ctx, userID, otherUserID)
	}
	return nil
}

func (s messageServiceStub) GetOrCreateConversation(ctx context.Context, user1ID, user2ID uint) (*domainmessage.Conversation, error) {
	if s.getOrCreateConversationFn != nil {
		return s.getOrCreateConversationFn(ctx, user1ID, user2ID)
	}
	return nil, nil
}

func (s messageServiceStub) DeleteConversation(ctx context.Context, conversationID, userID uint) error {
	if s.deleteConversationFn != nil {
		return s.deleteConversationFn(ctx, conversationID, userID)
	}
	return nil
}

func (s messageServiceStub) RevokeMessage(ctx context.Context, messageID, userID uint, reason string) error {
	if s.revokeMessageFn != nil {
		return s.revokeMessageFn(ctx, messageID, userID, reason)
	}
	return nil
}

func (s messageServiceStub) BatchRevokeMessages(ctx context.Context, messageIDs []uint, userID uint, reason string) error {
	if s.batchRevokeMessagesFn != nil {
		return s.batchRevokeMessagesFn(ctx, messageIDs, userID, reason)
	}
	return nil
}

func (s messageServiceStub) GetRevokedMessages(ctx context.Context, userID uint, page, limit int) ([]domainmessage.Message, int64, error) {
	if s.getRevokedMessagesFn != nil {
		return s.getRevokedMessagesFn(ctx, userID, page, limit)
	}
	return nil, 0, nil
}

func (s messageServiceStub) SearchMessages(ctx context.Context, userID uint, keyword string, page, limit int) ([]domainmessage.Message, int64, error) {
	if s.searchMessagesFn != nil {
		return s.searchMessagesFn(ctx, userID, keyword, page, limit)
	}
	return nil, 0, nil
}

func (s messageServiceStub) GetMessagesByDateRange(ctx context.Context, userID uint, startDate, endDate string, page, limit int) ([]domainmessage.Message, int64, error) {
	if s.getMessagesByDateRangeFn != nil {
		return s.getMessagesByDateRangeFn(ctx, userID, startDate, endDate, page, limit)
	}
	return nil, 0, nil
}

func TestMessageHandler_RequireServiceUnavailable(t *testing.T) {
	handler := handlers.NewMessageHandler(nil, nil, nil, nil)
	router := setupTestRouter()
	router.GET("/messages/unread/count", wrapWithAuth(1, handler.GetUnreadCount))

	req, _ := http.NewRequest("GET", "/messages/unread/count", nil)
	w := httptest.NewRecorder()
	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestMessageHandler_SendMessage(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		called := false
		handler := handlers.NewMessageHandler(messageServiceStub{
			createMessageFn: func(ctx context.Context, message *domainmessage.Message) (*domainmessage.Message, error) {
				called = true
				assert.Equal(t, uint(1), message.SenderID)
				assert.Equal(t, uint(2), message.RecipientID)
				now := time.Date(2026, 2, 21, 12, 0, 0, 0, time.UTC)
				return &domainmessage.Message{
					ID:          99,
					SenderID:    message.SenderID,
					RecipientID: message.RecipientID,
					Subject:     message.Subject,
					Content:     message.Content,
					CreatedAt:   now,
					UpdatedAt:   now,
				}, nil
			},
		}, nil, nil, nil)

		router := setupTestRouter()
		router.POST("/messages", wrapWithAuth(1, handler.SendMessage))

		req, _ := http.NewRequest("POST", "/messages", strings.NewReader(`{"recipient_id":2,"subject":"Hi","content":"Hello"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.True(t, called)
		body := decodeJSONMap(t, w)
		data := body["data"].(map[string]interface{})
		assert.Equal(t, float64(99), data["id"])
		assert.Equal(t, float64(2), data["recipient_id"])
	})

	t.Run("send to self", func(t *testing.T) {
		called := false
		handler := handlers.NewMessageHandler(messageServiceStub{
			createMessageFn: func(ctx context.Context, message *domainmessage.Message) (*domainmessage.Message, error) {
				called = true
				return nil, nil
			},
		}, nil, nil, nil)
		router := setupTestRouter()
		router.POST("/messages", wrapWithAuth(1, handler.SendMessage))

		req, _ := http.NewRequest("POST", "/messages", strings.NewReader(`{"recipient_id":1,"subject":"Hi","content":"Hello"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.False(t, called)
	})

	t.Run("invalid payload", func(t *testing.T) {
		handler := handlers.NewMessageHandler(messageServiceStub{}, nil, nil, nil)
		router := setupTestRouter()
		router.POST("/messages", wrapWithAuth(1, handler.SendMessage))

		req, _ := http.NewRequest("POST", "/messages", strings.NewReader(`{"recipient_id":2}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestMessageHandler_InboxAndConversations(t *testing.T) {
	now := time.Date(2026, 2, 21, 12, 0, 0, 0, time.UTC)

	t.Run("get inbox with custom pagination", func(t *testing.T) {
		handler := handlers.NewMessageHandler(messageServiceStub{
			getConversationsFn: func(ctx context.Context, userID uint, page, limit int) ([]domainmessage.ConversationWithMinimalUser, int64, error) {
				assert.Equal(t, uint(1), userID)
				assert.Equal(t, 2, page)
				assert.Equal(t, 15, limit)
				return []domainmessage.ConversationWithMinimalUser{
					{
						ID:                 10,
						User1ID:            1,
						User2ID:            2,
						LastMessageContent: "hello",
						LastMessageTime:    now,
						CreatedAt:          now,
						UpdatedAt:          now,
						User1:              &domainmessage.MinimalUser{ID: 1, Username: "u1"},
						User2:              &domainmessage.MinimalUser{ID: 2, Username: "u2"},
					},
				}, 1, nil
			},
		}, nil, nil, nil)
		router := setupTestRouter()
		router.GET("/messages/inbox", wrapWithAuth(1, handler.GetInbox))

		req, _ := http.NewRequest("GET", "/messages/inbox?page=2&limit=15", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		body := decodeJSONMap(t, w)
		pagination := body["pagination"].(map[string]interface{})
		assert.Equal(t, float64(2), pagination["page"])
		assert.Equal(t, float64(15), pagination["page_size"])
	})

	t.Run("get conversations with default pagination fallback", func(t *testing.T) {
		handler := handlers.NewMessageHandler(messageServiceStub{
			getConversationsFn: func(ctx context.Context, userID uint, page, limit int) ([]domainmessage.ConversationWithMinimalUser, int64, error) {
				assert.Equal(t, uint(1), userID)
				assert.Equal(t, 1, page)
				assert.Equal(t, 20, limit)
				return []domainmessage.ConversationWithMinimalUser{}, 0, nil
			},
		}, nil, nil, nil)
		router := setupTestRouter()
		router.GET("/messages/conversations", wrapWithAuth(1, handler.GetConversations))

		req, _ := http.NewRequest("GET", "/messages/conversations?page=0&limit=500", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
	})
}

func TestMessageHandler_GetMarkDelete(t *testing.T) {
	now := time.Date(2026, 2, 21, 12, 0, 0, 0, time.UTC)

	t.Run("get message success", func(t *testing.T) {
		handler := handlers.NewMessageHandler(messageServiceStub{
			getMessageByIDFn: func(ctx context.Context, id uint, userID uint) (*domainmessage.Message, error) {
				assert.Equal(t, uint(8), id)
				assert.Equal(t, uint(1), userID)
				return &domainmessage.Message{
					ID:          id,
					SenderID:    1,
					RecipientID: 2,
					Subject:     "s",
					Content:     "c",
					CreatedAt:   now,
				}, nil
			},
		}, nil, nil, nil)
		router := setupTestRouter()
		router.GET("/messages/:id", wrapWithAuth(1, handler.GetMessage))

		req, _ := http.NewRequest("GET", "/messages/8", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("get message invalid id", func(t *testing.T) {
		handler := handlers.NewMessageHandler(messageServiceStub{}, nil, nil, nil)
		router := setupTestRouter()
		router.GET("/messages/:id", wrapWithAuth(1, handler.GetMessage))

		req, _ := http.NewRequest("GET", "/messages/bad", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("get message not found", func(t *testing.T) {
		handler := handlers.NewMessageHandler(messageServiceStub{
			getMessageByIDFn: func(ctx context.Context, id uint, userID uint) (*domainmessage.Message, error) {
				return nil, gorm.ErrRecordNotFound
			},
		}, nil, nil, nil)
		router := setupTestRouter()
		router.GET("/messages/:id", wrapWithAuth(1, handler.GetMessage))

		req, _ := http.NewRequest("GET", "/messages/8", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusNotFound, w.Code)
	})

	t.Run("mark as read success", func(t *testing.T) {
		called := false
		handler := handlers.NewMessageHandler(messageServiceStub{
			markAsReadFn: func(ctx context.Context, messageID, userID uint) error {
				called = true
				assert.Equal(t, uint(6), messageID)
				assert.Equal(t, uint(1), userID)
				return nil
			},
		}, nil, nil, nil)
		router := setupTestRouter()
		router.PUT("/messages/:id/read", wrapWithAuth(1, handler.MarkAsRead))

		req, _ := http.NewRequest("PUT", "/messages/6/read", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.True(t, called)
	})

	t.Run("delete message success", func(t *testing.T) {
		called := false
		handler := handlers.NewMessageHandler(messageServiceStub{
			deleteMessageFn: func(ctx context.Context, messageID uint, userID uint) error {
				called = true
				assert.Equal(t, uint(7), messageID)
				assert.Equal(t, uint(1), userID)
				return nil
			},
		}, nil, nil, nil)
		router := setupTestRouter()
		router.DELETE("/messages/:id", wrapWithAuth(1, handler.DeleteMessage))

		req, _ := http.NewRequest("DELETE", "/messages/7", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusNoContent, w.Code)
		assert.True(t, called)
	})
}

func TestMessageHandler_ConversationUnreadAndBulk(t *testing.T) {
	now := time.Date(2026, 2, 21, 12, 0, 0, 0, time.UTC)

	t.Run("get conversation success", func(t *testing.T) {
		handler := handlers.NewMessageHandler(messageServiceStub{
			getConversationFn: func(ctx context.Context, userID, otherUserID uint, page, limit int) ([]domainmessage.MessageWithMinimalUser, int64, error) {
				assert.Equal(t, uint(1), userID)
				assert.Equal(t, uint(2), otherUserID)
				assert.Equal(t, 3, page)
				assert.Equal(t, 4, limit)
				return []domainmessage.MessageWithMinimalUser{
					{
						ID:        88,
						Content:   "hello",
						CreatedAt: now,
						UpdatedAt: now,
						Sender:    &domainmessage.MinimalUser{ID: 1, Username: "u1"},
						Recipient: &domainmessage.MinimalUser{ID: 2, Username: "u2"},
					},
				}, 1, nil
			},
		}, nil, nil, nil)
		router := setupTestRouter()
		router.GET("/messages/conversation/:user_id", wrapWithAuth(1, handler.GetConversation))

		req, _ := http.NewRequest("GET", "/messages/conversation/2?page=3&limit=4", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
	})

	t.Run("get unread count success", func(t *testing.T) {
		handler := handlers.NewMessageHandler(messageServiceStub{
			getUnreadCountFn: func(ctx context.Context, userID uint) (int64, error) {
				assert.Equal(t, uint(1), userID)
				return 5, nil
			},
		}, nil, nil, nil)
		router := setupTestRouter()
		router.GET("/messages/unread/count", wrapWithAuth(1, handler.GetUnreadCount))

		req, _ := http.NewRequest("GET", "/messages/unread/count", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		body := decodeJSONMap(t, w)
		data := body["data"].(map[string]interface{})
		assert.Equal(t, float64(5), data["unread_count"])
	})

	t.Run("bulk mark as read success", func(t *testing.T) {
		called := false
		handler := handlers.NewMessageHandler(messageServiceStub{
			bulkMarkAsReadFn: func(ctx context.Context, messageIDs []uint, userID uint) error {
				called = true
				assert.Equal(t, []uint{1, 2}, messageIDs)
				assert.Equal(t, uint(1), userID)
				return nil
			},
		}, nil, nil, nil)
		router := setupTestRouter()
		router.POST("/messages/bulk/read", wrapWithAuth(1, handler.BulkMarkAsRead))

		req, _ := http.NewRequest("POST", "/messages/bulk/read", strings.NewReader(`{"message_ids":[1,2]}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusOK, w.Code)
		assert.True(t, called)
	})

	t.Run("bulk delete invalid payload", func(t *testing.T) {
		handler := handlers.NewMessageHandler(messageServiceStub{}, nil, nil, nil)
		router := setupTestRouter()
		router.POST("/messages/bulk/delete", wrapWithAuth(1, handler.BulkDelete))

		req, _ := http.NewRequest("POST", "/messages/bulk/delete", strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestMessageHandler_ConversationRevokeAndSearch(t *testing.T) {
	now := time.Date(2026, 2, 21, 12, 0, 0, 0, time.UTC)

	t.Run("mark conversation read and delete conversation", func(t *testing.T) {
		markCalled := false
		deleteCalled := false
		handler := handlers.NewMessageHandler(messageServiceStub{
			markConversationAsReadFn: func(ctx context.Context, userID, otherUserID uint) error {
				markCalled = true
				assert.Equal(t, uint(1), userID)
				assert.Equal(t, uint(2), otherUserID)
				return nil
			},
			getOrCreateConversationFn: func(ctx context.Context, user1ID, user2ID uint) (*domainmessage.Conversation, error) {
				assert.Equal(t, uint(1), user1ID)
				assert.Equal(t, uint(2), user2ID)
				return &domainmessage.Conversation{ID: 55}, nil
			},
			deleteConversationFn: func(ctx context.Context, conversationID, userID uint) error {
				deleteCalled = true
				assert.Equal(t, uint(55), conversationID)
				assert.Equal(t, uint(1), userID)
				return nil
			},
		}, nil, nil, nil)
		router := setupTestRouter()
		router.PUT("/messages/conversation/:user_id/read", wrapWithAuth(1, handler.MarkConversationAsRead))
		router.DELETE("/messages/conversation/:user_id", wrapWithAuth(1, handler.DeleteConversation))

		reqRead, _ := http.NewRequest("PUT", "/messages/conversation/2/read", nil)
		wRead := httptest.NewRecorder()
		router.ServeHTTP(wRead, reqRead)
		assert.Equal(t, http.StatusOK, wRead.Code)
		assert.True(t, markCalled)

		reqDelete, _ := http.NewRequest("DELETE", "/messages/conversation/2", nil)
		wDelete := httptest.NewRecorder()
		router.ServeHTTP(wDelete, reqDelete)
		assert.Equal(t, http.StatusNoContent, wDelete.Code)
		assert.True(t, deleteCalled)
	})

	t.Run("revoke and batch revoke success", func(t *testing.T) {
		revokeCalled := false
		batchCalled := false
		handler := handlers.NewMessageHandler(messageServiceStub{
			revokeMessageFn: func(ctx context.Context, messageID, userID uint, reason string) error {
				revokeCalled = true
				assert.Equal(t, uint(12), messageID)
				assert.Equal(t, uint(1), userID)
				assert.Equal(t, "mistake", reason)
				return nil
			},
			batchRevokeMessagesFn: func(ctx context.Context, messageIDs []uint, userID uint, reason string) error {
				batchCalled = true
				assert.Equal(t, []uint{12, 13}, messageIDs)
				assert.Equal(t, uint(1), userID)
				assert.Equal(t, "cleanup", reason)
				return nil
			},
		}, nil, nil, nil)
		router := setupTestRouter()
		router.POST("/messages/:id/revoke", wrapWithAuth(1, handler.RevokeMessage))
		router.POST("/messages/batch/revoke", wrapWithAuth(1, handler.BatchRevokeMessages))

		reqOne, _ := http.NewRequest("POST", "/messages/12/revoke", strings.NewReader(`{"reason":"mistake"}`))
		reqOne.Header.Set("Content-Type", "application/json")
		wOne := httptest.NewRecorder()
		router.ServeHTTP(wOne, reqOne)
		assert.Equal(t, http.StatusOK, wOne.Code)
		assert.True(t, revokeCalled)

		reqBatch, _ := http.NewRequest("POST", "/messages/batch/revoke", strings.NewReader(`{"message_ids":[12,13],"reason":"cleanup"}`))
		reqBatch.Header.Set("Content-Type", "application/json")
		wBatch := httptest.NewRecorder()
		router.ServeHTTP(wBatch, reqBatch)
		assert.Equal(t, http.StatusOK, wBatch.Code)
		assert.True(t, batchCalled)
	})

	t.Run("revoked list and search with date range", func(t *testing.T) {
		searchCalled := false
		dateRangeCalled := false
		handler := handlers.NewMessageHandler(messageServiceStub{
			getRevokedMessagesFn: func(ctx context.Context, userID uint, page, limit int) ([]domainmessage.Message, int64, error) {
				assert.Equal(t, uint(1), userID)
				assert.Equal(t, 2, page)
				assert.Equal(t, 3, limit)
				return []domainmessage.Message{
					{ID: 200, SenderID: 1, RecipientID: 2, Content: "revoked", CreatedAt: now},
				}, 1, nil
			},
			searchMessagesFn: func(ctx context.Context, userID uint, keyword string, page, limit int) ([]domainmessage.Message, int64, error) {
				searchCalled = true
				assert.Equal(t, "hello", keyword)
				return []domainmessage.Message{
					{ID: 1, SenderID: 1, RecipientID: 2, Content: "hello", CreatedAt: now},
				}, 1, nil
			},
			getMessagesByDateRangeFn: func(ctx context.Context, userID uint, startDate, endDate string, page, limit int) ([]domainmessage.Message, int64, error) {
				dateRangeCalled = true
				assert.Equal(t, "2026-01-01", startDate)
				assert.Equal(t, "2026-02-01", endDate)
				return []domainmessage.Message{
					{ID: 2, SenderID: 1, RecipientID: 2, Content: "by-date", CreatedAt: now},
				}, 1, nil
			},
		}, nil, nil, nil)
		router := setupTestRouter()
		router.GET("/messages/revoked", wrapWithAuth(1, handler.GetRevokedMessages))
		router.GET("/messages/search", wrapWithAuth(1, handler.SearchMessages))

		reqRevoked, _ := http.NewRequest("GET", "/messages/revoked?page=2&limit=3", nil)
		wRevoked := httptest.NewRecorder()
		router.ServeHTTP(wRevoked, reqRevoked)
		assert.Equal(t, http.StatusOK, wRevoked.Code)

		reqSearch, _ := http.NewRequest("GET", "/messages/search?keyword=hello&start_date=2026-01-01&end_date=2026-02-01", nil)
		wSearch := httptest.NewRecorder()
		router.ServeHTTP(wSearch, reqSearch)
		assert.Equal(t, http.StatusOK, wSearch.Code)
		assert.True(t, searchCalled)
		assert.True(t, dateRangeCalled)
	})

	t.Run("search keyword required", func(t *testing.T) {
		handler := handlers.NewMessageHandler(messageServiceStub{}, nil, nil, nil)
		router := setupTestRouter()
		router.GET("/messages/search", wrapWithAuth(1, handler.SearchMessages))

		req, _ := http.NewRequest("GET", "/messages/search", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestMessageHandler_OnlineAndConnectGuards(t *testing.T) {
	t.Run("get online users and check user status", func(t *testing.T) {
		manager := ws.NewManager()
		handler := handlers.NewMessageHandler(messageServiceStub{}, nil, manager, &config.Config{})
		router := setupTestRouter()
		router.GET("/messages/online", handler.GetOnlineUsers)
		router.GET("/messages/status/:user_id", handler.CheckUserOnlineStatus)

		reqOnline, _ := http.NewRequest("GET", "/messages/online", nil)
		wOnline := httptest.NewRecorder()
		router.ServeHTTP(wOnline, reqOnline)
		assert.Equal(t, http.StatusOK, wOnline.Code)
		onlineBody := decodeJSONMap(t, wOnline)
		onlineData := onlineBody["data"].(map[string]interface{})
		assert.Equal(t, float64(0), onlineData["online_count"])

		reqStatus, _ := http.NewRequest("GET", "/messages/status/10", nil)
		wStatus := httptest.NewRecorder()
		router.ServeHTTP(wStatus, reqStatus)
		assert.Equal(t, http.StatusOK, wStatus.Code)
		statusBody := decodeJSONMap(t, wStatus)
		statusData := statusBody["data"].(map[string]interface{})
		assert.Equal(t, false, statusData["is_online"])

		reqBad, _ := http.NewRequest("GET", "/messages/status/bad", nil)
		wBad := httptest.NewRecorder()
		router.ServeHTTP(wBad, reqBad)
		assert.Equal(t, http.StatusBadRequest, wBad.Code)
	})

	t.Run("connect websocket requires token", func(t *testing.T) {
		handler := handlers.NewMessageHandler(messageServiceStub{}, nil, ws.NewManager(), &config.Config{})
		router := setupTestRouter()
		router.GET("/messages/connect", handler.ConnectWebSocket)

		req, _ := http.NewRequest("GET", "/messages/connect", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("connect websocket query token disabled", func(t *testing.T) {
		handler := handlers.NewMessageHandler(messageServiceStub{}, nil, ws.NewManager(), &config.Config{
			JWT: config.JWTConfig{
				AllowWSQueryToken: false,
			},
		})
		router := setupTestRouter()
		router.GET("/messages/connect", handler.ConnectWebSocket)

		req, _ := http.NewRequest("GET", "/messages/connect?token=abc", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})

	t.Run("connect websocket revoked token", func(t *testing.T) {
		handler := handlers.NewMessageHandler(
			messageServiceStub{},
			cacheServiceStub{
				existsFn: func(ctx context.Context, key string) bool {
					return true
				},
			},
			ws.NewManager(),
			&config.Config{},
		)
		router := setupTestRouter()
		router.GET("/messages/connect", handler.ConnectWebSocket)

		req, _ := http.NewRequest("GET", "/messages/connect", nil)
		req.Header.Set("Authorization", "Bearer revoked-token")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusUnauthorized, w.Code)
	})
}

func TestMessageHandler_SendRealtimeMessage(t *testing.T) {
	t.Run("success", func(t *testing.T) {
		now := time.Date(2026, 2, 21, 12, 0, 0, 0, time.UTC)
		var botReplyCalled atomic.Bool
		handler := handlers.NewMessageHandler(messageServiceStub{
			sendRealtimeMessageFn: func(ctx context.Context, senderID, recipientID uint, content, subject string) (*domainmessage.Message, error) {
				assert.Equal(t, uint(1), senderID)
				assert.Equal(t, uint(2), recipientID)
				assert.Equal(t, "hello", content)
				assert.Equal(t, "hi", subject)
				return &domainmessage.Message{
					ID:          301,
					SenderID:    senderID,
					RecipientID: recipientID,
					Content:     content,
					Subject:     subject,
					CreatedAt:   now,
				}, nil
			},
			getOrCreateConversationFn: func(ctx context.Context, user1ID, user2ID uint) (*domainmessage.Conversation, error) {
				return &domainmessage.Conversation{ID: 900}, nil
			},
			maybeReplyAsBotFn: func(ctx context.Context, trigger appmessage.BotReplyTrigger) error {
				botReplyCalled.Store(true)
				return nil
			},
		}, nil, ws.NewManager(), nil)
		router := setupTestRouter()
		router.POST("/messages/send", wrapWithAuth(1, handler.SendRealtimeMessage))

		req, _ := http.NewRequest("POST", "/messages/send", strings.NewReader(`{"to_user_id":2,"content":"hello","subject":"hi","message_type":"text"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		body := decodeJSONMap(t, w)
		data := body["data"].(map[string]interface{})
		assert.Equal(t, float64(301), data["message_id"])
		assert.Equal(t, float64(900), data["conversation_id"])
		assert.Equal(t, false, data["recipient_online"])
		assert.Equal(t, false, data["sent"])
		_ = botReplyCalled.Load()
	})

	t.Run("invalid payload", func(t *testing.T) {
		handler := handlers.NewMessageHandler(messageServiceStub{}, nil, ws.NewManager(), nil)
		router := setupTestRouter()
		router.POST("/messages/send", wrapWithAuth(1, handler.SendRealtimeMessage))

		req, _ := http.NewRequest("POST", "/messages/send", strings.NewReader(`{"to_user_id":2}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("send to self", func(t *testing.T) {
		handler := handlers.NewMessageHandler(messageServiceStub{}, nil, ws.NewManager(), nil)
		router := setupTestRouter()
		router.POST("/messages/send", wrapWithAuth(1, handler.SendRealtimeMessage))

		req, _ := http.NewRequest("POST", "/messages/send", strings.NewReader(`{"to_user_id":1,"content":"hello","message_type":"text"}`))
		req.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}

func TestMessageHandler_AdditionalErrorBranches(t *testing.T) {
	t.Run("mark and delete not found", func(t *testing.T) {
		handler := handlers.NewMessageHandler(messageServiceStub{
			markAsReadFn: func(ctx context.Context, messageID, userID uint) error {
				return gorm.ErrRecordNotFound
			},
			deleteMessageFn: func(ctx context.Context, messageID uint, userID uint) error {
				return gorm.ErrRecordNotFound
			},
		}, nil, nil, nil)
		router := setupTestRouter()
		router.PUT("/messages/:id/read", wrapWithAuth(1, handler.MarkAsRead))
		router.DELETE("/messages/:id", wrapWithAuth(1, handler.DeleteMessage))

		reqMark, _ := http.NewRequest("PUT", "/messages/6/read", nil)
		wMark := httptest.NewRecorder()
		router.ServeHTTP(wMark, reqMark)
		assert.Equal(t, http.StatusNotFound, wMark.Code)

		reqDelete, _ := http.NewRequest("DELETE", "/messages/7", nil)
		wDelete := httptest.NewRecorder()
		router.ServeHTTP(wDelete, reqDelete)
		assert.Equal(t, http.StatusNotFound, wDelete.Code)
	})

	t.Run("conversation invalid user id and revoke invalid request", func(t *testing.T) {
		handler := handlers.NewMessageHandler(messageServiceStub{}, nil, nil, nil)
		router := setupTestRouter()
		router.GET("/messages/conversation/:user_id", wrapWithAuth(1, handler.GetConversation))
		router.PUT("/messages/conversation/:user_id/read", wrapWithAuth(1, handler.MarkConversationAsRead))
		router.DELETE("/messages/conversation/:user_id", wrapWithAuth(1, handler.DeleteConversation))
		router.POST("/messages/:id/revoke", wrapWithAuth(1, handler.RevokeMessage))
		router.POST("/messages/batch/revoke", wrapWithAuth(1, handler.BatchRevokeMessages))

		reqConv, _ := http.NewRequest("GET", "/messages/conversation/bad", nil)
		wConv := httptest.NewRecorder()
		router.ServeHTTP(wConv, reqConv)
		assert.Equal(t, http.StatusBadRequest, wConv.Code)

		reqMarkConv, _ := http.NewRequest("PUT", "/messages/conversation/bad/read", nil)
		wMarkConv := httptest.NewRecorder()
		router.ServeHTTP(wMarkConv, reqMarkConv)
		assert.Equal(t, http.StatusBadRequest, wMarkConv.Code)

		reqDeleteConv, _ := http.NewRequest("DELETE", "/messages/conversation/bad", nil)
		wDeleteConv := httptest.NewRecorder()
		router.ServeHTTP(wDeleteConv, reqDeleteConv)
		assert.Equal(t, http.StatusBadRequest, wDeleteConv.Code)

		reqRevokeBadID, _ := http.NewRequest("POST", "/messages/bad/revoke", strings.NewReader(`{"reason":"x"}`))
		reqRevokeBadID.Header.Set("Content-Type", "application/json")
		wRevokeBadID := httptest.NewRecorder()
		router.ServeHTTP(wRevokeBadID, reqRevokeBadID)
		assert.Equal(t, http.StatusBadRequest, wRevokeBadID.Code)

		reqRevokeBadPayload, _ := http.NewRequest("POST", "/messages/1/revoke", strings.NewReader(`{"reason":`))
		reqRevokeBadPayload.Header.Set("Content-Type", "application/json")
		wRevokeBadPayload := httptest.NewRecorder()
		router.ServeHTTP(wRevokeBadPayload, reqRevokeBadPayload)
		assert.Equal(t, http.StatusBadRequest, wRevokeBadPayload.Code)

		reqBatchBadPayload, _ := http.NewRequest("POST", "/messages/batch/revoke", strings.NewReader(`{}`))
		reqBatchBadPayload.Header.Set("Content-Type", "application/json")
		wBatchBadPayload := httptest.NewRecorder()
		router.ServeHTTP(wBatchBadPayload, reqBatchBadPayload)
		assert.Equal(t, http.StatusBadRequest, wBatchBadPayload.Code)
	})
}

func TestMessageHandler_MoreBranches(t *testing.T) {
	t.Run("bulk delete success and bulk read service error", func(t *testing.T) {
		bulkDeleteCalled := false
		handler := handlers.NewMessageHandler(messageServiceStub{
			bulkDeleteFn: func(ctx context.Context, messageIDs []uint, userID uint) error {
				bulkDeleteCalled = true
				assert.Equal(t, []uint{9, 10}, messageIDs)
				assert.Equal(t, uint(1), userID)
				return nil
			},
			bulkMarkAsReadFn: func(ctx context.Context, messageIDs []uint, userID uint) error {
				return gorm.ErrInvalidData
			},
		}, nil, nil, nil)
		router := setupTestRouter()
		router.POST("/messages/bulk/delete", wrapWithAuth(1, handler.BulkDelete))
		router.POST("/messages/bulk/read", wrapWithAuth(1, handler.BulkMarkAsRead))

		reqDelete, _ := http.NewRequest("POST", "/messages/bulk/delete", strings.NewReader(`{"message_ids":[9,10]}`))
		reqDelete.Header.Set("Content-Type", "application/json")
		wDelete := httptest.NewRecorder()
		router.ServeHTTP(wDelete, reqDelete)
		assert.Equal(t, http.StatusOK, wDelete.Code)
		assert.True(t, bulkDeleteCalled)

		reqRead, _ := http.NewRequest("POST", "/messages/bulk/read", strings.NewReader(`{"message_ids":[9,10]}`))
		reqRead.Header.Set("Content-Type", "application/json")
		wRead := httptest.NewRecorder()
		router.ServeHTTP(wRead, reqRead)
		assert.Equal(t, http.StatusInternalServerError, wRead.Code)
	})

	t.Run("delete conversation get-or-create error", func(t *testing.T) {
		handler := handlers.NewMessageHandler(messageServiceStub{
			getOrCreateConversationFn: func(ctx context.Context, user1ID, user2ID uint) (*domainmessage.Conversation, error) {
				return nil, gorm.ErrRecordNotFound
			},
		}, nil, nil, nil)
		router := setupTestRouter()
		router.DELETE("/messages/conversation/:user_id", wrapWithAuth(1, handler.DeleteConversation))

		req, _ := http.NewRequest("DELETE", "/messages/conversation/2", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)
		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("search without date range uses search result directly", func(t *testing.T) {
		dateRangeCalled := false
		handler := handlers.NewMessageHandler(messageServiceStub{
			searchMessagesFn: func(ctx context.Context, userID uint, keyword string, page, limit int) ([]domainmessage.Message, int64, error) {
				assert.Equal(t, "golang", keyword)
				return []domainmessage.Message{
					{ID: 77, SenderID: 1, RecipientID: 2, Content: "golang", CreatedAt: time.Date(2026, 2, 21, 10, 0, 0, 0, time.UTC)},
				}, 1, nil
			},
			getMessagesByDateRangeFn: func(ctx context.Context, userID uint, startDate, endDate string, page, limit int) ([]domainmessage.Message, int64, error) {
				dateRangeCalled = true
				return nil, 0, nil
			},
		}, nil, nil, nil)
		router := setupTestRouter()
		router.GET("/messages/search", wrapWithAuth(1, handler.SearchMessages))

		req, _ := http.NewRequest("GET", "/messages/search?keyword=golang", nil)
		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		assert.Equal(t, http.StatusOK, w.Code)
		assert.False(t, dateRangeCalled)
		body := decodeJSONMap(t, w)
		data := body["data"].([]interface{})
		assert.Len(t, data, 1)
	})

	t.Run("conversation dto nil users and inbox error", func(t *testing.T) {
		handler := handlers.NewMessageHandler(messageServiceStub{
			getConversationsFn: func(ctx context.Context, userID uint, page, limit int) ([]domainmessage.ConversationWithMinimalUser, int64, error) {
				if page == 1 {
					return nil, 0, gorm.ErrInvalidData
				}
				return []domainmessage.ConversationWithMinimalUser{
					{
						ID:                 1,
						User1ID:            1,
						User2ID:            2,
						LastMessageContent: "x",
						LastMessageTime:    time.Date(2026, 2, 21, 12, 0, 0, 0, time.UTC),
						CreatedAt:          time.Date(2026, 2, 21, 12, 0, 0, 0, time.UTC),
						UpdatedAt:          time.Date(2026, 2, 21, 12, 0, 0, 0, time.UTC),
						User1:              nil,
						User2:              nil,
					},
				}, 1, nil
			},
		}, nil, nil, nil)
		router := setupTestRouter()
		router.GET("/messages/inbox", wrapWithAuth(1, handler.GetInbox))
		router.GET("/messages/conversations", wrapWithAuth(1, handler.GetConversations))

		reqInbox, _ := http.NewRequest("GET", "/messages/inbox", nil)
		wInbox := httptest.NewRecorder()
		router.ServeHTTP(wInbox, reqInbox)
		assert.Equal(t, http.StatusInternalServerError, wInbox.Code)

		reqConvs, _ := http.NewRequest("GET", "/messages/conversations?page=2", nil)
		wConvs := httptest.NewRecorder()
		router.ServeHTTP(wConvs, reqConvs)
		assert.Equal(t, http.StatusOK, wConvs.Code)
		body := decodeJSONMap(t, wConvs)
		data := body["data"].([]interface{})
		first := data[0].(map[string]interface{})
		user1 := first["user1"].(map[string]interface{})
		assert.Equal(t, float64(0), user1["id"])
	})
}
