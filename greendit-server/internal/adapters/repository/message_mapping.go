// Package repository 消息数据模型映射
// 提供数据库Message模型与领域层Message对象之间的双向转换函数
package repository

import (
	domainmessage "greendit-server/internal/domain/message"
	"greendit-server/internal/models"
)

// cachedMessageList 缓存的消息ID列表结构，用于会话消息的缓存策略
type cachedMessageList struct {
	IDs   []string `json:"ids"`
	Total int64    `json:"total"`
}

// toMessageMinimalUser 将数据库用户模型转换为消息关联的最小用户信息
func toMessageMinimalUser(user *models.User) *domainmessage.MinimalUser {
	if user == nil {
		return nil
	}
	return &domainmessage.MinimalUser{
		ID:       user.ID,
		Username: user.Username,
		Avatar:   user.Avatar,
	}
}

// toMessageWithMinimalUser 将数据库消息模型转换为带最小用户信息的领域层消息
func toMessageWithMinimalUser(message *models.Message) domainmessage.MessageWithMinimalUser {
	if message == nil {
		return domainmessage.MessageWithMinimalUser{}
	}
	return domainmessage.MessageWithMinimalUser{
		ID:          message.ID,
		Subject:     message.Subject,
		Content:     message.Content,
		SenderID:    message.SenderID,
		RecipientID: message.RecipientID,
		IsRead:      message.IsRead,
		IsDelivered: message.IsDelivered,
		IsRevoked:   message.IsRevoked,
		CreatedAt:   message.CreatedAt,
		UpdatedAt:   message.UpdatedAt,
		Sender:      toMessageMinimalUser(message.Sender),
		Recipient:   toMessageMinimalUser(message.Recipient),
	}
}

// toDomainMessage 将数据库消息模型转换为领域层消息对象
func toDomainMessage(message *models.Message) *domainmessage.Message {
	if message == nil {
		return nil
	}
	return &domainmessage.Message{
		ID:           message.ID,
		Subject:      message.Subject,
		Content:      message.Content,
		SenderID:     message.SenderID,
		RecipientID:  message.RecipientID,
		IsRead:       message.IsRead,
		ReadAt:       message.ReadAt,
		IsDelivered:  message.IsDelivered,
		DeliveredAt:  message.DeliveredAt,
		IsRevoked:    message.IsRevoked,
		RevokedAt:    message.RevokedAt,
		RevokedBy:    message.RevokedBy,
		RevokeReason: message.RevokeReason,
		CreatedAt:    message.CreatedAt,
		UpdatedAt:    message.UpdatedAt,
	}
}

// toDomainMessages 批量将数据库消息模型转换为领域层消息对象列表
func toDomainMessages(messages []models.Message) []domainmessage.Message {
	if len(messages) == 0 {
		return []domainmessage.Message{}
	}
	result := make([]domainmessage.Message, len(messages))
	for i, message := range messages {
		domainMessage := toDomainMessage(&message)
		if domainMessage != nil {
			result[i] = *domainMessage
		}
	}
	return result
}

// toDomainConversation 将数据库会话模型转换为领域层会话对象
func toDomainConversation(conversation *models.Conversation) *domainmessage.Conversation {
	if conversation == nil {
		return nil
	}
	return &domainmessage.Conversation{
		ID:                 conversation.ID,
		User1ID:            conversation.User1ID,
		User2ID:            conversation.User2ID,
		LastMessageContent: conversation.LastMessageContent,
		LastMessageTime:    conversation.LastMessageTime,
		User1UnreadCount:   conversation.User1UnreadCount,
		User2UnreadCount:   conversation.User2UnreadCount,
		IsActive:           conversation.IsActive,
		CreatedAt:          conversation.CreatedAt,
		UpdatedAt:          conversation.UpdatedAt,
	}
}

// toModelMessage 将领域层消息对象转换为数据库消息模型
func toModelMessage(message *domainmessage.Message) *models.Message {
	if message == nil {
		return nil
	}
	return &models.Message{
		ID:           message.ID,
		Subject:      message.Subject,
		Content:      message.Content,
		SenderID:     message.SenderID,
		RecipientID:  message.RecipientID,
		IsRead:       message.IsRead,
		ReadAt:       message.ReadAt,
		IsDelivered:  message.IsDelivered,
		DeliveredAt:  message.DeliveredAt,
		IsRevoked:    message.IsRevoked,
		RevokedAt:    message.RevokedAt,
		RevokedBy:    message.RevokedBy,
		RevokeReason: message.RevokeReason,
		CreatedAt:    message.CreatedAt,
		UpdatedAt:    message.UpdatedAt,
	}
}

// toMessagesWithMinimalUser 批量将数据库消息模型转换为带最小用户信息的领域层消息列表
func toMessagesWithMinimalUser(messages []models.Message) []domainmessage.MessageWithMinimalUser {
	if len(messages) == 0 {
		return []domainmessage.MessageWithMinimalUser{}
	}
	result := make([]domainmessage.MessageWithMinimalUser, len(messages))
	for i, message := range messages {
		result[i] = toMessageWithMinimalUser(&message)
	}
	return result
}

// toConversationWithMinimalUser 将数据库会话模型转换为带最小用户信息的领域层会话
func toConversationWithMinimalUser(conversation *models.Conversation) domainmessage.ConversationWithMinimalUser {
	if conversation == nil {
		return domainmessage.ConversationWithMinimalUser{}
	}
	return domainmessage.ConversationWithMinimalUser{
		ID:                 conversation.ID,
		User1ID:            conversation.User1ID,
		User2ID:            conversation.User2ID,
		LastMessageContent: conversation.LastMessageContent,
		LastMessageTime:    conversation.LastMessageTime,
		User1UnreadCount:   conversation.User1UnreadCount,
		User2UnreadCount:   conversation.User2UnreadCount,
		IsActive:           conversation.IsActive,
		CreatedAt:          conversation.CreatedAt,
		UpdatedAt:          conversation.UpdatedAt,
		User1:              toMessageMinimalUser(conversation.User1),
		User2:              toMessageMinimalUser(conversation.User2),
	}
}

// toConversationsWithMinimalUser 批量将数据库会话模型转换为带最小用户信息的领域层会话列表
func toConversationsWithMinimalUser(conversations []models.Conversation) []domainmessage.ConversationWithMinimalUser {
	if len(conversations) == 0 {
		return []domainmessage.ConversationWithMinimalUser{}
	}
	result := make([]domainmessage.ConversationWithMinimalUser, len(conversations))
	for i, conversation := range conversations {
		result[i] = toConversationWithMinimalUser(&conversation)
	}
	return result
}
