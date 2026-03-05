package ports

import (
	"context"
)

// PushMessage 实时推送的消息载体
type PushMessage struct {
	Type      string      `json:"type"`                 // 消息类型（如 notification、chat）
	From      uint        `json:"from,omitempty"`       // 发送者用户ID
	To        uint        `json:"to,omitempty"`         // 接收者用户ID
	MessageID uint        `json:"message_id,omitempty"` // 关联的消息ID
	Content   string      `json:"content,omitempty"`    // 消息文本内容
	Timestamp int64       `json:"timestamp"`            // 消息时间戳（Unix 秒）
	Data      interface{} `json:"data,omitempty"`       // 扩展数据
}

// RealtimePushProvider 定义实时消息推送的能力
type RealtimePushProvider interface {
	// SendToUserWithContext 向指定用户推送消息，返回是否发送成功
	SendToUserWithContext(ctx context.Context, userID uint, msg PushMessage) bool
	// IsUserOnlineWithContext 判断指定用户是否在线
	IsUserOnlineWithContext(ctx context.Context, userID uint) bool
	// GetOnlineUsersWithContext 获取当前所有在线用户ID列表
	GetOnlineUsersWithContext(ctx context.Context) []uint
}
