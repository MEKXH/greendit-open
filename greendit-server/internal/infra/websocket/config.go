// Package websocket 提供WebSocket消息中心功能
package websocket

import "time"

// Config WebSocket配置
type Config struct {
	// 心跳相关
	HeartbeatTimeout time.Duration // 心跳超时时间
	PingInterval     time.Duration // Ping发送间隔
	WriteTimeout     time.Duration // 写入超时时间

	// 缓冲区大小
	ReadLimit       int64 // 读取限制（字节）
	SendBufferSize  int   // 发送通道缓冲区大小
	ReadBufferSize  int   // WebSocket读缓冲区
	WriteBufferSize int   // WebSocket写缓冲区

	// Message处理
	MessageQueueSize int           // 消息队列大小
	BatchSize        int           // 批处理大小
	BatchTimeout     time.Duration // 批处理超时

	// 通道配置
	BroadcastChannelSize  int // 广播通道大小
	RegisterChannelSize   int // 注册通道大小
	UnregisterChannelSize int // 注销通道大小
}

// DefaultConfig 默认WebSocket配置
var DefaultConfig = Config{
	// 心跳相关（保持一致性：PingInterval < HeartbeatTimeout）
	HeartbeatTimeout: 90 * time.Second,
	PingInterval:     54 * time.Second, // 约为 HeartbeatTimeout 的 60%
	WriteTimeout:     10 * time.Second,

	// 缓冲区大小
	ReadLimit:       4096,
	SendBufferSize:  1024,
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,

	// Message处理
	MessageQueueSize: 50000,
	BatchSize:        50,
	BatchTimeout:     30 * time.Millisecond,

	// 通道配置
	BroadcastChannelSize:  10000,
	RegisterChannelSize:   500,
	UnregisterChannelSize: 500,
}

// MergeableMessageTypes 可以合并的消息类型（只保留最新）
// Chat 等消息类型不应被合并，每条都需要发送
var MergeableMessageTypes = map[MessageType]bool{
	MessageTypeOnlineStatus: true, // 在线状态可以合并
	MessageTypeTyping:       true, // 输入中状态可以合并
}
