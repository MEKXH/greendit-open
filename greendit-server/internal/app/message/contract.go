// Package message 提供消息相关的应用层服务与用例实现
package message

import (
	"context"
	"time"

	domainmessage "greendit-server/internal/domain/message"
)

// BotReplyTrigger 描述触发 bot 自动回复所需的上下文信息
type BotReplyTrigger struct {
	SenderID           uint
	RecipientID        uint
	UserContent        string
	TriggerMessageID   uint
	TriggerMessageTime time.Time
	ConversationID     uint
}

// Service 定义消息模块的应用层接口
type Service interface {
	// SendRealtimeMessage 发送实时消息（持久化 + 异步推送）
	SendRealtimeMessage(ctx context.Context, senderID, recipientID uint, content, subject string) (*domainmessage.Message, error)
	// MaybeReplyAsBot 判断是否需要触发 bot 自动回复，若需要则生成并发送回复
	MaybeReplyAsBot(ctx context.Context, trigger BotReplyTrigger) error
	// HandleUserOnline 处理用户上线事件
	HandleUserOnline(ctx context.Context, userID uint) error
	// HandleUserOffline 处理用户下线事件
	HandleUserOffline(ctx context.Context, userID uint) error
	// GetOnlineUsers 获取当前在线用户列表
	GetOnlineUsers(ctx context.Context) []uint
	// IsUserOnline 检查用户是否在线
	IsUserOnline(ctx context.Context, userID uint) bool
	// PushOfflineMessages 推送用户离线期间的未送达消息
	PushOfflineMessages(ctx context.Context, userID uint) error
	// SendReadReceipt 发送已读回执
	SendReadReceipt(ctx context.Context, messageID, senderID, readerID uint) error
	// NotifyTypingStatus 通知对方正在输入状态
	NotifyTypingStatus(ctx context.Context, fromUserID, toUserID uint, isTyping bool) error
	// NotifyOnlineStatus 通知用户在线状态变更
	NotifyOnlineStatus(ctx context.Context, userID uint, isOnline bool) error
	// CreateMessage 创建消息
	CreateMessage(ctx context.Context, message *domainmessage.Message) (*domainmessage.Message, error)
	// GetMessageByID 根据消息 ID 获取消息详情
	GetMessageByID(ctx context.Context, id uint, userID uint) (*domainmessage.Message, error)
	// UpdateMessage 更新消息
	UpdateMessage(ctx context.Context, message *domainmessage.Message) error
	// DeleteMessage 删除消息
	DeleteMessage(ctx context.Context, messageID uint, userID uint) error
	// GetConversation 获取两个用户之间的对话消息列表（分页）
	GetConversation(ctx context.Context, userID, otherUserID uint, page, limit int) ([]domainmessage.MessageWithMinimalUser, int64, error)
	// MarkConversationAsRead 将对话中的所有消息标记为已读
	MarkConversationAsRead(ctx context.Context, userID, otherUserID uint) error
	// MarkAsRead 将单条消息标记为已读
	MarkAsRead(ctx context.Context, messageID, userID uint) error
	// MarkAsDelivered 将消息标记为已送达
	MarkAsDelivered(ctx context.Context, messageID uint) error
	// GetUnreadCount 获取用户未读消息数量
	GetUnreadCount(ctx context.Context, userID uint) (int64, error)
	// GetUnreadMessages 获取用户未读消息列表
	GetUnreadMessages(ctx context.Context, userID uint, limit int) ([]domainmessage.Message, error)
	// BulkMarkAsRead 批量标记消息为已读
	BulkMarkAsRead(ctx context.Context, messageIDs []uint, userID uint) error
	// BulkDelete 批量删除消息
	BulkDelete(ctx context.Context, messageIDs []uint, userID uint) error
	// SearchMessages 按关键词搜索消息（分页）
	SearchMessages(ctx context.Context, userID uint, keyword string, page, limit int) ([]domainmessage.Message, int64, error)
	// GetMessagesByDateRange 按日期范围获取消息（分页）
	GetMessagesByDateRange(ctx context.Context, userID uint, startDate, endDate string, page, limit int) ([]domainmessage.Message, int64, error)
	// GetConversations 获取用户的对话列表（分页）
	GetConversations(ctx context.Context, userID uint, page, limit int) ([]domainmessage.ConversationWithMinimalUser, int64, error)
	// GetOrCreateConversation 获取或创建两个用户之间的对话
	GetOrCreateConversation(ctx context.Context, user1ID, user2ID uint) (*domainmessage.Conversation, error)
	// DeleteConversation 删除对话
	DeleteConversation(ctx context.Context, conversationID, userID uint) error
	// ConversationExists 检查两个用户之间是否已存在对话
	ConversationExists(ctx context.Context, user1ID, user2ID uint) (bool, error)
	// RevokeMessage 撤回消息
	RevokeMessage(ctx context.Context, messageID, userID uint, reason string) error
	// BatchRevokeMessages 批量撤回消息
	BatchRevokeMessages(ctx context.Context, messageIDs []uint, userID uint, reason string) error
	// GetRevokedMessages 获取用户已撤回的消息列表（分页）
	GetRevokedMessages(ctx context.Context, userID uint, page, limit int) ([]domainmessage.Message, int64, error)
}
