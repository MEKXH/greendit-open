// Package message 提供消息相关的应用层服务（当前为仓储适配器的薄封装）
package message

import (
	"context"
	"errors"
	appchat "greendit-server/internal/app/chat"
	"sync"
	"time"

	"greendit-server/internal/asyncx"
	domainmessage "greendit-server/internal/domain/message"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/ports"

	"go.uber.org/zap"
)

// service 是消息模块的应用层服务实现
type service struct {
	repo         ports.MessageRepository
	pushProvider ports.RealtimePushProvider
	cacheService cache.CacheService
	keyBuilder   *cache.CacheKeyBuilder
	chatService  appchat.Service
	botReplyMu   sync.Map // 按用户 ID 加锁，避免同一用户并发触发 bot 回复
}

// NewService 创建新的消息应用层服务
func NewService(repo ports.MessageRepository, pushProvider ports.RealtimePushProvider, cacheService cache.CacheService, chatService appchat.Service) Service {
	return &service{
		repo:         repo,
		pushProvider: pushProvider,
		cacheService: cacheService,
		keyBuilder:   cache.NewCacheKeyBuilder("greendit"),
		chatService:  chatService,
	}
}

// SendRealtimeMessage 发送实时消息校验 → 持久化 → 异步编排缓存更新与实时推送
func (s *service) SendRealtimeMessage(ctx context.Context, senderID, recipientID uint, content, subject string) (*domainmessage.Message, error) {
	msg := &domainmessage.Message{
		SenderID:    senderID,
		RecipientID: recipientID,
		Content:     content,
		Subject:     subject,
	}
	if err := validateMessage(msg); err != nil {
		return nil, err
	}

	// 1. 持久化
	createdMsg, err := s.repo.CreateMessage(ctx, msg)
	if err != nil {
		return nil, err
	}

	// 2. 异步编排：缓存更新与实时推送（派生可观测异步上下文）
	asyncx.Launch(ctx, "message.post_send", 5*time.Second, func(taskCtx context.Context) error {
		return s.orchestrateMessagePostSend(taskCtx, createdMsg)
	},
		zap.Uint("message_id", createdMsg.ID),
		zap.Uint("sender_id", senderID),
		zap.Uint("recipient_id", recipientID),
	)

	return createdMsg, nil
}

// orchestrateMessagePostSend 消息发送后的异步编排：失效缓存 → 更新未读计数 → 实时推送
func (s *service) orchestrateMessagePostSend(ctx context.Context, msg *domainmessage.Message) error {
	var opErr error

	// 失效对话Message缓存（第一页），防止刷新后读到旧数据
	s.invalidateConversationMessagesCache(ctx, msg.SenderID, msg.RecipientID)

	// 更新未读计数缓存
	unreadKey := s.keyBuilder.GetMessageUnreadCountKey(msg.RecipientID)
	if _, err := s.cacheService.Incr(ctx, unreadKey); err != nil {
		opErr = errors.Join(opErr, err)
	}

	// 实时推送
	pushMsg := ports.PushMessage{
		Type:      "chat",
		From:      msg.SenderID,
		To:        msg.RecipientID,
		MessageID: msg.ID,
		Content:   msg.Content,
		Timestamp: time.Now().UnixMilli(),
	}
	if !s.pushProvider.SendToUserWithContext(ctx, msg.RecipientID, pushMsg) {
		// 发送失败通常UserOffline，不影响主流程，但需要可观测
		logger.Warn("realtime message push was not delivered",
			zap.Uint("message_id", msg.ID),
			zap.Uint("recipient_id", msg.RecipientID),
		)
	}

	return opErr
}

// invalidateConversationMessagesCache 失效双方对话的第一页缓存
func (s *service) invalidateConversationMessagesCache(ctx context.Context, userID1, userID2 uint) {
	if userID1 > userID2 {
		userID1, userID2 = userID2, userID1
	}
	key := s.keyBuilder.GetMessageConversationKey(userID1, userID2, 1, 20)
	if err := s.cacheService.Delete(ctx, key); err != nil {
		logger.Warn("failed to invalidate conversation messages cache",
			zap.Uint("user1", userID1),
			zap.Uint("user2", userID2),
			zap.Error(err),
		)
	}
}

// HandleUserOnline 处理用户上线事件，在缓存中设置在线状态
func (s *service) HandleUserOnline(ctx context.Context, userID uint) error {
	key := s.keyBuilder.GetMessageUserOnlineKey(userID)
	return s.cacheService.Set(ctx, key, true, 10*time.Minute)
}

// HandleUserOffline 处理用户下线事件，从缓存中移除在线状态
func (s *service) HandleUserOffline(ctx context.Context, userID uint) error {
	key := s.keyBuilder.GetMessageUserOnlineKey(userID)
	return s.cacheService.Delete(ctx, key)
}

// GetOnlineUsers 获取当前在线用户列表
func (s *service) GetOnlineUsers(ctx context.Context) []uint {
	return s.pushProvider.GetOnlineUsersWithContext(ctx)
}

// IsUserOnline 检查用户是否在线
func (s *service) IsUserOnline(ctx context.Context, userID uint) bool {
	return s.pushProvider.IsUserOnlineWithContext(ctx, userID)
}

// PushOfflineMessages 推送用户离线期间的未送达消息
func (s *service) PushOfflineMessages(ctx context.Context, userID uint) error {
	messages, err := s.repo.GetUndeliveredMessages(ctx, userID, 100)
	if err != nil {
		return err
	}

	for _, msg := range messages {
		pushMsg := ports.PushMessage{
			Type:      "chat",
			From:      msg.SenderID,
			To:        msg.RecipientID,
			MessageID: msg.ID,
			Content:   msg.Content,
			Timestamp: msg.CreatedAt.UnixMilli(),
			Data:      map[string]interface{}{"is_offline": true},
		}
		if s.pushProvider.SendToUserWithContext(ctx, userID, pushMsg) {
			s.repo.MarkAsDelivered(ctx, msg.ID)
		}
	}
	return nil
}

// SendReadReceipt 发送已读回执
func (s *service) SendReadReceipt(ctx context.Context, messageID, senderID, readerID uint) error {
	pushMsg := ports.PushMessage{
		Type:      "read",
		From:      readerID,
		To:        senderID,
		MessageID: messageID,
		Timestamp: time.Now().UnixMilli(),
	}
	s.pushProvider.SendToUserWithContext(ctx, senderID, pushMsg)
	return nil
}

// NotifyTypingStatus 通知对方正在输入状态
func (s *service) NotifyTypingStatus(ctx context.Context, fromUserID, toUserID uint, isTyping bool) error {
	pushMsg := ports.PushMessage{
		Type:      "typing",
		From:      fromUserID,
		To:        toUserID,
		Timestamp: time.Now().UnixMilli(),
		Data:      map[string]interface{}{"is_typing": isTyping},
	}
	s.pushProvider.SendToUserWithContext(ctx, toUserID, pushMsg)
	return nil
}

// NotifyOnlineStatus 通知用户在线状态变更（预留接口）
func (s *service) NotifyOnlineStatus(ctx context.Context, userID uint, isOnline bool) error {
	// 简单的广播实现逻辑可以在此
	return nil // 暂不实现复杂的广播逻辑，仅作为接口
}

// CreateMessage 创建消息，校验输入后委派仓储层持久化
func (s *service) CreateMessage(ctx context.Context, message *domainmessage.Message) (*domainmessage.Message, error) {
	if err := validateMessage(message); err != nil {
		return nil, err
	}
	return s.repo.CreateMessage(ctx, message)
}

// GetMessageByID 根据消息 ID 获取消息详情
func (s *service) GetMessageByID(ctx context.Context, id uint, userID uint) (*domainmessage.Message, error) {
	return s.repo.GetMessageByID(ctx, id, userID)
}

// UpdateMessage 更新消息
func (s *service) UpdateMessage(ctx context.Context, message *domainmessage.Message) error {
	return s.repo.UpdateMessage(ctx, message)
}

// DeleteMessage 删除消息
func (s *service) DeleteMessage(ctx context.Context, messageID uint, userID uint) error {
	return s.repo.DeleteMessage(ctx, messageID, userID)
}

// GetConversation 获取两个用户之间的对话消息列表
func (s *service) GetConversation(ctx context.Context, userID, otherUserID uint, page, limit int) ([]domainmessage.MessageWithMinimalUser, int64, error) {
	return s.repo.GetConversation(ctx, userID, otherUserID, page, limit)
}

// MarkConversationAsRead 将对话中的所有消息标记为已读
func (s *service) MarkConversationAsRead(ctx context.Context, userID, otherUserID uint) error {
	return s.repo.MarkConversationAsRead(ctx, userID, otherUserID)
}

// MarkAsRead 将单条消息标记为已读
func (s *service) MarkAsRead(ctx context.Context, messageID, userID uint) error {
	return s.repo.MarkAsRead(ctx, messageID, userID)
}

// MarkAsDelivered 将消息标记为已送达
func (s *service) MarkAsDelivered(ctx context.Context, messageID uint) error {
	return s.repo.MarkAsDelivered(ctx, messageID)
}

// GetUnreadCount 获取用户未读消息数量
func (s *service) GetUnreadCount(ctx context.Context, userID uint) (int64, error) {
	return s.repo.GetUnreadCount(ctx, userID)
}

// GetUnreadMessages 获取用户未读消息列表
func (s *service) GetUnreadMessages(ctx context.Context, userID uint, limit int) ([]domainmessage.Message, error) {
	return s.repo.GetUnreadMessages(ctx, userID, limit)
}

// BulkMarkAsRead 批量标记消息为已读
func (s *service) BulkMarkAsRead(ctx context.Context, messageIDs []uint, userID uint) error {
	return s.repo.BulkMarkAsRead(ctx, messageIDs, userID)
}

// BulkDelete 批量删除消息
func (s *service) BulkDelete(ctx context.Context, messageIDs []uint, userID uint) error {
	return s.repo.BulkDelete(ctx, messageIDs, userID)
}

// SearchMessages 按关键词搜索消息
func (s *service) SearchMessages(ctx context.Context, userID uint, keyword string, page, limit int) ([]domainmessage.Message, int64, error) {
	return s.repo.SearchMessages(ctx, userID, keyword, page, limit)
}

// GetMessagesByDateRange 按日期范围获取消息
func (s *service) GetMessagesByDateRange(ctx context.Context, userID uint, startDate, endDate string, page, limit int) ([]domainmessage.Message, int64, error) {
	return s.repo.GetMessagesByDateRange(ctx, userID, startDate, endDate, page, limit)
}

// GetConversations 获取用户的对话列表
func (s *service) GetConversations(ctx context.Context, userID uint, page, limit int) ([]domainmessage.ConversationWithMinimalUser, int64, error) {
	return s.repo.GetConversations(ctx, userID, page, limit)
}

// GetOrCreateConversation 获取或创建两个用户之间的对话
func (s *service) GetOrCreateConversation(ctx context.Context, user1ID, user2ID uint) (*domainmessage.Conversation, error) {
	return s.repo.GetOrCreateConversation(ctx, user1ID, user2ID)
}

// DeleteConversation 删除对话
func (s *service) DeleteConversation(ctx context.Context, conversationID, userID uint) error {
	return s.repo.DeleteConversation(ctx, conversationID, userID)
}

// ConversationExists 检查两个用户之间是否已存在对话
func (s *service) ConversationExists(ctx context.Context, user1ID, user2ID uint) (bool, error) {
	return s.repo.ConversationExists(ctx, user1ID, user2ID)
}

// RevokeMessage 撤回消息
func (s *service) RevokeMessage(ctx context.Context, messageID, userID uint, reason string) error {
	return s.repo.RevokeMessage(ctx, messageID, userID, reason)
}

// BatchRevokeMessages 批量撤回消息
func (s *service) BatchRevokeMessages(ctx context.Context, messageIDs []uint, userID uint, reason string) error {
	return s.repo.BatchRevokeMessages(ctx, messageIDs, userID, reason)
}

// GetRevokedMessages 获取用户已撤回的消息列表
func (s *service) GetRevokedMessages(ctx context.Context, userID uint, page, limit int) ([]domainmessage.Message, int64, error) {
	return s.repo.GetRevokedMessages(ctx, userID, page, limit)
}
