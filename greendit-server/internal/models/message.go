// Package models 包含私信相关的数据模型定义
package models

import (
	"time"

	"gorm.io/gorm"
)

// Message 私信数据模型结构体
// 该结构体专门用于User间的Message通信
type Message struct {
	// 基础字段
	ID      uint   `json:"id" gorm:"primaryKey"`              // 私信唯一标识符
	Subject string `json:"subject" gorm:"type:varchar(200)"`  // 私信主题
	Content string `json:"content" gorm:"not null;type:text"` // 私信内容

	// 关联外键
	SenderID    uint `json:"sender_id" gorm:"not null;index:idx_sender"`       // 发送者ID
	RecipientID uint `json:"recipient_id" gorm:"not null;index:idx_recipient"` // 接收者ID

	// 状态字段
	IsRead      bool       `json:"is_read" gorm:"default:false;index"` // 是否已读
	ReadAt      *time.Time `json:"read_at,omitempty"`                  // 阅读时间
	IsDelivered bool       `json:"is_delivered" gorm:"default:false"`  // 是否已送达（实时通讯）
	DeliveredAt *time.Time `json:"delivered_at,omitempty"`             // 送达时间

	// 撤回字段
	IsRevoked    bool       `json:"is_revoked" gorm:"default:false"`                  // 是否已撤回
	RevokedAt    *time.Time `json:"revoked_at,omitempty"`                             // 撤回时间
	RevokedBy    uint       `json:"revoked_by,omitempty"`                             // 撤回者ID
	RevokeReason string     `json:"revoke_reason,omitempty" gorm:"type:varchar(100)"` // 撤回原因

	// 时间戳字段
	CreatedAt time.Time      `json:"created_at" gorm:"index"` // 创建时间
	UpdatedAt time.Time      `json:"updated_at"`              // 更新时间
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`          // 软删除时间戳

	// 关联关系
	Sender      *User                `json:"sender,omitempty" gorm:"foreignKey:SenderID"`       // 发送者信息
	Recipient   *User                `json:"recipient,omitempty" gorm:"foreignKey:RecipientID"` // 接收者信息
	Attachments []*MessageAttachment `json:"attachments,omitempty" gorm:"foreignKey:MessageID"` // 消息附件列表
}

// TableName 指定表名
func (Message) TableName() string {
	return "messages"
}

// MarkAsRead 标记消息为已读
func (m *Message) MarkAsRead() {
	if !m.IsRead {
		m.IsRead = true
		now := time.Now()
		m.ReadAt = &now
	}
}

// MarkAsDelivered 标记消息为已送达
func (m *Message) MarkAsDelivered() {
	if !m.IsDelivered {
		m.IsDelivered = true
		now := time.Now()
		m.DeliveredAt = &now
	}
}

// IsAllowedToReceiveMessage 检查是否允许接收私信
func (m *Message) IsAllowedToReceiveMessage(recipient *User) bool {
	return m.SenderID != recipient.ID && recipient.PrivacySettings.AllowPrivateMessages
}

// GetConversationPartner 获取对话伙伴ID
func (m *Message) GetConversationPartner(currentUserID uint) uint {
	if m.SenderID == currentUserID {
		return m.RecipientID
	}
	return m.SenderID
}

// Conversation 会话数据模型结构体
// 用于管理User间的对话Conversation（简化设计，无外键依赖）
type Conversation struct {
	ID                 uint      `json:"id" gorm:"primaryKey"`                  // 会话唯一标识符
	User1ID            uint      `json:"user1_id" gorm:"not null;index"`        // 参与者1的用户ID
	User2ID            uint      `json:"user2_id" gorm:"not null;index"`        // 参与者2的用户ID
	LastMessageContent string    `json:"last_message_content" gorm:"type:text"` // 最后一条消息的内容预览
	LastMessageTime    time.Time `json:"last_message_time" gorm:"index"`        // 最后一条消息的时间
	User1UnreadCount   int       `json:"user1_unread_count" gorm:"default:0"`   // 用户1的未读消息数
	User2UnreadCount   int       `json:"user2_unread_count" gorm:"default:0"`   // 用户2的未读消息数
	IsActive           bool      `json:"is_active" gorm:"default:true"`         // 会话是否活跃

	// 时间戳字段
	CreatedAt time.Time      `json:"created_at" gorm:"index"` // 创建时间
	UpdatedAt time.Time      `json:"updated_at"`              // 更新时间
	DeletedAt gorm.DeletedAt `json:"-" gorm:"index"`          // 软删除时间戳

	// 关联关系
	User1 *User `json:"user1,omitempty" gorm:"foreignKey:User1ID"` // 用户1信息
	User2 *User `json:"user2,omitempty" gorm:"foreignKey:User2ID"` // 用户2信息
}

// TableName 指定表名
func (Conversation) TableName() string {
	return "conversations"
}

// GetParticipantID 获取对话中的另一个参与者ID
func (c *Conversation) GetParticipantID(currentUserID uint) uint {
	if c.User1ID == currentUserID {
		return c.User2ID
	}
	return c.User1ID
}

// GetParticipant 获取对话中的另一个参与者用户信息
func (c *Conversation) GetParticipant(currentUserID uint) *User {
	if c.User1ID == currentUserID {
		return c.User2
	}
	return c.User1
}

// GetUnreadCount 获取当前用户的未读消息数
func (c *Conversation) GetUnreadCount(currentUserID uint) int {
	if c.User1ID == currentUserID {
		return c.User1UnreadCount
	}
	return c.User2UnreadCount
}

// IncrementUnreadCount 增加指定用户的未读消息数
func (c *Conversation) IncrementUnreadCount(userID uint) {
	if c.User1ID == userID {
		c.User1UnreadCount++
	} else if c.User2ID == userID {
		c.User2UnreadCount++
	}
}

// ResetUnreadCount 重置指定用户的未读消息数
func (c *Conversation) ResetUnreadCount(userID uint) {
	if c.User1ID == userID {
		c.User1UnreadCount = 0
	} else if c.User2ID == userID {
		c.User2UnreadCount = 0
	}
}

// UpdateLastMessage 更新最后一条消息信息
func (c *Conversation) UpdateLastMessage(message *Message) {
	c.LastMessageContent = message.Content
	c.LastMessageTime = message.CreatedAt
	c.UpdatedAt = time.Now()
}

// IsConversationActive 检查会话是否活跃
func (c *Conversation) IsConversationActive() bool {
	return c.IsActive
}

// GetDeliveryStatus 获取消息送达状态
func (m *Message) GetDeliveryStatus() string {
	if m.IsRead {
		return "read"
	} else if m.IsDelivered {
		return "delivered"
	} else {
		return "pending"
	}
}

// IsUndelivered 检查消息是否未送达
func (m *Message) IsUndelivered() bool {
	return !m.IsDelivered
}

// GetMessageAge 获取消息的年龄（距离创建时间）
func (m *Message) GetMessageAge() time.Duration {
	return time.Since(m.CreatedAt)
}

// CanBeRevoked 检查消息是否可以撤回
func (m *Message) CanBeRevoked() bool {
	// 2分钟内的Message可以撤回
	revokedTimeLimit := 2 * time.Minute
	return !m.IsRevoked && time.Since(m.CreatedAt) <= revokedTimeLimit
}

// RevokeMessage 撤回消息
func (m *Message) RevokeMessage(revokedBy uint, reason string) {
	if m.CanBeRevoked() {
		m.IsRevoked = true
		now := time.Now()
		m.RevokedAt = &now
		m.RevokedBy = revokedBy
		m.RevokeReason = reason
		m.UpdatedAt = now
	}
}

// GetRevokeStatus 获取撤回状态
func (m *Message) GetRevokeStatus() string {
	if !m.IsRevoked {
		return "normal"
	}
	return "revoked"
}

// HasAttachments 检查是否有附件
func (m *Message) HasAttachments() bool {
	return len(m.Attachments) > 0
}

// GetAttachmentCount 获取附件数量
func (m *Message) GetAttachmentCount() int {
	return len(m.Attachments)
}

// GetAttachmentByType 根据类型获取附件
func (m *Message) GetAttachmentByType(category string) []*MessageAttachment {
	var attachments []*MessageAttachment
	for _, attachment := range m.Attachments {
		if attachment.Category == category {
			attachments = append(attachments, attachment)
		}
	}
	return attachments
}

// GetTotalAttachmentSize 获取附件总大小
func (m *Message) GetTotalAttachmentSize() int64 {
	var totalSize int64
	for _, attachment := range m.Attachments {
		totalSize += attachment.FileSize
	}
	return totalSize
}

// HasImages 检查是否有图片附件
func (m *Message) HasImages() bool {
	for _, attachment := range m.Attachments {
		if attachment.IsImage() {
			return true
		}
	}
	return false
}

// HasVideos 检查是否有视频附件
func (m *Message) HasVideos() bool {
	for _, attachment := range m.Attachments {
		if attachment.IsVideo() {
			return true
		}
	}
	return false
}

// HasDocuments 检查是否有文档附件
func (m *Message) HasDocuments() bool {
	for _, attachment := range m.Attachments {
		if attachment.IsDocument() {
			return true
		}
	}
	return false
}

// GetImageAttachments 获取图片附件
func (m *Message) GetImageAttachments() []*MessageAttachment {
	return m.GetAttachmentByType("image")
}

// GetVideoAttachments 获取视频附件
func (m *Message) GetVideoAttachments() []*MessageAttachment {
	return m.GetAttachmentByType("video")
}

// GetDocumentAttachments 获取文档附件
func (m *Message) GetDocumentAttachments() []*MessageAttachment {
	return m.GetAttachmentByType("document")
}

// GetAudioAttachments 获取音频附件
func (m *Message) GetAudioAttachments() []*MessageAttachment {
	return m.GetAttachmentByType("audio")
}

// GetAttachmentSummary 获取附件摘要信息
func (m *Message) GetAttachmentSummary() map[string]interface{} {
	if !m.HasAttachments() {
		return map[string]interface{}{
			"has_attachments": false,
			"count":           0,
			"total_size":      0,
		}
	}

	imageCount := len(m.GetImageAttachments())
	videoCount := len(m.GetVideoAttachments())
	documentCount := len(m.GetDocumentAttachments())
	audioCount := len(m.GetAudioAttachments())

	return map[string]interface{}{
		"has_attachments": true,
		"count":           m.GetAttachmentCount(),
		"total_size":      m.GetTotalAttachmentSize(),
		"image_count":     imageCount,
		"video_count":     videoCount,
		"document_count":  documentCount,
		"audio_count":     audioCount,
		"has_images":      imageCount > 0,
		"has_videos":      videoCount > 0,
		"has_documents":   documentCount > 0,
		"has_audio":       audioCount > 0,
	}
}
