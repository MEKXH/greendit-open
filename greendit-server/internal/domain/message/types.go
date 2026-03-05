// Package message 定义消息相关的领域类型
package message

import "time"

// Message 私信领域模型
type Message struct {
	ID           uint       // 消息ID
	Subject      string     // 消息主题
	Content      string     // 消息内容
	SenderID     uint       // 发送者ID
	RecipientID  uint       // 接收者ID
	IsRead       bool       // 是否已读
	ReadAt       *time.Time // 阅读时间
	IsDelivered  bool       // 是否已送达
	DeliveredAt  *time.Time // 送达时间
	IsRevoked    bool       // 是否已撤回
	RevokedAt    *time.Time // 撤回时间
	RevokedBy    uint       // 撤回操作者ID
	RevokeReason string     // 撤回原因
	CreatedAt    time.Time  // 创建时间
	UpdatedAt    time.Time  // 更新时间
}

// Conversation 会话领域模型
type Conversation struct {
	ID                 uint      // 会话ID
	User1ID            uint      // 用户1ID
	User2ID            uint      // 用户2ID
	LastMessageContent string    // 最后一条消息内容
	LastMessageTime    time.Time // 最后消息时间
	User1UnreadCount   int       // 用户1未读数量
	User2UnreadCount   int       // 用户2未读数量
	IsActive           bool      // 是否活跃
	CreatedAt          time.Time // 创建时间
	UpdatedAt          time.Time // 更新时间
}

// MinimalUser 消息列表中的用户最小信息
type MinimalUser struct {
	ID       uint   // 用户ID
	Username string // 用户名
	Avatar   string // 头像URL
}

// MessageWithMinimalUser 带最小用户信息的消息视图
type MessageWithMinimalUser struct {
	ID          uint         // 消息ID
	Subject     string       // 消息主题
	Content     string       // 消息内容
	SenderID    uint         // 发送者ID
	RecipientID uint         // 接收者ID
	IsRead      bool         // 是否已读
	IsDelivered bool         // 是否已送达
	IsRevoked   bool         // 是否已撤回
	CreatedAt   time.Time    // 创建时间
	UpdatedAt   time.Time    // 更新时间
	Sender      *MinimalUser // 发送者信息
	Recipient   *MinimalUser // 接收者信息
}

// ConversationWithMinimalUser 带最小用户信息的会话视图
type ConversationWithMinimalUser struct {
	ID                 uint         // 会话ID
	User1ID            uint         // 用户1ID
	User2ID            uint         // 用户2ID
	LastMessageContent string       // 最后消息内容
	LastMessageTime    time.Time    // 最后消息时间
	User1UnreadCount   int          // 用户1未读数
	User2UnreadCount   int          // 用户2未读数
	IsActive           bool         // 是否活跃
	CreatedAt          time.Time    // 创建时间
	UpdatedAt          time.Time    // 更新时间
	User1              *MinimalUser // 用户1信息
	User2              *MinimalUser // 用户2信息
}

// ContentCheckResult 敏感内容检测结果
type ContentCheckResult struct {
	IsSensitive     bool     // 是否敏感
	SensitiveWords  []string // 敏感词列表
	Score           float64  // 敏感度评分
	Category        string   // 分类
	FilteredContent string   // 过滤后的内容
	ShouldBlock     bool     // 是否应拦截
	Reason          string   // 原因
}
