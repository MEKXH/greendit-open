package message

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	appchat "greendit-server/internal/app/chat"
	domainmessage "greendit-server/internal/domain/message"
	"greendit-server/internal/infra/cache"
	cachemocks "greendit-server/internal/infra/cache/mocks"
	"greendit-server/internal/models"
	"greendit-server/internal/ports"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type messageRepoStub struct {
	createMessageFn          func(ctx context.Context, message *domainmessage.Message) (*domainmessage.Message, error)
	getMessageByIDFn         func(ctx context.Context, id uint, userID uint) (*domainmessage.Message, error)
	updateMessageFn          func(ctx context.Context, message *domainmessage.Message) error
	deleteMessageFn          func(ctx context.Context, messageID uint, userID uint) error
	getConversationFn        func(ctx context.Context, userID, otherUserID uint, page, limit int) ([]domainmessage.MessageWithMinimalUser, int64, error)
	getConversationsFn       func(ctx context.Context, userID uint, page, limit int) ([]domainmessage.ConversationWithMinimalUser, int64, error)
	getOrCreateConvFn        func(ctx context.Context, user1ID, user2ID uint) (*domainmessage.Conversation, error)
	deleteConvFn             func(ctx context.Context, conversationID, userID uint) error
	convExistsFn             func(ctx context.Context, user1ID, user2ID uint) (bool, error)
	markAsReadFn             func(ctx context.Context, messageID, userID uint) error
	markConvAsReadFn         func(ctx context.Context, userID, otherUserID uint) error
	markAsDeliveredFn        func(ctx context.Context, messageID uint) error
	bulkMarkAsReadFn         func(ctx context.Context, messageIDs []uint, userID uint) error
	bulkDeleteFn             func(ctx context.Context, messageIDs []uint, userID uint) error
	getUnreadCountFn         func(ctx context.Context, userID uint) (int64, error)
	getUnreadMessagesFn      func(ctx context.Context, userID uint, limit int) ([]domainmessage.Message, error)
	searchMessagesFn         func(ctx context.Context, userID uint, keyword string, page, limit int) ([]domainmessage.Message, int64, error)
	getByDateRangeFn         func(ctx context.Context, userID uint, startDate, endDate string, page, limit int) ([]domainmessage.Message, int64, error)
	getRevokedMessagesFn     func(ctx context.Context, userID uint, page, limit int) ([]domainmessage.Message, int64, error)
	revokeMessageFn          func(ctx context.Context, messageID, userID uint, reason string) error
	batchRevokeMessagesFn    func(ctx context.Context, messageIDs []uint, userID uint, reason string) error
	getUndeliveredMessagesFn func(ctx context.Context, userID uint, limit int) ([]*domainmessage.Message, error)
}

func (s *messageRepoStub) CreateMessage(ctx context.Context, message *domainmessage.Message) (*domainmessage.Message, error) {
	if s.createMessageFn != nil {
		return s.createMessageFn(ctx, message)
	}
	return message, nil
}

func (s *messageRepoStub) GetMessageByID(ctx context.Context, id uint, userID uint) (*domainmessage.Message, error) {
	if s.getMessageByIDFn != nil {
		return s.getMessageByIDFn(ctx, id, userID)
	}
	return &domainmessage.Message{ID: id}, nil
}

func (s *messageRepoStub) UpdateMessage(ctx context.Context, message *domainmessage.Message) error {
	if s.updateMessageFn != nil {
		return s.updateMessageFn(ctx, message)
	}
	return nil
}

func (s *messageRepoStub) DeleteMessage(ctx context.Context, messageID uint, userID uint) error {
	if s.deleteMessageFn != nil {
		return s.deleteMessageFn(ctx, messageID, userID)
	}
	return nil
}

func (s *messageRepoStub) GetConversation(ctx context.Context, userID, otherUserID uint, page, limit int) ([]domainmessage.MessageWithMinimalUser, int64, error) {
	if s.getConversationFn != nil {
		return s.getConversationFn(ctx, userID, otherUserID, page, limit)
	}
	return []domainmessage.MessageWithMinimalUser{}, 0, nil
}

func (s *messageRepoStub) GetConversations(ctx context.Context, userID uint, page, limit int) ([]domainmessage.ConversationWithMinimalUser, int64, error) {
	if s.getConversationsFn != nil {
		return s.getConversationsFn(ctx, userID, page, limit)
	}
	return []domainmessage.ConversationWithMinimalUser{}, 0, nil
}

func (s *messageRepoStub) GetOrCreateConversation(ctx context.Context, user1ID, user2ID uint) (*domainmessage.Conversation, error) {
	if s.getOrCreateConvFn != nil {
		return s.getOrCreateConvFn(ctx, user1ID, user2ID)
	}
	return &domainmessage.Conversation{ID: 1, User1ID: user1ID, User2ID: user2ID}, nil
}

func (s *messageRepoStub) DeleteConversation(ctx context.Context, conversationID, userID uint) error {
	if s.deleteConvFn != nil {
		return s.deleteConvFn(ctx, conversationID, userID)
	}
	return nil
}

func (s *messageRepoStub) ConversationExists(ctx context.Context, user1ID, user2ID uint) (bool, error) {
	if s.convExistsFn != nil {
		return s.convExistsFn(ctx, user1ID, user2ID)
	}
	return true, nil
}

func (s *messageRepoStub) MarkAsRead(ctx context.Context, messageID, userID uint) error {
	if s.markAsReadFn != nil {
		return s.markAsReadFn(ctx, messageID, userID)
	}
	return nil
}

func (s *messageRepoStub) MarkConversationAsRead(ctx context.Context, userID, otherUserID uint) error {
	if s.markConvAsReadFn != nil {
		return s.markConvAsReadFn(ctx, userID, otherUserID)
	}
	return nil
}

func (s *messageRepoStub) MarkAsDelivered(ctx context.Context, messageID uint) error {
	if s.markAsDeliveredFn != nil {
		return s.markAsDeliveredFn(ctx, messageID)
	}
	return nil
}

func (s *messageRepoStub) BulkMarkAsRead(ctx context.Context, messageIDs []uint, userID uint) error {
	if s.bulkMarkAsReadFn != nil {
		return s.bulkMarkAsReadFn(ctx, messageIDs, userID)
	}
	return nil
}

func (s *messageRepoStub) BulkDelete(ctx context.Context, messageIDs []uint, userID uint) error {
	if s.bulkDeleteFn != nil {
		return s.bulkDeleteFn(ctx, messageIDs, userID)
	}
	return nil
}

func (s *messageRepoStub) GetUnreadCount(ctx context.Context, userID uint) (int64, error) {
	if s.getUnreadCountFn != nil {
		return s.getUnreadCountFn(ctx, userID)
	}
	return 0, nil
}

func (s *messageRepoStub) GetUnreadMessages(ctx context.Context, userID uint, limit int) ([]domainmessage.Message, error) {
	if s.getUnreadMessagesFn != nil {
		return s.getUnreadMessagesFn(ctx, userID, limit)
	}
	return []domainmessage.Message{}, nil
}

func (s *messageRepoStub) SearchMessages(ctx context.Context, userID uint, keyword string, page, limit int) ([]domainmessage.Message, int64, error) {
	if s.searchMessagesFn != nil {
		return s.searchMessagesFn(ctx, userID, keyword, page, limit)
	}
	return []domainmessage.Message{}, 0, nil
}

func (s *messageRepoStub) GetMessagesByDateRange(ctx context.Context, userID uint, startDate, endDate string, page, limit int) ([]domainmessage.Message, int64, error) {
	if s.getByDateRangeFn != nil {
		return s.getByDateRangeFn(ctx, userID, startDate, endDate, page, limit)
	}
	return []domainmessage.Message{}, 0, nil
}

func (s *messageRepoStub) GetRevokedMessages(ctx context.Context, userID uint, page, limit int) ([]domainmessage.Message, int64, error) {
	if s.getRevokedMessagesFn != nil {
		return s.getRevokedMessagesFn(ctx, userID, page, limit)
	}
	return []domainmessage.Message{}, 0, nil
}

func (s *messageRepoStub) RevokeMessage(ctx context.Context, messageID, userID uint, reason string) error {
	if s.revokeMessageFn != nil {
		return s.revokeMessageFn(ctx, messageID, userID, reason)
	}
	return nil
}

func (s *messageRepoStub) BatchRevokeMessages(ctx context.Context, messageIDs []uint, userID uint, reason string) error {
	if s.batchRevokeMessagesFn != nil {
		return s.batchRevokeMessagesFn(ctx, messageIDs, userID, reason)
	}
	return nil
}

func (s *messageRepoStub) GetUndeliveredMessages(ctx context.Context, userID uint, limit int) ([]*domainmessage.Message, error) {
	if s.getUndeliveredMessagesFn != nil {
		return s.getUndeliveredMessagesFn(ctx, userID, limit)
	}
	return []*domainmessage.Message{}, nil
}

type recordingPushProvider struct {
	mu         sync.Mutex
	sentTo     []uint
	sentMsgs   []ports.PushMessage
	sendFn     func(ctx context.Context, userID uint, msg ports.PushMessage) bool
	isOnlineFn func(ctx context.Context, userID uint) bool
	onlineFn   func(ctx context.Context) []uint
}

func (s *recordingPushProvider) SendToUserWithContext(ctx context.Context, userID uint, msg ports.PushMessage) bool {
	s.mu.Lock()
	s.sentTo = append(s.sentTo, userID)
	s.sentMsgs = append(s.sentMsgs, msg)
	s.mu.Unlock()
	if s.sendFn != nil {
		return s.sendFn(ctx, userID, msg)
	}
	return true
}

func (s *recordingPushProvider) IsUserOnlineWithContext(ctx context.Context, userID uint) bool {
	if s.isOnlineFn != nil {
		return s.isOnlineFn(ctx, userID)
	}
	return false
}

func (s *recordingPushProvider) GetOnlineUsersWithContext(ctx context.Context) []uint {
	if s.onlineFn != nil {
		return s.onlineFn(ctx)
	}
	return nil
}

func (s *recordingPushProvider) Snapshot() ([]uint, []ports.PushMessage) {
	s.mu.Lock()
	defer s.mu.Unlock()
	to := append([]uint(nil), s.sentTo...)
	msgs := append([]ports.PushMessage(nil), s.sentMsgs...)
	return to, msgs
}

type chatServiceStub struct {
	getBotUserFn func(ctx context.Context) (*models.User, error)
	replyFn      func(ctx context.Context, userID uint, message string, history []appchat.HistoryMessage) (string, error)
	replyCalls   int
	lastHistory  []appchat.HistoryMessage
}

func (s *chatServiceStub) Reply(ctx context.Context, userID uint, message string, history []appchat.HistoryMessage) (string, error) {
	s.replyCalls++
	s.lastHistory = history
	if s.replyFn != nil {
		return s.replyFn(ctx, userID, message, history)
	}
	return "ok", nil
}

func (s *chatServiceStub) EnsureBotUser(ctx context.Context) error {
	return nil
}

func (s *chatServiceStub) GetBotUser(ctx context.Context) (*models.User, error) {
	if s.getBotUserFn != nil {
		return s.getBotUserFn(ctx)
	}
	return &models.User{ID: 100, Username: "客服机器人"}, nil
}

func TestSendRealtimeMessage_ValidationAndRepoError(t *testing.T) {
	ctx := context.Background()
	cacheSvc := cachemocks.NewMockCacheService(t)
	cacheSvc.EXPECT().Delete(mock.Anything, mock.Anything).Return(nil).Maybe()
	cacheSvc.EXPECT().Incr(mock.Anything, mock.Anything).Return(int64(1), nil).Maybe()

	push := &recordingPushProvider{
		sendFn: func(ctx context.Context, userID uint, msg ports.PushMessage) bool { return true },
	}

	createCalled := false
	repo := &messageRepoStub{
		createMessageFn: func(ctx context.Context, message *domainmessage.Message) (*domainmessage.Message, error) {
			createCalled = true
			return &domainmessage.Message{
				ID:          101,
				SenderID:    message.SenderID,
				RecipientID: message.RecipientID,
				Content:     message.Content,
				Subject:     message.Subject,
				CreatedAt:   time.Now(),
			}, nil
		},
	}
	svc := NewService(repo, push, cacheSvc, nil).(*service)

	msg, err := svc.SendRealtimeMessage(ctx, 1, 2, "", "hello")
	require.Error(t, err)
	require.Nil(t, msg)
	require.False(t, createCalled)

	repoErr := errors.New("db write failed")
	repo.createMessageFn = func(ctx context.Context, message *domainmessage.Message) (*domainmessage.Message, error) {
		return nil, repoErr
	}
	msg, err = svc.SendRealtimeMessage(ctx, 1, 2, "hello", "subject")
	require.ErrorIs(t, err, repoErr)
	require.Nil(t, msg)

	repo.createMessageFn = func(ctx context.Context, message *domainmessage.Message) (*domainmessage.Message, error) {
		return &domainmessage.Message{
			ID:          201,
			SenderID:    message.SenderID,
			RecipientID: message.RecipientID,
			Content:     message.Content,
			Subject:     message.Subject,
			CreatedAt:   time.Now(),
		}, nil
	}
	msg, err = svc.SendRealtimeMessage(ctx, 1, 2, "hello", "subject")
	require.NoError(t, err)
	require.NotNil(t, msg)
	require.Equal(t, uint(201), msg.ID)
}

func TestOrchestrateMessagePostSend_PropagatesCacheErrorAndStillPushes(t *testing.T) {
	ctx := context.Background()
	cacheSvc := cachemocks.NewMockCacheService(t)
	push := &recordingPushProvider{
		sendFn: func(ctx context.Context, userID uint, msg ports.PushMessage) bool { return false },
	}
	svc := NewService(&messageRepoStub{}, push, cacheSvc, nil).(*service)

	msg := &domainmessage.Message{
		ID:          88,
		SenderID:    10,
		RecipientID: 5,
		Content:     "hello",
		CreatedAt:   time.Now(),
	}
	conversationKey := cache.NewCacheKeyBuilder("greendit").GetMessageConversationKey(5, 10, 1, 20)
	unreadKey := cache.NewCacheKeyBuilder("greendit").GetMessageUnreadCountKey(5)

	cacheSvc.EXPECT().Delete(mock.Anything, conversationKey).Return(nil).Once()
	cacheSvc.EXPECT().Incr(mock.Anything, unreadKey).Return(int64(0), errors.New("redis down")).Once()

	err := svc.orchestrateMessagePostSend(ctx, msg)
	require.Error(t, err)
	require.Contains(t, err.Error(), "redis down")

	_, sentMsgs := push.Snapshot()
	require.Len(t, sentMsgs, 1)
	assert.Equal(t, "chat", sentMsgs[0].Type)
	assert.Equal(t, msg.ID, sentMsgs[0].MessageID)
	assert.Equal(t, msg.Content, sentMsgs[0].Content)
}

func TestInvalidateConversationMessagesCache_SortsUserIDs(t *testing.T) {
	ctx := context.Background()
	cacheSvc := cachemocks.NewMockCacheService(t)
	svc := NewService(&messageRepoStub{}, &recordingPushProvider{}, cacheSvc, nil).(*service)

	key := cache.NewCacheKeyBuilder("greendit").GetMessageConversationKey(2, 9, 1, 20)
	cacheSvc.EXPECT().Delete(mock.Anything, key).Return(nil).Once()

	svc.invalidateConversationMessagesCache(ctx, 9, 2)
}

func TestPushOfflineMessages_DeliveryFlow(t *testing.T) {
	ctx := context.Background()
	delivered := make([]uint, 0)
	now := time.Now()
	repo := &messageRepoStub{
		getUndeliveredMessagesFn: func(ctx context.Context, userID uint, limit int) ([]*domainmessage.Message, error) {
			return []*domainmessage.Message{
				{ID: 1, SenderID: 10, RecipientID: userID, Content: "m1", CreatedAt: now},
				{ID: 2, SenderID: 10, RecipientID: userID, Content: "m2", CreatedAt: now},
			}, nil
		},
		markAsDeliveredFn: func(ctx context.Context, messageID uint) error {
			delivered = append(delivered, messageID)
			return nil
		},
	}
	push := &recordingPushProvider{
		sendFn: func(ctx context.Context, userID uint, msg ports.PushMessage) bool {
			return msg.MessageID == 1
		},
	}
	svc := NewService(repo, push, cachemocks.NewMockCacheService(t), nil).(*service)

	err := svc.PushOfflineMessages(ctx, 99)
	require.NoError(t, err)
	require.Equal(t, []uint{1}, delivered)

	repo.getUndeliveredMessagesFn = func(ctx context.Context, userID uint, limit int) ([]*domainmessage.Message, error) {
		return nil, errors.New("query failed")
	}
	err = svc.PushOfflineMessages(ctx, 99)
	require.Error(t, err)
	require.Contains(t, err.Error(), "query failed")
}

func TestMessageService_PassThroughMethods(t *testing.T) {
	ctx := context.Background()
	repo := &messageRepoStub{
		createMessageFn: func(ctx context.Context, message *domainmessage.Message) (*domainmessage.Message, error) {
			return &domainmessage.Message{ID: 1, Content: message.Content, SenderID: message.SenderID, RecipientID: message.RecipientID}, nil
		},
		getMessageByIDFn: func(ctx context.Context, id uint, userID uint) (*domainmessage.Message, error) {
			return &domainmessage.Message{ID: id}, nil
		},
		getConversationFn: func(ctx context.Context, userID, otherUserID uint, page, limit int) ([]domainmessage.MessageWithMinimalUser, int64, error) {
			return []domainmessage.MessageWithMinimalUser{{ID: 1}}, 1, nil
		},
		getConversationsFn: func(ctx context.Context, userID uint, page, limit int) ([]domainmessage.ConversationWithMinimalUser, int64, error) {
			return []domainmessage.ConversationWithMinimalUser{{ID: 2}}, 1, nil
		},
		getOrCreateConvFn: func(ctx context.Context, user1ID, user2ID uint) (*domainmessage.Conversation, error) {
			return &domainmessage.Conversation{ID: 3}, nil
		},
		convExistsFn: func(ctx context.Context, user1ID, user2ID uint) (bool, error) {
			return true, nil
		},
		getUnreadCountFn: func(ctx context.Context, userID uint) (int64, error) {
			return 5, nil
		},
		getUnreadMessagesFn: func(ctx context.Context, userID uint, limit int) ([]domainmessage.Message, error) {
			return []domainmessage.Message{{ID: 4}}, nil
		},
		searchMessagesFn: func(ctx context.Context, userID uint, keyword string, page, limit int) ([]domainmessage.Message, int64, error) {
			return []domainmessage.Message{{ID: 5}}, 1, nil
		},
		getByDateRangeFn: func(ctx context.Context, userID uint, startDate, endDate string, page, limit int) ([]domainmessage.Message, int64, error) {
			return []domainmessage.Message{{ID: 6}}, 1, nil
		},
		getRevokedMessagesFn: func(ctx context.Context, userID uint, page, limit int) ([]domainmessage.Message, int64, error) {
			return []domainmessage.Message{{ID: 7}}, 1, nil
		},
	}
	svc := NewService(repo, &recordingPushProvider{}, cachemocks.NewMockCacheService(t), nil).(*service)

	created, err := svc.CreateMessage(ctx, &domainmessage.Message{SenderID: 1, RecipientID: 2, Content: "hello", Subject: "s"})
	require.NoError(t, err)
	require.Equal(t, uint(1), created.ID)

	_, err = svc.GetMessageByID(ctx, 1, 2)
	require.NoError(t, err)
	require.NoError(t, svc.UpdateMessage(ctx, &domainmessage.Message{ID: 1}))
	require.NoError(t, svc.DeleteMessage(ctx, 1, 2))
	_, _, err = svc.GetConversation(ctx, 1, 2, 1, 20)
	require.NoError(t, err)
	require.NoError(t, svc.MarkConversationAsRead(ctx, 1, 2))
	require.NoError(t, svc.MarkAsRead(ctx, 1, 2))
	require.NoError(t, svc.MarkAsDelivered(ctx, 1))
	_, err = svc.GetUnreadCount(ctx, 1)
	require.NoError(t, err)
	_, err = svc.GetUnreadMessages(ctx, 1, 20)
	require.NoError(t, err)
	require.NoError(t, svc.BulkMarkAsRead(ctx, []uint{1, 2}, 1))
	require.NoError(t, svc.BulkDelete(ctx, []uint{1, 2}, 1))
	_, _, err = svc.SearchMessages(ctx, 1, "k", 1, 20)
	require.NoError(t, err)
	_, _, err = svc.GetMessagesByDateRange(ctx, 1, "2026-01-01", "2026-01-31", 1, 20)
	require.NoError(t, err)
	_, _, err = svc.GetConversations(ctx, 1, 1, 20)
	require.NoError(t, err)
	_, err = svc.GetOrCreateConversation(ctx, 1, 2)
	require.NoError(t, err)
	require.NoError(t, svc.DeleteConversation(ctx, 1, 1))
	_, err = svc.ConversationExists(ctx, 1, 2)
	require.NoError(t, err)
	require.NoError(t, svc.RevokeMessage(ctx, 1, 1, "reason"))
	require.NoError(t, svc.BatchRevokeMessages(ctx, []uint{1, 2}, 1, "reason"))
	_, _, err = svc.GetRevokedMessages(ctx, 1, 1, 20)
	require.NoError(t, err)
}

func TestBuildChatHistory_WhenConversationQueryFails(t *testing.T) {
	repo := &messageRepoStub{
		getConversationFn: func(ctx context.Context, userID, otherUserID uint, page, limit int) ([]domainmessage.MessageWithMinimalUser, int64, error) {
			return nil, 0, errors.New("query failed")
		},
	}
	svc := NewService(repo, &recordingPushProvider{}, cachemocks.NewMockCacheService(t), nil).(*service)

	history := svc.buildChatHistory(context.Background(), 1, 2, 0, time.Time{})
	require.Nil(t, history)
}

func TestMaybeReplyAsBot_BranchesAndSuccess(t *testing.T) {
	ctx := context.Background()

	t.Run("chat service nil", func(t *testing.T) {
		svc := NewService(&messageRepoStub{}, &recordingPushProvider{}, cachemocks.NewMockCacheService(t), nil).(*service)
		err := svc.MaybeReplyAsBot(ctx, BotReplyTrigger{SenderID: 1, RecipientID: 2, UserContent: "hi"})
		require.NoError(t, err)
	})

	t.Run("get bot user error", func(t *testing.T) {
		chatStub := &chatServiceStub{
			getBotUserFn: func(ctx context.Context) (*models.User, error) {
				return nil, errors.New("bot unavailable")
			},
		}
		svc := NewService(&messageRepoStub{}, &recordingPushProvider{}, cachemocks.NewMockCacheService(t), chatStub).(*service)
		err := svc.MaybeReplyAsBot(ctx, BotReplyTrigger{SenderID: 1, RecipientID: 2, UserContent: "hi"})
		require.Error(t, err)
		require.Contains(t, err.Error(), "get bot user")
	})

	t.Run("recipient is not bot", func(t *testing.T) {
		chatStub := &chatServiceStub{
			getBotUserFn: func(ctx context.Context) (*models.User, error) {
				return &models.User{ID: 999, Username: "客服机器人"}, nil
			},
		}
		svc := NewService(&messageRepoStub{}, &recordingPushProvider{}, cachemocks.NewMockCacheService(t), chatStub).(*service)
		err := svc.MaybeReplyAsBot(ctx, BotReplyTrigger{SenderID: 1, RecipientID: 2, UserContent: "hi"})
		require.NoError(t, err)
		require.Equal(t, 0, chatStub.replyCalls)
	})

	t.Run("reply error", func(t *testing.T) {
		repo := &messageRepoStub{
			getConversationFn: func(ctx context.Context, userID, otherUserID uint, page, limit int) ([]domainmessage.MessageWithMinimalUser, int64, error) {
				return []domainmessage.MessageWithMinimalUser{}, 0, nil
			},
		}
		chatStub := &chatServiceStub{
			getBotUserFn: func(ctx context.Context) (*models.User, error) {
				return &models.User{ID: 2, Username: "客服机器人"}, nil
			},
			replyFn: func(ctx context.Context, userID uint, message string, history []appchat.HistoryMessage) (string, error) {
				return "", errors.New("upstream error")
			},
		}
		svc := NewService(repo, &recordingPushProvider{}, cachemocks.NewMockCacheService(t), chatStub).(*service)
		err := svc.MaybeReplyAsBot(ctx, BotReplyTrigger{SenderID: 1, RecipientID: 2, UserContent: "hi"})
		require.Error(t, err)
		require.Contains(t, err.Error(), "chat reply")
	})

	t.Run("send realtime error", func(t *testing.T) {
		cacheSvc := cachemocks.NewMockCacheService(t)
		cacheSvc.EXPECT().Delete(mock.Anything, mock.Anything).Return(nil).Maybe()
		cacheSvc.EXPECT().Incr(mock.Anything, mock.Anything).Return(int64(1), nil).Maybe()

		repo := &messageRepoStub{
			getConversationFn: func(ctx context.Context, userID, otherUserID uint, page, limit int) ([]domainmessage.MessageWithMinimalUser, int64, error) {
				return []domainmessage.MessageWithMinimalUser{}, 0, nil
			},
			createMessageFn: func(ctx context.Context, message *domainmessage.Message) (*domainmessage.Message, error) {
				return nil, errors.New("insert failed")
			},
		}
		chatStub := &chatServiceStub{
			getBotUserFn: func(ctx context.Context) (*models.User, error) {
				return &models.User{ID: 2, Username: "客服机器人"}, nil
			},
			replyFn: func(ctx context.Context, userID uint, message string, history []appchat.HistoryMessage) (string, error) {
				return "reply", nil
			},
		}
		svc := NewService(repo, &recordingPushProvider{}, cacheSvc, chatStub).(*service)
		err := svc.MaybeReplyAsBot(ctx, BotReplyTrigger{SenderID: 1, RecipientID: 2, UserContent: "hi"})
		require.Error(t, err)
		require.Contains(t, err.Error(), "send bot reply message")
	})

	t.Run("success with push payload", func(t *testing.T) {
		cacheSvc := cachemocks.NewMockCacheService(t)
		cacheSvc.EXPECT().Delete(mock.Anything, mock.Anything).Return(nil).Maybe()
		cacheSvc.EXPECT().Incr(mock.Anything, mock.Anything).Return(int64(1), nil).Maybe()

		repo := &messageRepoStub{
			getConversationFn: func(ctx context.Context, userID, otherUserID uint, page, limit int) ([]domainmessage.MessageWithMinimalUser, int64, error) {
				return []domainmessage.MessageWithMinimalUser{
					{ID: 1, SenderID: userID, RecipientID: otherUserID, Content: "之前消息", CreatedAt: time.Now().Add(-time.Minute)},
				}, 1, nil
			},
			createMessageFn: func(ctx context.Context, message *domainmessage.Message) (*domainmessage.Message, error) {
				return &domainmessage.Message{
					ID:          301,
					SenderID:    message.SenderID,
					RecipientID: message.RecipientID,
					Content:     message.Content,
					Subject:     message.Subject,
					CreatedAt:   time.Now(),
				}, nil
			},
		}
		push := &recordingPushProvider{
			sendFn: func(ctx context.Context, userID uint, msg ports.PushMessage) bool { return true },
			isOnlineFn: func(ctx context.Context, userID uint) bool {
				return true
			},
		}
		chatStub := &chatServiceStub{
			getBotUserFn: func(ctx context.Context) (*models.User, error) {
				return &models.User{ID: 2, Username: "客服机器人"}, nil
			},
			replyFn: func(ctx context.Context, userID uint, message string, history []appchat.HistoryMessage) (string, error) {
				require.NotEmpty(t, history)
				return "自动回复", nil
			},
		}
		svc := NewService(repo, push, cacheSvc, chatStub).(*service)
		err := svc.MaybeReplyAsBot(ctx, BotReplyTrigger{
			SenderID:           1,
			RecipientID:        2,
			UserContent:        "你好",
			TriggerMessageID:   100,
			TriggerMessageTime: time.Now(),
			ConversationID:     500,
		})
		require.NoError(t, err)
		require.Equal(t, 1, chatStub.replyCalls)

		_, sentMsgs := push.Snapshot()
		require.NotEmpty(t, sentMsgs)

		foundBotPayload := false
		for _, msg := range sentMsgs {
			if msg.Data == nil {
				continue
			}
			data, ok := msg.Data.(map[string]interface{})
			if !ok {
				continue
			}
			if isBotReply, ok := data["is_bot_reply"].(bool); ok && isBotReply {
				foundBotPayload = true
				assert.Equal(t, uint(500), data["conversation_id"])
				assert.Equal(t, uint(301), data["message_id"])
				assert.Equal(t, true, data["is_delivered"])
			}
		}
		assert.True(t, foundBotPayload, "expected bot reply payload in pushed messages")
	})
}

func TestCreateMessage_ValidationErrors(t *testing.T) {
	ctx := context.Background()
	repoCalled := false
	repo := &messageRepoStub{
		createMessageFn: func(ctx context.Context, message *domainmessage.Message) (*domainmessage.Message, error) {
			repoCalled = true
			return message, nil
		},
	}
	svc := NewService(repo, &recordingPushProvider{}, cachemocks.NewMockCacheService(t), nil).(*service)

	created, err := svc.CreateMessage(ctx, nil)
	require.Nil(t, created)
	require.Error(t, err)
	require.Contains(t, err.Error(), "消息不能为空")
	require.False(t, repoCalled)

	created, err = svc.CreateMessage(ctx, &domainmessage.Message{
		SenderID:    1,
		RecipientID: 1,
		Content:     "hello",
		Subject:     "s",
	})
	require.Nil(t, created)
	require.Error(t, err)
	require.Contains(t, err.Error(), "不允许向自己发送私信")
	require.False(t, repoCalled)
}

func TestBuildHistoryFromMessages_FiltersByTriggerAndInfersRole(t *testing.T) {
	base := time.Now().Add(-10 * time.Minute)
	triggerTime := base.Add(2 * time.Minute)

	msgs := []domainmessage.MessageWithMinimalUser{
		{ID: 6, SenderID: 1, RecipientID: 2, Content: "future", CreatedAt: base.Add(3 * time.Minute)},              // should be filtered by time
		{ID: 5, SenderID: 0, RecipientID: 1, Content: "same-time-higher-id", CreatedAt: triggerTime},               // should be filtered by same-time higher id
		{ID: 4, SenderID: 1, RecipientID: 2, Content: "trigger", CreatedAt: triggerTime},                           // should be filtered by trigger id
		{ID: 3, SenderID: 0, RecipientID: 2, Content: " recipient-as-user ", CreatedAt: base.Add(1 * time.Minute)}, // recipient branch
		{ID: 2, SenderID: 2, RecipientID: 1, Content: " assistant-reply ", CreatedAt: base.Add(1 * time.Minute)},
		{ID: 1, SenderID: 1, RecipientID: 2, Content: " first-user-msg ", CreatedAt: base},
		{ID: 0, SenderID: 0, RecipientID: 0, Content: "no-role", CreatedAt: base}, // no role
		{ID: 9, SenderID: 1, RecipientID: 2, Content: "   ", CreatedAt: base},     // empty content
	}

	history := buildHistoryFromMessages(msgs, 2, 4, triggerTime)
	require.Equal(t, []appchat.HistoryMessage{
		{Role: "user", Content: "first-user-msg"},
		{Role: "assistant", Content: "assistant-reply"},
		{Role: "user", Content: "recipient-as-user"},
	}, history)
}

func TestInferHistoryRole_AllBranches(t *testing.T) {
	tests := []struct {
		name     string
		msg      domainmessage.MessageWithMinimalUser
		botUser  uint
		wantRole string
		wantOK   bool
	}{
		{
			name:     "sender id equals bot => assistant",
			msg:      domainmessage.MessageWithMinimalUser{SenderID: 9},
			botUser:  9,
			wantRole: "assistant",
			wantOK:   true,
		},
		{
			name:     "sender id not bot => user",
			msg:      domainmessage.MessageWithMinimalUser{SenderID: 2},
			botUser:  9,
			wantRole: "user",
			wantOK:   true,
		},
		{
			name:     "recipient id equals bot => user",
			msg:      domainmessage.MessageWithMinimalUser{RecipientID: 9},
			botUser:  9,
			wantRole: "user",
			wantOK:   true,
		},
		{
			name:     "recipient id not bot => assistant",
			msg:      domainmessage.MessageWithMinimalUser{RecipientID: 3},
			botUser:  9,
			wantRole: "assistant",
			wantOK:   true,
		},
		{
			name:     "sender pointer equals bot => assistant",
			msg:      domainmessage.MessageWithMinimalUser{Sender: &domainmessage.MinimalUser{ID: 9}},
			botUser:  9,
			wantRole: "assistant",
			wantOK:   true,
		},
		{
			name:     "sender pointer not bot => user",
			msg:      domainmessage.MessageWithMinimalUser{Sender: &domainmessage.MinimalUser{ID: 1}},
			botUser:  9,
			wantRole: "user",
			wantOK:   true,
		},
		{
			name:     "recipient pointer equals bot => user",
			msg:      domainmessage.MessageWithMinimalUser{Recipient: &domainmessage.MinimalUser{ID: 9}},
			botUser:  9,
			wantRole: "user",
			wantOK:   true,
		},
		{
			name:     "recipient pointer not bot => assistant",
			msg:      domainmessage.MessageWithMinimalUser{Recipient: &domainmessage.MinimalUser{ID: 3}},
			botUser:  9,
			wantRole: "assistant",
			wantOK:   true,
		},
		{
			name:     "no sender and no recipient => unknown",
			msg:      domainmessage.MessageWithMinimalUser{},
			botUser:  9,
			wantRole: "",
			wantOK:   false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			role, ok := inferHistoryRole(tt.msg, tt.botUser)
			assert.Equal(t, tt.wantRole, role)
			assert.Equal(t, tt.wantOK, ok)
		})
	}
}
