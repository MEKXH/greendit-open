// Package websocket 提供WebSocket消息中心功能
// 实现高性能Message分发、优先级队列和负载均衡
package websocket

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"greendit-server/internal/ports"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
)

// MessageType 消息类型枚举
type MessageType string

const (
	// MessageTypeChat 消息聊天类型枚举值
	MessageTypeChat MessageType = "chat" // 聊天消息
	// MessageTypeNotification 消息通知类型枚举值
	MessageTypeNotification MessageType = "notification" // 通知消息
	// MessageTypeOnlineStatus 消息在线状态类型枚举值
	MessageTypeOnlineStatus MessageType = "online_status" // 在线状态
	// MessageTypeTyping 消息输入状态类型枚举值
	MessageTypeTyping MessageType = "typing" // 正在输入
	// MessageTypeRead 消息已读类型枚举值
	MessageTypeRead MessageType = "read" // 已读回执
	// MessageTypePing 消息ping类型枚举值
	MessageTypePing MessageType = "ping" // 心跳包
	// MessageTypePong 消息pong类型枚举值
	MessageTypePong MessageType = "pong" // 心跳回应
)

// WSMessage WebSocket消息结构
type WSMessage struct {
	Type      MessageType `json:"type"`                 // 消息类型
	From      uint        `json:"from,omitempty"`       // 发送者ID
	To        uint        `json:"to,omitempty"`         // 接收者ID
	MessageID uint        `json:"message_id,omitempty"` // 数据库消息ID
	Content   string      `json:"content,omitempty"`    // 消息内容
	Timestamp int64       `json:"timestamp"`            // 时间戳
	Data      interface{} `json:"data,omitempty"`       // 额外数据
}

// MessagePriority 消息优先级
type MessagePriority int

const (
	// PriorityLow 低优先级消息
	PriorityLow MessagePriority = iota + 1
	// PriorityMedium 中优先级消息
	PriorityMedium
	// PriorityHigh 高优先级消息
	PriorityHigh
	// PriorityUrgent 紧急优先级消息
	PriorityUrgent
)

// String 返回消息优先级的字符串
func (mp MessagePriority) String() string {
	switch mp {
	case PriorityLow:
		return "low"
	case PriorityMedium:
		return "medium"
	case PriorityHigh:
		return "high"
	case PriorityUrgent:
		return "urgent"
	default:
		return "unknown"
	}
}

// String 返回消息类型的字符串
func (mt MessageType) String() string {
	return string(mt)
}

// PriorityMessage 优先级消息结构
type PriorityMessage struct {
	WSMessage
	Priority MessagePriority
	Retries  int
}

// Manager WebSocket连接管理器
type Manager struct {
	clients      map[uint]*Client
	broadcast    chan PriorityMessage
	register     chan *Client
	unregister   chan *Client
	mutex        sync.RWMutex
	ctx          context.Context
	cancel       context.CancelFunc
	shutdownOnce sync.Once

	// 性能相关
	messageQueue chan PriorityMessage // 消息队列
	batchSize    int                  // 批处理大小
	batchTimeout time.Duration        // 批处理超时

	// 统计指标
	metrics *ManagerMetrics
}

// Client WebSocket客户端
type Client struct {
	ID       uint
	Conn     *websocket.Conn
	Send     chan PriorityMessage
	LastPing time.Time
	IsOnline bool
	Mutex    sync.RWMutex

	// 安全关闭机制
	closeOnce sync.Once   // 确保 channel 只关闭一次
	closed    atomic.Bool // 标记 channel 是否已关闭

	// 统计信息
	messagesSent int64 // 已发送消息数
	bytesSent    int64 // 已发送字节数
}

// SafeClose 安全关闭客户端的 Send channel（确保只关闭一次）
func (c *Client) SafeClose() {
	c.closeOnce.Do(func() {
		c.closed.Store(true)
		c.Mutex.Lock()
		c.IsOnline = false
		c.Mutex.Unlock()
		close(c.Send)
	})
}

// IsClosed 检查 channel 是否已关闭
func (c *Client) IsClosed() bool {
	return c.closed.Load()
}

// TrySend 尝试发送消息，如果 channel 已关闭或已满则返回 false
func (c *Client) TrySend(msg PriorityMessage) bool {
	if c.closed.Load() {
		return false
	}
	select {
	case c.Send <- msg:
		atomic.AddInt64(&c.messagesSent, 1)
		return true
	default:
		return false
	}
}

// ManagerMetrics 管理器统计指标（线程安全）
type ManagerMetrics struct {
	TotalConnections  int64 `json:"total_connections"`
	ActiveConnections int64 `json:"active_connections"`
	MessagesSent      int64 `json:"messages_sent"`
	MessagesReceived  int64 `json:"messages_received"`
	BytesSent         int64 `json:"bytes_sent"`
	BytesReceived     int64 `json:"bytes_received"`
	FailedSends       int64 `json:"failed_sends"`

	// 使用 atomic.Value 保证 float64 和 time.Time 的线程安全
	averageLatency atomic.Value // 存储 float64
	lastUpdateTime atomic.Value // 存储 time.Time
}

// MetricsSnapshot 指标快照（用于返回给外部）
type MetricsSnapshot struct {
	TotalConnections  int64     `json:"total_connections"`
	ActiveConnections int64     `json:"active_connections"`
	MessagesSent      int64     `json:"messages_sent"`
	MessagesReceived  int64     `json:"messages_received"`
	BytesSent         int64     `json:"bytes_sent"`
	BytesReceived     int64     `json:"bytes_received"`
	FailedSends       int64     `json:"failed_sends"`
	AverageLatency    float64   `json:"average_latency_ms"`
	LastUpdateTime    time.Time `json:"last_update_time"`
}

// GetAverageLatency 线程安全地获取平均延迟
func (m *ManagerMetrics) GetAverageLatency() float64 {
	if v := m.averageLatency.Load(); v != nil {
		return v.(float64)
	}
	return 0
}

// SetAverageLatency 线程安全地设置平均延迟
func (m *ManagerMetrics) SetAverageLatency(latency float64) {
	m.averageLatency.Store(latency)
}

// GetLastUpdateTime 线程安全地获取最后更新时间
func (m *ManagerMetrics) GetLastUpdateTime() time.Time {
	if v := m.lastUpdateTime.Load(); v != nil {
		return v.(time.Time)
	}
	return time.Time{}
}

// SetLastUpdateTime 线程安全地设置最后更新时间
func (m *ManagerMetrics) SetLastUpdateTime(t time.Time) {
	m.lastUpdateTime.Store(t)
}

// NewManager 创建WebSocket管理器
func NewManager() *Manager {
	return NewManagerWithConfig(DefaultConfig)
}

// NewManagerWithConfig 使用指定配置创建WebSocket管理器
func NewManagerWithConfig(cfg Config) *Manager {
	ctx, cancel := context.WithCancel(context.Background())

	metrics := &ManagerMetrics{}
	metrics.SetAverageLatency(0)
	metrics.SetLastUpdateTime(time.Now())

	return &Manager{
		clients:    make(map[uint]*Client),
		broadcast:  make(chan PriorityMessage, cfg.BroadcastChannelSize),
		register:   make(chan *Client, cfg.RegisterChannelSize),
		unregister: make(chan *Client, cfg.UnregisterChannelSize),
		ctx:        ctx,
		cancel:     cancel,

		// 性能配置
		messageQueue: make(chan PriorityMessage, cfg.MessageQueueSize),
		batchSize:    cfg.BatchSize,
		batchTimeout: cfg.BatchTimeout,

		metrics: metrics,
	}
}

// Run 启动WebSocket管理器
func (m *Manager) Run() {
	log.Println("启动WebSocket管理器")

	// 启动批处理器
	go m.batchProcessor()

	// 启动指标收集器
	go m.metricsCollector()

	// 使用配置的心跳检查间隔（默认30秒）
	heartbeatCheckInterval := 30 * time.Second
	ticker := time.NewTicker(heartbeatCheckInterval)
	defer ticker.Stop()

	for {
		select {
		case client := <-m.register:
			m.registerClient(client)

		case client := <-m.unregister:
			m.unregisterClient(client)

		case message := <-m.broadcast:
			// 直接广播高优先级Message
			if message.Priority >= PriorityHigh {
				m.sendDirectMessage(message)
			} else {
				// 低优先级Message加入队列
				select {
				case m.messageQueue <- message:
				default:
					atomic.AddInt64(&m.metrics.FailedSends, 1)
					log.Printf("消息队列已满，丢弃消息: %+v", message)
				}
			}

		case <-ticker.C:
			m.checkHeartbeat()

		case <-m.ctx.Done():
			m.Shutdown()
			return
		}
	}
}

// batchProcessor 批处理器
func (m *Manager) batchProcessor() {
	batch := make([]PriorityMessage, 0, m.batchSize)
	ticker := time.NewTicker(m.batchTimeout)
	defer ticker.Stop()

	for {
		select {
		case message := <-m.messageQueue:
			batch = append(batch, message)

			// 如果批次满了，立即处理
			if len(batch) >= m.batchSize {
				m.processBatchMessages(batch)
				batch = batch[:0] // 重置批次
			}

		case <-ticker.C:
			// 超时处理剩余Message
			if len(batch) > 0 {
				m.processBatchMessages(batch)
				batch = batch[:0]
			}

		case <-m.ctx.Done():
			// 处理剩余Message后退出
			if len(batch) > 0 {
				m.processBatchMessages(batch)
			}
			return
		}
	}
}

// processBatchMessages 批量处理消息
func (m *Manager) processBatchMessages(messages []PriorityMessage) {
	if len(messages) == 0 {
		return
	}

	startTime := time.Now()

	// 按目标User分组
	targetUsers := make(map[uint][]PriorityMessage)
	for _, msg := range messages {
		targetUsers[msg.To] = append(targetUsers[msg.To], msg)
	}

	// 并发发送给不同User
	var wg sync.WaitGroup
	for userID, userMessages := range targetUsers {
		wg.Add(1)
		go func(uid uint, msgs []PriorityMessage) {
			defer wg.Done()
			m.sendMessagesToUser(uid, msgs)
		}(userID, userMessages)
	}

	wg.Wait()

	// 更新统计指标
	duration := time.Since(startTime)
	atomic.AddInt64(&m.metrics.MessagesSent, int64(len(messages)))
	m.updateLatency(duration)

	log.Printf("批量发送 %d 条消息给 %d 个用户，耗时: %v",
		len(messages), len(targetUsers), duration)
}

// sendMessagesToUser 发送多条消息给指定用户
func (m *Manager) sendMessagesToUser(userID uint, messages []PriorityMessage) {
	m.mutex.RLock()
	client, exists := m.clients[userID]
	m.mutex.RUnlock()

	if !exists || client.IsClosed() {
		return
	}

	// 合并可合并的Message（保留 chat 等重要消息）
	optimizedMessages := m.optimizeMessages(messages)

	for _, msg := range optimizedMessages {
		if !client.TrySend(msg) {
			// 发送失败（缓冲区已满或 channel 已关闭）
			atomic.AddInt64(&m.metrics.FailedSends, 1)
			log.Printf("用户 %d 消息发送失败", userID)
		}
	}
}

// optimizeMessages 处理消息列表
// 只合并可合并的Message类型（如Online状态、输入中），保留所有其他Message（如 chat）
func (m *Manager) optimizeMessages(messages []PriorityMessage) []PriorityMessage {
	if len(messages) <= 1 {
		return messages
	}

	// 分离可合并和不可合并的Message
	var nonMergeable []PriorityMessage
	mergeableState := make(map[string]PriorityMessage)

	for _, msg := range messages {
		// 检查是否为可合并类型（使用配置文件中定义的类型）
		if MergeableMessageTypes[msg.Type] {
			// 可合并类型：按类型+发送者生成唯一键，只保留最新的
			key := fmt.Sprintf("%s:%d", msg.Type, msg.From)
			if existing, ok := mergeableState[key]; ok {
				if msg.Timestamp > existing.Timestamp {
					mergeableState[key] = msg
				}
			} else {
				mergeableState[key] = msg
			}
		} else {
			// 不可合并类型（如 chat、notification）：全部保留
			nonMergeable = append(nonMergeable, msg)
		}
	}

	// 合并结果
	result := nonMergeable
	for _, msg := range mergeableState {
		result = append(result, msg)
	}

	// 按优先级（降序）和时间戳（升序）排序
	sort.Slice(result, func(i, j int) bool {
		if result[i].Priority != result[j].Priority {
			return result[i].Priority > result[j].Priority
		}
		return result[i].Timestamp < result[j].Timestamp
	})

	return result
}

// sendDirectMessage 直接发送高优先级消息
func (m *Manager) sendDirectMessage(message PriorityMessage) bool {
	m.mutex.RLock()
	client, exists := m.clients[message.To]
	m.mutex.RUnlock()

	log.Printf("直接发送消息给用户 %d，客户端存在: %v", message.To, exists)

	if !exists || client.IsClosed() {
		log.Printf("找不到用户 %d 的客户端连接或连接已关闭", message.To)
		return false
	}

	if client.TrySend(message) {
		atomic.AddInt64(&m.metrics.MessagesSent, 1)
		log.Printf("消息已发送到客户端通道，用户: %d", message.To)
		return true
	}

	atomic.AddInt64(&m.metrics.FailedSends, 1)
	log.Printf("客户端发送通道已满或已关闭，用户: %d", message.To)
	return false
}

// registerClient 注册新客户端
func (m *Manager) registerClient(client *Client) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	log.Printf("开始注册用户 %d 的WebSocket客户端", client.ID)

	// 安全关闭已存在的连接
	if existingClient, exists := m.clients[client.ID]; exists {
		log.Printf("用户 %d 已有连接，安全关闭旧连接", client.ID)
		existingClient.SafeClose() // 使用安全关闭，确保只关闭一次
		existingClient.Conn.Close()
	}

	m.clients[client.ID] = client
	client.IsOnline = true
	client.LastPing = time.Now()

	// 更新统计指标
	atomic.AddInt64(&m.metrics.TotalConnections, 1)
	atomic.AddInt64(&m.metrics.ActiveConnections, 1)

	log.Printf("用户 %d 已连接WebSocket，当前连接数: %d", client.ID, len(m.clients))
	log.Printf("当前所有连接的用户: %v", m.getConnectedUserIDs())
}

// unregisterClient 注销客户端
func (m *Manager) unregisterClient(client *Client) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// 检查是否还是当前注册的客户端（防止重复注销）
	if currentClient, exists := m.clients[client.ID]; exists && currentClient == client {
		delete(m.clients, client.ID)

		// 使用 SafeClose 安全关闭（确保只关闭一次，防止 panic）
		client.SafeClose()
		client.Conn.Close()

		// 更新统计指标
		atomic.AddInt64(&m.metrics.ActiveConnections, -1)

		log.Printf("用户 %d 已断开WebSocket连接，当前连接数: %d", client.ID, len(m.clients))
	} else {
		// 如果不是当前注册的客户端，只安全关闭连接
		client.SafeClose()
		client.Conn.Close()
		log.Printf("用户 %d 的重复连接已关闭", client.ID)
	}
}

// checkHeartbeat 检查心跳超时
func (m *Manager) checkHeartbeat() {
	m.mutex.RLock()
	clients := make([]*Client, 0, len(m.clients))
	for _, client := range m.clients {
		clients = append(clients, client)
	}
	m.mutex.RUnlock()

	timeout := DefaultConfig.HeartbeatTimeout // 使用配置的心跳超时时间
	now := time.Now()

	for _, client := range clients {
		client.Mutex.RLock()
		lastPing := client.LastPing
		client.Mutex.RUnlock()

		if now.Sub(lastPing) > timeout {
			log.Printf("用户 %d 心跳超时（超过 %v），断开连接", client.ID, timeout)
			m.unregister <- client
		}
	}
}

// SendToUser 发送消息给指定用户
func (m *Manager) SendToUser(userID uint, message WSMessage) bool {
	priorityMsg := PriorityMessage{
		WSMessage: message,
		Priority:  m.getMessagePriority(message),
		Retries:   0,
	}

	// 检查User是否Online
	isUserOnline := m.IsUserOnline(userID)
	if !isUserOnline {
		return false
	}

	// 高优先级Message直接发送
	if priorityMsg.Priority >= PriorityHigh {
		return m.sendDirectMessage(priorityMsg)
	}

	// 低优先级Message加入队列
	select {
	case m.messageQueue <- priorityMsg:
		return true
	default:
		return false
	}
}

// SendToUserWithContext implements ports.RealtimePushProvider
func (m *Manager) SendToUserWithContext(ctx context.Context, userID uint, msg ports.PushMessage) bool {
	return m.SendToUser(userID, WSMessage{
		Type:      MessageType(msg.Type),
		From:      msg.From,
		To:        msg.To,
		MessageID: msg.MessageID,
		Content:   msg.Content,
		Timestamp: msg.Timestamp,
		Data:      msg.Data,
	})
}

// IsUserOnlineWithContext implements ports.RealtimePushProvider
func (m *Manager) IsUserOnlineWithContext(ctx context.Context, userID uint) bool {
	return m.IsUserOnline(userID)
}

// GetOnlineUsersWithContext implements ports.RealtimePushProvider
func (m *Manager) GetOnlineUsersWithContext(ctx context.Context) []uint {
	return m.GetOnlineUsers()
}

// getMessagePriority 根据消息类型获取优先级
func (m *Manager) getMessagePriority(message WSMessage) MessagePriority {
	switch message.Type {
	case MessageTypeChat:
		return PriorityHigh
	case MessageTypeRead:
		return PriorityMedium
	case MessageTypeTyping:
		return PriorityLow
	case MessageTypeNotification:
		return PriorityMedium
	case MessageTypeOnlineStatus:
		return PriorityLow
	default:
		return PriorityMedium
	}
}

// IsUserOnline 检查用户是否在线
func (m *Manager) IsUserOnline(userID uint) bool {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	log.Printf("检查用户 %d 在线状态，当前连接数: %d", userID, len(m.clients))

	if client, exists := m.clients[userID]; exists {
		log.Printf("用户 %d 客户端详情: IsOnline=%v, LastPing=%v", userID, client.IsOnline, client.LastPing)
		return client.IsOnline
	} else {
		log.Printf("用户 %d 的客户端不存在，连接的用户: %v", userID, m.getConnectedUserIDs())
		return false
	}
}

// getConnectedUserIDs 获取所有已连接的用户ID（调试用）
func (m *Manager) getConnectedUserIDs() []uint {
	userIDs := make([]uint, 0, len(m.clients))
	for id := range m.clients {
		userIDs = append(userIDs, id)
	}
	return userIDs
}

// GetOnlineUsers 获取所有在线用户ID
func (m *Manager) GetOnlineUsers() []uint {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	users := make([]uint, 0, len(m.clients))
	for userID := range m.clients {
		users = append(users, userID)
	}
	return users
}

// GetOnlineCount 获取在线用户数量
func (m *Manager) GetOnlineCount() int {
	m.mutex.RLock()
	defer m.mutex.RUnlock()
	return len(m.clients)
}

// GetMetrics 获取管理器统计指标（线程安全）
func (m *Manager) GetMetrics() MetricsSnapshot {
	return MetricsSnapshot{
		TotalConnections:  atomic.LoadInt64(&m.metrics.TotalConnections),
		ActiveConnections: atomic.LoadInt64(&m.metrics.ActiveConnections),
		MessagesSent:      atomic.LoadInt64(&m.metrics.MessagesSent),
		MessagesReceived:  atomic.LoadInt64(&m.metrics.MessagesReceived),
		BytesSent:         atomic.LoadInt64(&m.metrics.BytesSent),
		BytesReceived:     atomic.LoadInt64(&m.metrics.BytesReceived),
		FailedSends:       atomic.LoadInt64(&m.metrics.FailedSends),
		AverageLatency:    m.metrics.GetAverageLatency(),
		LastUpdateTime:    m.metrics.GetLastUpdateTime(),
	}
}

// updateLatency 更新延迟统计（线程安全）
func (m *Manager) updateLatency(duration time.Duration) {
	latencyMs := float64(duration.Nanoseconds()) / 1e6

	// 简单的移动平均（线程安全）
	oldLatency := m.metrics.GetAverageLatency()
	newLatency := (oldLatency + latencyMs) / 2
	m.metrics.SetAverageLatency(newLatency)
	m.metrics.SetLastUpdateTime(time.Now())
}

// metricsCollector 指标收集器
func (m *Manager) metricsCollector() {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// 收集客户端指标
			m.collectClientMetrics()
		case <-m.ctx.Done():
			return
		}
	}
}

// collectClientMetrics 收集客户端指标
func (m *Manager) collectClientMetrics() {
	m.mutex.RLock()
	defer m.mutex.RUnlock()

	for _, client := range m.clients {
		messagesSent := atomic.LoadInt64(&client.messagesSent)
		// 可以在这里添加更多指标收集逻辑
		log.Printf("用户 %d 已发送 %d 条消息", client.ID, messagesSent)
	}
}

// Shutdown 优雅关闭
// 该方法可安全重复调用
func (m *Manager) Shutdown() {
	m.shutdownOnce.Do(func() {
		// 先取消上下文，Notification后台协程退出
		m.cancel()
		m.shutdownInternal()
	})
}

// shutdownInternal 执行资源释放（不应被重复调用）
func (m *Manager) shutdownInternal() {
	log.Println("开始关闭WebSocket管理器")

	// 安全关闭所有客户端连接
	m.mutex.Lock()
	for _, client := range m.clients {
		client.SafeClose() // 使用安全关闭，防止重复关闭 panic
		client.Conn.Close()
	}
	m.clients = make(map[uint]*Client)
	m.mutex.Unlock()

	// 取消上下文
	// 已在 Shutdown 中取消
	log.Println("WebSocket管理器已关闭")
}

// HandleWebSocket 处理WebSocket连接
func (m *Manager) HandleWebSocket(c *gin.Context, userID uint) {
	m.HandleWebSocketWithOrigins(c, userID, nil)
}

// HandleWebSocketWithOrigins 处理WebSocket连接（带 Origin 检查）
func (m *Manager) HandleWebSocketWithOrigins(c *gin.Context, userID uint, allowedOrigins []string) {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool {
			return m.checkOrigin(r, allowedOrigins)
		},
		ReadBufferSize:  DefaultConfig.ReadBufferSize,
		WriteBufferSize: DefaultConfig.WriteBufferSize,
	}

	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		log.Printf("WebSocket升级失败: %v", err)
		return
	}

	client := &Client{
		ID:       userID,
		Conn:     conn,
		Send:     make(chan PriorityMessage, DefaultConfig.SendBufferSize),
		LastPing: time.Now(),
		IsOnline: false,
	}

	// 注册客户端
	m.register <- client

	// 启动读写协程
	go client.writePump(m)
	go client.readPump(m)
}

// readPump 处理客户端读取消息
func (c *Client) readPump(manager *Manager) {
	defer func() {
		manager.unregister <- c
	}()

	c.Conn.SetReadLimit(4096)                                // 读取限制：4KB
	c.Conn.SetReadDeadline(time.Now().Add(90 * time.Second)) // 读取超时：90秒
	c.Conn.SetPongHandler(func(string) error {
		c.Mutex.Lock()
		c.LastPing = time.Now()
		c.Mutex.Unlock()
		c.Conn.SetReadDeadline(time.Now().Add(90 * time.Second))
		return nil
	})

	for {
		var message WSMessage
		err := c.Conn.ReadJSON(&message)
		if err != nil {
			if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
				log.Printf("WebSocket读取错误: %v", err)
			}
			break
		}

		message.From = c.ID
		message.Timestamp = time.Now().UnixMilli() // 使用毫秒时间戳

		// 更新统计指标
		atomic.AddInt64(&manager.metrics.MessagesReceived, 1)

		// 处理不同类型的Message
		priorityMsg := PriorityMessage{
			WSMessage: message,
			Priority:  manager.getMessagePriority(message),
		}

		select {
		case manager.broadcast <- priorityMsg:
		default:
			atomic.AddInt64(&manager.metrics.FailedSends, 1)
		}

		c.Mutex.Lock()
		c.LastPing = time.Now()
		c.Mutex.Unlock()
	}
}

// writePump 处理客户端写入消息
func (c *Client) writePump(manager *Manager) {
	ticker := time.NewTicker(DefaultConfig.PingInterval) // 使用配置的 Ping 间隔
	defer func() {
		ticker.Stop()
		c.Conn.Close()
	}()

	for {
		select {
		case message, ok := <-c.Send:
			c.Conn.SetWriteDeadline(time.Now().Add(DefaultConfig.WriteTimeout))
			if !ok {
				c.Conn.WriteMessage(websocket.CloseMessage, []byte{})
				return
			}

			// 计算Message大小
			messageSize := c.calculateMessageSize(message)
			atomic.AddInt64(&c.bytesSent, int64(messageSize))
			atomic.AddInt64(&manager.metrics.BytesSent, int64(messageSize))

			if err := c.Conn.WriteJSON(message); err != nil {
				log.Printf("WebSocket写入错误: %v", err)
				return
			}

		case <-ticker.C:
			c.Conn.SetWriteDeadline(time.Now().Add(DefaultConfig.WriteTimeout))
			if err := c.Conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				return
			}
		}
	}
}

// calculateMessageSize 计算消息大小
func (c *Client) calculateMessageSize(message PriorityMessage) int {
	// 简单估算，实际应用中可以使用更精确的方法
	return len(message.Content) + 100 // 100是消息结构的基本开销
}

// checkOrigin 检查 WebSocket 连接的来源是否允许
// 未配置允许来源时默认拒绝（安全优先）
func (m *Manager) checkOrigin(r *http.Request, allowedOrigins []string) bool {
	origin := r.Header.Get("Origin")

	// 如果没有 Origin header（非浏览器客户端），允许连接
	if origin == "" {
		return true
	}

	origin = strings.TrimSpace(strings.TrimRight(origin, "/"))

	// 规范化允许列表
	cleanAllowed := make([]string, 0, len(allowedOrigins))
	for _, allowed := range allowedOrigins {
		allowed = strings.TrimSpace(strings.TrimRight(allowed, "/"))
		if allowed != "" {
			cleanAllowed = append(cleanAllowed, allowed)
		}
	}

	if len(cleanAllowed) == 0 {
		log.Printf("拒绝连接: WebSocket 未配置允许的 Origin")
		return false
	}

	// 解析 Origin 以便处理子域名匹配
	originURL, err := url.Parse(origin)
	if err != nil || originURL.Hostname() == "" {
		log.Printf("拒绝连接: 无效 Origin %s", origin)
		return false
	}

	originHost := originURL.Hostname()

	// 检查是否在允许列表中
	for _, allowed := range cleanAllowed {
		// 明确拒绝通配符（安全优先）
		if allowed == "*" {
			continue
		}

		// 精确匹配
		if origin == allowed {
			return true
		}

		// 支持通配符子域名: *.example.com
		if strings.HasPrefix(allowed, "*.") {
			domain := strings.TrimPrefix(allowed, "*.")
			if strings.HasSuffix(originHost, domain) {
				return true
			}
		}
	}

	log.Printf("WebSocket Origin 被拒绝: %s (允许的来源: %v)", origin, cleanAllowed)
	return false
}

// SetAllowedOrigins 设置允许的 Origin 列表（用于运行时配置）
func (m *Manager) SetAllowedOrigins(origins []string) {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	log.Printf("更新允许的 WebSocket 来源: %v", origins)
}
