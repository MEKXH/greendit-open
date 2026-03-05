// Package dto 私信相关的数据传输对象
package dto

import (
	"time"

	domainmessage "greendit-server/internal/domain/message"
)

// SendMessageRequest 发送私信请求结构体
// 定义发送Message时需要提供的数据
type SendMessageRequest struct {
	RecipientID uint   `json:"recipient_id" binding:"required" example:"123"`               // 接收者用户ID（必填）
	Subject     string `json:"subject" binding:"required,min=1,max=200" example:"Hello!"`   // 私信主题（必填，1-200字符）
	Content     string `json:"content" binding:"required,min=1" example:"Hi, how are you?"` // 私信内容（必填，至少1字符）
}

// DirectMessageRequest 实时私信请求结构体
// 用于WebSocket实时Message发送
type DirectMessageRequest struct {
	ToUserID    uint   `json:"to_user_id" binding:"required" example:"123"`               // 接收者用户ID（必填）
	Content     string `json:"content" binding:"required,min=1" example:"Quick message!"` // 消息内容（必填）
	Subject     string `json:"subject" example:"Hello"`                                   // 消息主题（可选）
	MessageType string `json:"message_type" binding:"required" example:"text"`            // 消息类型（text, image, file等）
}

// BulkMessageOperationRequest 批量私信操作请求结构体
// 用于批量标记Read或删除Message
type BulkMessageOperationRequest struct {
	MessageIDs []uint `json:"message_ids" binding:"required"` // 私信ID列表（必填）
}

// SearchMessagesRequest 搜索私信请求结构体
// 用于搜索和过滤Message
type SearchMessagesRequest struct {
	Query       string `json:"query" form:"query" example:"meeting"`           // 搜索关键词
	SenderID    *uint  `json:"sender_id" form:"sender_id" example:"123"`       // 发送者ID（可选）
	RecipientID *uint  `json:"recipient_id" form:"recipient_id" example:"456"` // 接收者ID（可选）
	IsRead      *bool  `json:"is_read" form:"is_read" example:"false"`         // 已读状态（可选）
	Page        int    `json:"page" form:"page,default=1"`                     // 页码
	PageSize    int    `json:"page_size" form:"page_size,default=10"`          // 每页数量
}

// MessageResponse 私信响应结构体
// 用于返回Message的详细信息
type MessageResponse struct {
	ID          uint   `json:"id" example:"1"`                            // 私信ID
	SenderID    uint   `json:"sender_id" example:"123"`                   // 发送者ID
	RecipientID uint   `json:"recipient_id" example:"456"`                // 接收者ID
	Subject     string `json:"subject" example:"Hello"`                   // 私信主题
	Content     string `json:"content" example:"Hi, how are you?"`        // 私信内容
	IsRead      bool   `json:"is_read" example:"false"`                   // 是否已读
	CreatedAt   string `json:"created_at" example:"2024-01-15T10:30:00Z"` // 创建时间
}

// ConversationResponse 对话响应结构体
// 用于返回与特定User的对话历史
type ConversationResponse struct {
	UserID   uint              `json:"user_id" example:"123"`       // 对话用户ID
	Username string            `json:"username" example:"john_doe"` // 对话用户名
	Messages []MessageResponse `json:"messages"`                    // 消息列表
	Total    int64             `json:"total" example:"50"`          // 消息总数
}

// OnlineUsersResponse 在线用户响应结构体
// 用于返回当前OnlineUser列表
type OnlineUsersResponse struct {
	OnlineUsers []OnlineUserInfo `json:"online_users"`       // 在线用户列表
	Count       int              `json:"count" example:"15"` // 在线用户数
}

// OnlineUserInfo 在线用户信息
type OnlineUserInfo struct {
	UserID   uint   `json:"user_id" example:"123"`        // 用户ID
	Username string `json:"username" example:"john_doe"`  // 用户名
	Avatar   string `json:"avatar" example:"https://..."` // 头像URL
}

// SendMessageResponse 发送私信响应结构体
// 返回发送成功的Message基本信息(不包含完整的User详情)
type SendMessageResponse struct {
	ID          uint   `json:"id" example:"1"`                            // 私信ID
	Subject     string `json:"subject" example:"Hello"`                   // 私信主题
	Content     string `json:"content" example:"Hi, how are you?"`        // 私信内容
	SenderID    uint   `json:"sender_id" example:"123"`                   // 发送者ID
	RecipientID uint   `json:"recipient_id" example:"456"`                // 接收者ID
	IsRead      bool   `json:"is_read" example:"false"`                   // 是否已读
	IsDelivered bool   `json:"is_delivered" example:"false"`              // 是否已送达
	CreatedAt   string `json:"created_at" example:"2024-01-15T10:30:00Z"` // 创建时间
	UpdatedAt   string `json:"updated_at" example:"2024-01-15T10:30:00Z"` // 更新时间
}

// RevokeMessageRequest 撤回消息请求结构体
type RevokeMessageRequest struct {
	Reason string `json:"reason" binding:"max=100" example:"发错人了"` // 撤回原因（可选，最大100字符）
}

// BatchRevokeMessageRequest 批量撤回消息请求结构体
type BatchRevokeMessageRequest struct {
	MessageIDs []uint `json:"message_ids" binding:"required"`          // 消息ID列表（必填）
	Reason     string `json:"reason" binding:"max=100" example:"清理消息"` // 撤回原因（可选，最大100字符）
}

// RevokeMessageResponse 撤回消息响应结构体
type RevokeMessageResponse struct {
	MessageID    uint   `json:"message_id" example:"1"`                    // 消息ID
	IsRevoked    bool   `json:"is_revoked" example:"true"`                 // 是否已撤回
	RevokedAt    string `json:"revoked_at" example:"2024-01-15T10:35:00Z"` // 撤回时间
	RevokedBy    uint   `json:"revoked_by" example:"123"`                  // 撤回者ID
	RevokeReason string `json:"revoke_reason" example:"发错人了"`              // 撤回原因
}

// MessageStatusResponse 消息状态响应结构体
type MessageStatusResponse struct {
	ID          uint   `json:"id" example:"1"`                                        // 消息ID
	IsRead      bool   `json:"is_read" example:"false"`                               // 是否已读
	IsDelivered bool   `json:"is_delivered" example:"true"`                           // 是否已送达
	IsRevoked   bool   `json:"is_revoked" example:"false"`                            // 是否已撤回
	CanRevoke   bool   `json:"can_revoke" example:"true"`                             // 是否可以撤回
	Status      string `json:"status" example:"delivered"`                            // 消息状态
	ReadAt      string `json:"read_at,omitempty" example:"2024-01-15T10:32:00Z"`      // 阅读时间
	DeliveredAt string `json:"delivered_at,omitempty" example:"2024-01-15T10:31:00Z"` // 送达时间
	RevokedAt   string `json:"revoked_at,omitempty" example:"2024-01-15T10:35:00Z"`   // 撤回时间
}

// ContentCheckResult 内容检测结果
type ContentCheckResult struct {
	IsSensitive     bool     `json:"is_sensitive"`     // 是否包含敏感内容
	SensitiveWords  []string `json:"sensitive_words"`  // 敏感词列表
	Score           float64  `json:"score"`            // 敏感度评分 (0-1)
	Category        string   `json:"category"`         // 敏感内容类别
	FilteredContent string   `json:"filtered_content"` // 过滤后的内容
	ShouldBlock     bool     `json:"should_block"`     // 是否应该阻止发送
	Reason          string   `json:"reason"`           // 阻止原因
}

// MinimalUserInfo 简化的用户信息结构体
// 只包含必要的User信息，避免暴露过多User数据
type MinimalUserInfo struct {
	ID       uint   `json:"id" example:"123"`             // 用户ID
	Username string `json:"username" example:"john_doe"`  // 用户名
	Avatar   string `json:"avatar" example:"https://..."` // 头像URL（可选）
}

// MessageWithMinimalUser 带简化用户信息的消息响应结构体
// 用于Message列表API，减少返回的User数据量
type MessageWithMinimalUser struct {
	ID          uint            `json:"id" example:"1"`                            // 消息ID
	Subject     string          `json:"subject" example:"Hello"`                   // 消息主题
	Content     string          `json:"content" example:"Hi, how are you?"`        // 消息内容
	IsRead      bool            `json:"is_read" example:"false"`                   // 是否已读
	IsDelivered bool            `json:"is_delivered" example:"false"`              // 是否已送达
	IsRevoked   bool            `json:"is_revoked" example:"false"`                // 是否已撤回
	CreatedAt   string          `json:"created_at" example:"2024-01-15T10:30:00Z"` // 创建时间
	UpdatedAt   string          `json:"updated_at" example:"2024-01-15T10:30:00Z"` // 更新时间
	Sender      MinimalUserInfo `json:"sender"`                                    // 发送者简化信息
	Recipient   MinimalUserInfo `json:"recipient"`                                 // 接收者简化信息
}

// ConversationWithMinimalUser 带简化用户信息的会话响应结构体
// 用于Conversation列表API，减少返回的User数据量
type ConversationWithMinimalUser struct {
	ID                 uint            `json:"id" example:"1"`                                   // 会话ID
	User1ID            uint            `json:"user1_id" example:"123"`                           // 用户1的ID
	User2ID            uint            `json:"user2_id" example:"456"`                           // 用户2的ID
	LastMessageContent string          `json:"last_message_content" example:"Hey!"`              // 最后一条消息内容
	LastMessageTime    string          `json:"last_message_time" example:"2024-01-15T10:30:00Z"` // 最后消息时间
	User1UnreadCount   int             `json:"user1_unread_count" example:"2"`                   // 用户1未读数
	User2UnreadCount   int             `json:"user2_unread_count" example:"0"`                   // 用户2未读数
	IsActive           bool            `json:"is_active" example:"true"`                         // 会话是否活跃
	CreatedAt          string          `json:"created_at" example:"2024-01-15T10:30:00Z"`        // 创建时间
	UpdatedAt          string          `json:"updated_at" example:"2024-01-15T10:30:00Z"`        // 更新时间
	User1              MinimalUserInfo `json:"user1"`                                            // 用户1简化信息
	User2              MinimalUserInfo `json:"user2"`                                            // 用户2简化信息
}

// ToMessageResponseFromDomain 将领域消息转换为私信响应结构体
func ToMessageResponseFromDomain(message *domainmessage.Message) MessageResponse {
	if message == nil {
		return MessageResponse{}
	}

	return MessageResponse{
		ID:          message.ID,
		SenderID:    message.SenderID,
		RecipientID: message.RecipientID,
		Subject:     message.Subject,
		Content:     message.Content,
		IsRead:      message.IsRead,
		CreatedAt:   message.CreatedAt.Format(time.RFC3339),
	}
}

// ToMessageResponsesFromDomain 批量转换领域消息列表为响应结构体
func ToMessageResponsesFromDomain(messages []domainmessage.Message) []MessageResponse {
	if len(messages) == 0 {
		return []MessageResponse{}
	}
	result := make([]MessageResponse, len(messages))
	for i, message := range messages {
		result[i] = ToMessageResponseFromDomain(&message)
	}
	return result
}

// ToSendMessageResponseFromDomain 将领域消息转换为发送私信响应
func ToSendMessageResponseFromDomain(message *domainmessage.Message) SendMessageResponse {
	if message == nil {
		return SendMessageResponse{}
	}

	return SendMessageResponse{
		ID:          message.ID,
		Subject:     message.Subject,
		Content:     message.Content,
		SenderID:    message.SenderID,
		RecipientID: message.RecipientID,
		IsRead:      message.IsRead,
		IsDelivered: message.IsDelivered,
		CreatedAt:   message.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   message.UpdatedAt.Format(time.RFC3339),
	}
}

// ToMinimalUser 将简化用户模型转换为简化用户信息
func ToMinimalUser(user *domainmessage.MinimalUser) MinimalUserInfo {
	if user == nil {
		return MinimalUserInfo{}
	}

	return MinimalUserInfo{
		ID:       user.ID,
		Username: user.Username,
		Avatar:   user.Avatar,
	}
}

// ToMessageWithMinimalUser 将领域消息视图转换为带简化用户信息的消息
func ToMessageWithMinimalUser(message *domainmessage.MessageWithMinimalUser) MessageWithMinimalUser {
	if message == nil {
		return MessageWithMinimalUser{}
	}

	return MessageWithMinimalUser{
		ID:          message.ID,
		Subject:     message.Subject,
		Content:     message.Content,
		IsRead:      message.IsRead,
		IsDelivered: message.IsDelivered,
		IsRevoked:   message.IsRevoked,
		CreatedAt:   message.CreatedAt.Format(time.RFC3339),
		UpdatedAt:   message.UpdatedAt.Format(time.RFC3339),
		Sender:      ToMinimalUser(message.Sender),
		Recipient:   ToMinimalUser(message.Recipient),
	}
}

// ToConversationWithMinimalUser 将领域会话视图转换为带简化用户信息的会话
func ToConversationWithMinimalUser(conversation *domainmessage.ConversationWithMinimalUser) ConversationWithMinimalUser {
	if conversation == nil {
		return ConversationWithMinimalUser{}
	}

	return ConversationWithMinimalUser{
		ID:                 conversation.ID,
		User1ID:            conversation.User1ID,
		User2ID:            conversation.User2ID,
		LastMessageContent: conversation.LastMessageContent,
		LastMessageTime:    conversation.LastMessageTime.Format(time.RFC3339),
		User1UnreadCount:   conversation.User1UnreadCount,
		User2UnreadCount:   conversation.User2UnreadCount,
		IsActive:           conversation.IsActive,
		CreatedAt:          conversation.CreatedAt.Format(time.RFC3339),
		UpdatedAt:          conversation.UpdatedAt.Format(time.RFC3339),
		User1:              ToMinimalUser(conversation.User1),
		User2:              ToMinimalUser(conversation.User2),
	}
}

// ConvertMessagesToMinimalUser 批量转换消息列表为简化用户信息格式
func ConvertMessagesToMinimalUser(messages []domainmessage.MessageWithMinimalUser) []MessageWithMinimalUser {
	if len(messages) == 0 {
		return []MessageWithMinimalUser{}
	}
	result := make([]MessageWithMinimalUser, len(messages))
	for i, message := range messages {
		result[i] = ToMessageWithMinimalUser(&message)
	}
	return result
}

// ConvertConversationsToMinimalUser 批量转换会话列表为简化用户信息格式
func ConvertConversationsToMinimalUser(conversations []domainmessage.ConversationWithMinimalUser) []ConversationWithMinimalUser {
	if len(conversations) == 0 {
		return []ConversationWithMinimalUser{}
	}
	result := make([]ConversationWithMinimalUser, len(conversations))
	for i, conversation := range conversations {
		result[i] = ToConversationWithMinimalUser(&conversation)
	}
	return result
}
