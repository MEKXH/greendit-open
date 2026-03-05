package ports

import (
	"context"

	domainmessage "greendit-server/internal/domain/message"
)

// MessageRepository 定义消息相关的数据访问接口（由适配器实现）
type MessageRepository interface {
	// 基础持久化
	CreateMessage(ctx context.Context, message *domainmessage.Message) (*domainmessage.Message, error)
	GetMessageByID(ctx context.Context, id uint, userID uint) (*domainmessage.Message, error)
	UpdateMessage(ctx context.Context, message *domainmessage.Message) error
	DeleteMessage(ctx context.Context, messageID uint, userID uint) error

	// Conversation与列表查询
	GetConversation(ctx context.Context, userID, otherUserID uint, page, limit int) ([]domainmessage.MessageWithMinimalUser, int64, error)
	GetConversations(ctx context.Context, userID uint, page, limit int) ([]domainmessage.ConversationWithMinimalUser, int64, error)
	GetOrCreateConversation(ctx context.Context, user1ID, user2ID uint) (*domainmessage.Conversation, error)
	DeleteConversation(ctx context.Context, conversationID, userID uint) error
	ConversationExists(ctx context.Context, user1ID, user2ID uint) (bool, error)

	// 状态更新
	MarkAsRead(ctx context.Context, messageID, userID uint) error
	MarkConversationAsRead(ctx context.Context, userID, otherUserID uint) error
	MarkAsDelivered(ctx context.Context, messageID uint) error
	BulkMarkAsRead(ctx context.Context, messageIDs []uint, userID uint) error
	BulkDelete(ctx context.Context, messageIDs []uint, userID uint) error

	// 统计与未读
	GetUnreadCount(ctx context.Context, userID uint) (int64, error)
	GetUnreadMessages(ctx context.Context, userID uint, limit int) ([]domainmessage.Message, error)

	// 搜索与过滤
	SearchMessages(ctx context.Context, userID uint, keyword string, page, limit int) ([]domainmessage.Message, int64, error)
	GetMessagesByDateRange(ctx context.Context, userID uint, startDate, endDate string, page, limit int) ([]domainmessage.Message, int64, error)
	GetRevokedMessages(ctx context.Context, userID uint, page, limit int) ([]domainmessage.Message, int64, error)

	// 撤回相关
	RevokeMessage(ctx context.Context, messageID, userID uint, reason string) error
	BatchRevokeMessages(ctx context.Context, messageIDs []uint, userID uint, reason string) error

	// OfflineMessage处理
	GetUndeliveredMessages(ctx context.Context, userID uint, limit int) ([]*domainmessage.Message, error)
}
