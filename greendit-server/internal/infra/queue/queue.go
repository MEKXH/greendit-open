// Package queue 提供基于RabbitMQ的消息队列服务
// 实现异步Message处理、任务队列、事件Notification等功能
package queue

import (
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"sync"
	"time"

	"greendit-server/internal/infra/config"
	"greendit-server/internal/infra/logger"

	json "github.com/bytedance/sonic"

	"github.com/rabbitmq/amqp091-go"
	"go.uber.org/zap"
)

// MessageType 消息类型枚举
type MessageType string

const (
	// Message相关Message类型

	// MessageTypePrivateMessage 私信消息
	MessageTypePrivateMessage MessageType = "private_message" // 私信
	MessageTypeMessageRead    MessageType = "message_read"    // 消息已读
	MessageTypeMessageDeleted MessageType = "message_deleted" // 消息删除

	// Notification相关Message类型

	// MessageTypeNotification 普通通知消息
	MessageTypeNotification        MessageType = "notification"         // 普通通知
	MessageTypeSystemNotify        MessageType = "system_notification"  // 系统通知
	MessageTypeBroadcast           MessageType = "broadcast"            // 广播通知
	MessageTypeNotificationCreated MessageType = "notification_created" // 通知已创建 (新增)

	// Post相关Message类型

	// MessageTypePostCreated 帖子创建事件消息
	MessageTypePostCreated  MessageType = "post_created"  // 帖子创建
	MessageTypePostVoted    MessageType = "post_voted"    // 帖子投票
	MessageTypePostDeleted  MessageType = "post_deleted"  // 帖子删除 (新增)
	MessageTypeCommentAdded MessageType = "comment_added" // 评论添加

	MessageTypeCommentVoted          MessageType = "comment_voted"           // 评论投票 (新增)
	MessageTypeCommunityStatsChanged MessageType = "community_stats_changed" // 社区统计变更 (新增)

	// User相关Message类型

	// MessageTypeUserOnline 用户上线事件消息
	MessageTypeUserOnline   MessageType = "user_online"   // 用户上线
	MessageTypeUserOffline  MessageType = "user_offline"  // 用户下线
	MessageTypeKarmaChanged MessageType = "karma_changed" // Karma 变更 (新增)
	MessageTypeBotMention   MessageType = "bot_mention"   // @Bot 提及
)

// QueueMessage 队列消息结构体
type QueueMessage struct {
	ID        string                 `json:"id"`         // 消息唯一ID
	Version   int                    `json:"version"`    // 消息版本号 (新增)
	Type      MessageType            `json:"type"`       // 消息类型
	UserID    uint                   `json:"user_id"`    // 目标用户ID
	SenderID  uint                   `json:"sender_id"`  // 发送者ID（可选）
	Content   string                 `json:"content"`    // 消息内容
	Data      map[string]interface{} `json:"data"`       // 附加数据
	Priority  int                    `json:"priority"`   // 优先级（0-9，9最高）
	Retry     int                    `json:"retry"`      // 重试次数
	CreatedAt time.Time              `json:"created_at"` // 创建时间
	ExpiresAt *time.Time             `json:"expires_at"` // 过期时间
}

// MessageHandler 消息处理器函数类型
type MessageHandler func(msg *QueueMessage) error

// QueueService 队列服务接口
type QueueService interface {
	// 连接管理
	Connect() error
	Close() error
	IsConnected() bool

	// 队列管理
	DeclareQueue(queueName string) error
	DeclareExchange(exchangeName, exchangeType string) error
	BindQueue(queueName, exchangeName, routingKey string) error

	// Message发送
	SendMessage(queueName string, message *QueueMessage) error
	SendToUser(userID uint, message *QueueMessage) error
	SendNotification(userID uint, message *QueueMessage) error
	BroadcastMessage(message *QueueMessage) error

	// Message消费
	ConsumeMessages(queueName string, handler MessageHandler) error
	ConsumeUserMessages(userID uint, handler MessageHandler) error
	StopConsuming(queueName string) error

	// 队列状态
	GetQueueInfo(queueName string) (int, error)            // 返回队列中的消息数量
	PurgeQueue(queueName string) error                     // 清空队列
	ReplayDLQ(dlqName, targetExchange string) (int, error) // 回放死信队列消息
}

// consumerLifecycle 消费者生命周期管理结构体
// 跟踪单个队列消费者的状态、控制通道和处理器
type consumerLifecycle struct {
	handler     MessageHandler // 消息处理函数
	consumerTag string         // 消费者标签，用于标识和取消消费
	cancelFn    func() error   // 取消消费的回调函数
	stopCh      chan struct{}  // 停止信号通道
	doneCh      chan struct{}  // 完成信号通道
	starting    bool           // 是否正在启动中
	running     bool           // 是否正在运行中
}

// consumeDeliveriesFunc 消费投递消息的函数类型，用于依赖注入以支持测试
type consumeDeliveriesFunc func(ch *amqp091.Channel, queueName, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp091.Table) (<-chan amqp091.Delivery, error)

// cancelConsumerFunc 取消消费者的函数类型，用于依赖注入以支持测试
type cancelConsumerFunc func(ch *amqp091.Channel, consumer string, noWait bool) error

// declareQueueFunc 声明队列的函数类型，用于依赖注入以支持测试
type declareQueueFunc func(queueName string) error

// recoverConsumeFunc 恢复消费的函数类型，用于重连后恢复消费者
type recoverConsumeFunc func(queueName string, handler MessageHandler) error

// rabbitMQService RabbitMQ队列服务实现
type rabbitMQService struct {
	config            *config.RabbitMQConfig
	connection        *amqp091.Connection
	channel           *amqp091.Channel
	consumers         map[string]*consumerLifecycle
	connected         bool
	mu                sync.RWMutex  // 保护连接状态和消费者列表
	watchStopCh       chan struct{} // 新增：用于停止旧的 watchConnection 协程
	consumeDeliveries consumeDeliveriesFunc
	cancelConsumer    cancelConsumerFunc
	declareQueueFn    declareQueueFunc
	recoverConsumeFn  recoverConsumeFunc
}

// NewQueueService 创建新的队列服务实例
func NewQueueService(cfg *config.RabbitMQConfig) QueueService {
	svc := &rabbitMQService{
		config:    cfg,
		consumers: make(map[string]*consumerLifecycle),
		connected: false,
	}
	svc.consumeDeliveries = func(ch *amqp091.Channel, queueName, consumer string, autoAck, exclusive, noLocal, noWait bool, args amqp091.Table) (<-chan amqp091.Delivery, error) {
		return ch.Consume(queueName, consumer, autoAck, exclusive, noLocal, noWait, args)
	}
	svc.cancelConsumer = func(ch *amqp091.Channel, consumer string, noWait bool) error {
		return ch.Cancel(consumer, noWait)
	}
	svc.declareQueueFn = func(queueName string) error {
		return svc.declareQueueInternal(queueName)
	}
	svc.recoverConsumeFn = func(queueName string, handler MessageHandler) error {
		return svc.ConsumeMessages(queueName, handler)
	}
	return svc
}

// Connect 连接到RabbitMQ服务器
func (r *rabbitMQService) Connect() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.connectInternal()
}

// connectInternal 内部连接逻辑（不加锁）
func (r *rabbitMQService) connectInternal() error {
	if !r.config.Enabled {
		logger.Info("RabbitMQ队列服务未启用")
		return nil
	}

	if r.connected && r.connection != nil && !r.connection.IsClosed() {
		return nil
	}

	// 构建连接URL
	var url string
	if r.config.URL != "" {
		url = r.config.URL
	} else {
		url = fmt.Sprintf("amqp://%s:%s@%s:%d%s",
			r.config.Username,
			r.config.Password,
			r.config.Host,
			r.config.Port,
			r.config.VHost,
		)
	}

	// 建立连接
	conn, err := amqp091.Dial(url)
	if err != nil {
		logger.LogError(err, "rabbitmq_connection_failed", zap.String("url", url))
		return fmt.Errorf("连接RabbitMQ失败: %w", err)
	}

	// 创建通道
	ch, err := conn.Channel()
	if err != nil {
		if closeErr := conn.Close(); closeErr != nil {
			logger.LogError(closeErr, "rabbitmq_connection_close_failed")
		}
		logger.LogError(err, "rabbitmq_channel_failed")
		return fmt.Errorf("创建RabbitMQ通道失败: %w", err)
	}

	// 设置QoS
	err = ch.Qos(
		r.config.PrefetchCount, // 预取消息数量
		0,                      // 预取大小（0表示无限制）
		false,                  // 是否全局设置
	)
	if err != nil {
		if closeErr := ch.Close(); closeErr != nil {
			logger.LogError(closeErr, "rabbitmq_channel_close_failed")
		}
		if closeErr := conn.Close(); closeErr != nil {
			logger.LogError(closeErr, "rabbitmq_connection_close_failed")
		}
		logger.LogError(err, "rabbitmq_qos_failed")
		return fmt.Errorf("设置RabbitMQ QoS失败: %w", err)
	}

	r.connection = conn
	r.channel = ch
	r.connected = true

	// 初始化默认交换机和队列
	if err := r.initializeInfrastructure(); err != nil {
		// 注意：initializeInfrastructure 内部也不应该再加锁
		r.connected = false
		if closeErr := r.closeInternal(); closeErr != nil {
			logger.LogError(closeErr, "rabbitmq_close_failed_during_init")
		}
		return fmt.Errorf("初始化RabbitMQ基础设施失败: %w", err)
	}

	// 监听连接断开并自动重连
	if r.watchStopCh != nil {
		close(r.watchStopCh)
	}
	r.watchStopCh = make(chan struct{})
	go r.watchConnection(conn)

	logger.Info("RabbitMQ连接成功", zap.String("url", url))
	return nil
}

// watchConnection 监听 RabbitMQ 连接关闭事件
func (r *rabbitMQService) watchConnection(conn *amqp091.Connection) {
	closeChan := make(chan *amqp091.Error)
	conn.NotifyClose(closeChan)

	select {
	case err := <-closeChan:
		if err != nil {
			logger.Error("RabbitMQ 连接异常断开，准备重连", zap.Error(err))
		} else {
			logger.Info("RabbitMQ 连接正常关闭")
			return // 正常关闭不需要重连
		}
	case <-r.watchStopCh:
		logger.Debug("旧的 watchConnection 协程已停止")
		return
	}

	r.mu.Lock()
	r.connected = false
	r.markConsumersDisconnected()
	r.mu.Unlock()

	r.handleReconnect()
}

// handleReconnect 处理重连逻辑
func (r *rabbitMQService) handleReconnect() {
	backoff := 1 * time.Second
	maxBackoff := 60 * time.Second

	for {
		// 检查是否是因为 Close() 被调用而断开
		r.mu.RLock()
		if r.connection != nil && r.connection.IsClosed() && !r.connected {
			// 如果是手动关闭，可能不需要重连，但 watchConnection 里的逻辑已经处理了部分
		}
		r.mu.RUnlock()

		logger.Info("尝试重新连接 RabbitMQ...", zap.Duration("backoff", backoff))
		if err := r.Connect(); err == nil {
			logger.Info("RabbitMQ 重连成功，准备恢复消费者")
			if err := r.recoverConsumers(); err != nil {
				logger.Error("重连后恢复消费者存在失败项", zap.Error(err))
			}
			return
		}

		time.Sleep(backoff)
		backoff *= 2
		if backoff > maxBackoff {
			backoff = maxBackoff
		}
	}
}

// markConsumersDisconnected 将所有消费者标记为断开状态，清除运行时信息
func (r *rabbitMQService) markConsumersDisconnected() {
	for _, lifecycle := range r.consumers {
		lifecycle.starting = false
		lifecycle.running = false
		lifecycle.consumerTag = ""
		lifecycle.cancelFn = nil
		lifecycle.stopCh = nil
		lifecycle.doneCh = nil
	}
}

// recoverConsumers 重连后恢复所有已注册的消费者
func (r *rabbitMQService) recoverConsumers() error {
	r.mu.RLock()
	type recoverTarget struct {
		queueName string
		handler   MessageHandler
	}
	targets := make([]recoverTarget, 0, len(r.consumers))
	for queueName, lifecycle := range r.consumers {
		if lifecycle == nil || lifecycle.handler == nil || lifecycle.running {
			continue
		}
		targets = append(targets, recoverTarget{queueName: queueName, handler: lifecycle.handler})
	}
	r.mu.RUnlock()

	var errs []error
	for _, target := range targets {
		if err := r.recoverConsumeFn(target.queueName, target.handler); err != nil {
			errs = append(errs, fmt.Errorf("queue %s: %w", target.queueName, err))
			logger.Error("重连后恢复消费者失败", zap.String("queue", target.queueName), zap.Error(err))
		} else {
			logger.Info("重连后恢复消费者成功", zap.String("queue", target.queueName))
		}
	}

	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return nil
}

// Close 关闭RabbitMQ连接
func (r *rabbitMQService) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.closeInternal()
}

// closeInternal 内部关闭逻辑（不加锁），关闭通道、连接并清理消费者
func (r *rabbitMQService) closeInternal() error {
	if !r.connected {
		return nil
	}

	var closeErrors []error

	// 关闭通道
	if r.channel != nil {
		if err := r.channel.Close(); err != nil {
			closeErrors = append(closeErrors, fmt.Errorf("关闭通道失败: %w", err))
		}
	}

	// 关闭连接
	if r.connection != nil {
		if err := r.connection.Close(); err != nil {
			closeErrors = append(closeErrors, fmt.Errorf("关闭连接失败: %w", err))
		}
	}

	r.connected = false
	// 注意：主动关闭时不清理 consumers 列表，以便在某些极端情况下仍能保留配置，
	// 但通常 Close() 意味着彻底停止服务
	// 为符合常规逻辑，Close 时应清理
	r.consumers = make(map[string]*consumerLifecycle)

	if r.watchStopCh != nil {
		close(r.watchStopCh)
		r.watchStopCh = nil
	}

	if len(closeErrors) > 0 {
		return fmt.Errorf("关闭RabbitMQ时发生错误: %v", closeErrors)
	}

	logger.Info("RabbitMQ连接已关闭")
	return nil
}

// IsConnected 检查是否连接
func (r *rabbitMQService) IsConnected() bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.connected && r.connection != nil && !r.connection.IsClosed()
}

// initializeInfrastructure 初始化基础设施（交换机、队列等）
func (r *rabbitMQService) initializeInfrastructure() error {
	// 声明默认交换机
	if err := r.declareExchangeInternal(r.config.Exchange, "topic"); err != nil {
		return fmt.Errorf("声明默认交换机失败: %w", err)
	}

	// 声明死信交换机
	dlxExchange := "dlx." + r.config.Exchange
	if err := r.declareExchangeInternal(dlxExchange, "topic"); err != nil {
		return fmt.Errorf("声明死信交换机失败: %w", err)
	}

	// 声明系统广播队列
	broadcastQueue := "system.broadcast"
	if err := r.declareQueueInternal(broadcastQueue); err != nil {
		return fmt.Errorf("声明广播队列失败: %w", err)
	}

	// 绑定广播队列
	if err := r.bindQueueInternal(broadcastQueue, r.config.Exchange, "broadcast.*"); err != nil {
		return fmt.Errorf("绑定广播队列失败: %w", err)
	}

	// 声明系统Notification队列
	notificationQueue := "system.notifications"
	if err := r.declareQueueInternal(notificationQueue); err != nil {
		return fmt.Errorf("声明通知队列失败: %w", err)
	}

	// 绑定Notification队列
	if err := r.bindQueueInternal(notificationQueue, r.config.Exchange, "notification.*"); err != nil {
		return fmt.Errorf("绑定通知队列失败: %w", err)
	}

	// 声明通用死信队列 (DLQ)
	dlqName := "system.dead-letters"
	if _, err := r.channel.QueueDeclare(
		dlqName,
		true,  // durable
		false, // auto-delete
		false, // exclusive
		false, // no-wait
		nil,   // arguments
	); err != nil {
		return fmt.Errorf("声明死信队列失败: %w", err)
	}

	// 绑定死信队列到死信交换机
	if err := r.bindQueueInternal(dlqName, dlxExchange, "#"); err != nil {
		return fmt.Errorf("绑定死信队列失败: %w", err)
	}

	logger.Info("RabbitMQ基础设施初始化完成")
	return nil
}

// DeclareExchange 声明交换机
func (r *rabbitMQService) DeclareExchange(exchangeName, exchangeType string) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.declareExchangeInternal(exchangeName, exchangeType)
}

// declareExchangeInternal 内部声明交换机逻辑（不加锁）
func (r *rabbitMQService) declareExchangeInternal(exchangeName, exchangeType string) error {
	if !r.isConnectedInternal() {
		return errors.New("RabbitMQ未连接")
	}

	return r.channel.ExchangeDeclare(
		exchangeName,        // 交换机名称
		exchangeType,        // 交换机类型
		r.config.Durable,    // 是否持久化
		r.config.AutoDelete, // 是否自动删除
		false,               // 是否内部使用
		r.config.NoWait,     // 是否等待确认
		nil,                 // 额外参数
	)
}

// DeclareQueue 声明队列
func (r *rabbitMQService) DeclareQueue(queueName string) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.declareQueueInternal(queueName)
}

// declareQueueInternal 内部声明队列逻辑（不加锁），配置死信交换机和消息 TTL
func (r *rabbitMQService) declareQueueInternal(queueName string) error {
	if !r.isConnectedInternal() {
		return errors.New("RabbitMQ未连接")
	}

	// 队列参数：设置死信交换机和Message TTL
	// TTL 改为 24 小时（86400000 毫秒），确保重要通知不会过早丢失
	args := amqp091.Table{
		"x-dead-letter-exchange": "dlx." + r.config.Exchange,
		"x-message-ttl":          86400000, // 24小时 TTL
	}

	_, err := r.channel.QueueDeclare(
		queueName,           // 队列名称
		r.config.Durable,    // 是否持久化
		r.config.AutoDelete, // 是否自动删除
		r.config.Exclusive,  // 是否独占
		r.config.NoWait,     // 是否等待确认
		args,                // 额外参数
	)

	return err
}

// BindQueue 绑定队列到交换机
func (r *rabbitMQService) BindQueue(queueName, exchangeName, routingKey string) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.bindQueueInternal(queueName, exchangeName, routingKey)
}

// bindQueueInternal 内部绑定队列到交换机逻辑（不加锁）
func (r *rabbitMQService) bindQueueInternal(queueName, exchangeName, routingKey string) error {
	if !r.isConnectedInternal() {
		return errors.New("RabbitMQ未连接")
	}

	return r.channel.QueueBind(
		queueName,       // 队列名称
		routingKey,      // 路由键
		exchangeName,    // 交换机名称
		r.config.NoWait, // 是否等待确认
		nil,             // 额外参数
	)
}

// isConnectedInternal 内部连接检查（不加锁）
func (r *rabbitMQService) isConnectedInternal() bool {
	return r.connected && r.connection != nil && !r.connection.IsClosed()
}

// SendMessage 发送消息到指定队列
func (r *rabbitMQService) SendMessage(queueName string, message *QueueMessage) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if !r.isConnectedInternal() {
		return errors.New("RabbitMQ未连接")
	}

	// 确保队列存在 (使用内部非锁版本)
	if err := r.declareQueueInternal(queueName); err != nil {
		return fmt.Errorf("声明队列失败: %w", err)
	}

	// 序列化Message
	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("序列化消息失败: %w", err)
	}

	// 设置Message属性
	headers := amqp091.Table{
		"message_type": string(message.Type),
		"user_id":      int64(message.UserID),
		"sender_id":    int64(message.SenderID),
		"priority":     message.Priority,
		"retry_count":  message.Retry,
	}

	// 添加调试日志
	logger.Info("准备发布消息",
		zap.String("queue", queueName),
		zap.String("message_id", message.ID),
		zap.Any("headers", headers),
		zap.Int("body_length", len(body)),
	)

	// 设置过期时间
	var expiration string
	if message.ExpiresAt != nil {
		ttl := time.Until(*message.ExpiresAt)
		if ttl > 0 {
			expiration = fmt.Sprintf("%d", ttl.Milliseconds())
		}
	}

	// 发布Message
	return r.channel.Publish(
		"",        // 交换机（空字符串表示默认交换机）
		queueName, // 路由键（队列名称）
		false,     // 是否强制发送
		false,     // 是否立即发送
		amqp091.Publishing{
			ContentType:  "application/json",
			Body:         body,
			Headers:      headers,
			Priority:     uint8(message.Priority),
			Timestamp:    message.CreatedAt,
			Expiration:   expiration,
			DeliveryMode: 2, // 持久化消息
		},
	)
}

// SendToUser 发送消息给特定用户
func (r *rabbitMQService) SendToUser(userID uint, message *QueueMessage) error {
	queueName := fmt.Sprintf("user.%d.messages", userID)
	message.UserID = userID

	// 绑定User队列到交换机
	if err := r.DeclareQueue(queueName); err != nil {
		return fmt.Errorf("声明用户队列失败: %w", err)
	}

	routingKey := fmt.Sprintf("user.%d.message", userID)
	if err := r.BindQueue(queueName, r.config.Exchange, routingKey); err != nil {
		return fmt.Errorf("绑定用户队列失败: %w", err)
	}

	return r.SendMessage(queueName, message)
}

// SendNotification 发送通知给用户
func (r *rabbitMQService) SendNotification(userID uint, message *QueueMessage) error {
	queueName := fmt.Sprintf("user.%d.notifications", userID)
	message.UserID = userID
	message.Type = MessageTypeNotification

	// 绑定Notification队列到交换机
	if err := r.DeclareQueue(queueName); err != nil {
		return fmt.Errorf("声明通知队列失败: %w", err)
	}

	routingKey := fmt.Sprintf("user.%d.notification", userID)
	if err := r.BindQueue(queueName, r.config.Exchange, routingKey); err != nil {
		return fmt.Errorf("绑定通知队列失败: %w", err)
	}

	return r.SendMessage(queueName, message)
}

// BroadcastMessage 广播消息给所有用户
func (r *rabbitMQService) BroadcastMessage(message *QueueMessage) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if !r.isConnectedInternal() {
		return errors.New("RabbitMQ未连接")
	}

	message.Type = MessageTypeBroadcast
	routingKey := "broadcast.all"

	// 序列化Message
	body, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("序列化广播消息失败: %w", err)
	}

	// 发布到交换机
	return r.channel.Publish(
		r.config.Exchange, // 交换机
		routingKey,        // 路由键
		false,             // 是否强制发送
		false,             // 是否立即发送
		amqp091.Publishing{
			ContentType:  "application/json",
			Body:         body,
			Priority:     uint8(message.Priority),
			Timestamp:    message.CreatedAt,
			DeliveryMode: 2, // 持久化消息
		},
	)
}

// ConsumeMessages 消费指定队列的消息
func (r *rabbitMQService) ConsumeMessages(queueName string, handler MessageHandler) error {
	if handler == nil {
		return errors.New("handler不能为空")
	}

	r.mu.Lock()
	ch := r.channel
	connected := r.connected
	if !connected || ch == nil {
		r.mu.Unlock()
		return errors.New("RabbitMQ未连接")
	}

	lifecycle, exists := r.consumers[queueName]
	if !exists {
		lifecycle = &consumerLifecycle{}
		r.consumers[queueName] = lifecycle
	}
	if lifecycle.running || lifecycle.starting {
		r.mu.Unlock()
		logger.Debug("队列已在消费中，跳过重复启动", zap.String("queue", queueName))
		return nil
	}
	lifecycle.handler = handler
	lifecycle.starting = true
	r.mu.Unlock()

	// 确保队列存在 (使用内部非锁版本，它是幂等的且在连接状态下是安全的)
	if err := r.declareQueueFn(queueName); err != nil {
		r.mu.Lock()
		if current, ok := r.consumers[queueName]; ok {
			current.starting = false
		}
		r.mu.Unlock()
		return fmt.Errorf("声明队列失败: %w", err)
	}

	consumerTag := fmt.Sprintf("consumer.%s.%d", queueName, time.Now().UnixNano())
	// 开始消费 (耗时操作，不加锁)
	deliveries, err := r.consumeDeliveries(ch, queueName, consumerTag, false, r.config.Exclusive, false, r.config.NoWait, nil)
	if err != nil {
		r.mu.Lock()
		if current, ok := r.consumers[queueName]; ok {
			current.starting = false
		}
		r.mu.Unlock()
		return fmt.Errorf("开始消费失败: %w", err)
	}

	cancelFn := func() error {
		return r.cancelConsumer(ch, consumerTag, false)
	}

	r.mu.Lock()
	current, ok := r.consumers[queueName]
	if !ok {
		current = &consumerLifecycle{}
		r.consumers[queueName] = current
	}
	if current.running {
		current.starting = false
		r.mu.Unlock()
		if cancelErr := cancelFn(); cancelErr != nil {
			logger.LogError(cancelErr, "cancel_duplicate_consumer_failed", zap.String("queue", queueName))
		}
		return nil
	}
	current.handler = handler
	current.consumerTag = consumerTag
	current.cancelFn = cancelFn
	current.stopCh = make(chan struct{})
	current.doneCh = make(chan struct{})
	current.starting = false
	current.running = true
	stopCh := current.stopCh
	doneCh := current.doneCh
	r.mu.Unlock()

	// 启动Message处理协程
	go r.processMessages(queueName, deliveries, handler, stopCh, doneCh)

	logger.Info("开始消费队列消息", zap.String("queue", queueName), zap.String("consumer_tag", consumerTag))
	return nil
}

// ConsumeUserMessages 消费用户的私信队列
func (r *rabbitMQService) ConsumeUserMessages(userID uint, handler MessageHandler) error {
	queueName := fmt.Sprintf("user.%d.messages", userID)
	return r.ConsumeMessages(queueName, handler)
}

// StopConsuming 停止消费指定队列
func (r *rabbitMQService) StopConsuming(queueName string) error {
	r.mu.Lock()
	lifecycle, ok := r.consumers[queueName]
	if !ok {
		r.mu.Unlock()
		return nil
	}
	delete(r.consumers, queueName)
	lifecycle.running = false
	lifecycle.starting = false
	cancelFn := lifecycle.cancelFn
	stopCh := lifecycle.stopCh
	doneCh := lifecycle.doneCh
	r.mu.Unlock()

	if stopCh != nil {
		select {
		case <-stopCh:
		default:
			close(stopCh)
		}
	}

	var stopErr error
	if cancelFn != nil {
		if err := cancelFn(); err != nil {
			stopErr = err
		}
	}
	if doneCh != nil {
		select {
		case <-doneCh:
		case <-time.After(2 * time.Second):
			logger.Warn("等待消费者退出超时", zap.String("queue", queueName))
		}
	}

	if stopErr != nil {
		return fmt.Errorf("停止消费者失败: %w", stopErr)
	}
	logger.Info("停止消费队列消息", zap.String("queue", queueName))
	return nil
}

// retryItem 重试任务项
type retryItem struct {
	queueName string
	message   QueueMessage
	attempt   int
}

// processMessages 处理消息的协程
func (r *rabbitMQService) processMessages(queueName string, deliveries <-chan amqp091.Delivery, handler MessageHandler, stopCh <-chan struct{}, doneCh chan struct{}) {
	defer close(doneCh)
	defer r.markConsumerStopped(queueName, doneCh)

	// 创建非阻塞重试队列
	retryQueue := make(chan retryItem, 1000)
	defer close(retryQueue)

	// 启动重试工作协程
	go r.retryWorker(retryQueue)

	for {
		select {
		case <-stopCh:
			return
		case delivery, ok := <-deliveries:
			if !ok {
				return
			}
			func() {
				defer func() {
					if rec := recover(); rec != nil {
						logger.Error("消息处理发生panic",
							zap.String("queue", queueName),
							zap.Any("panic", rec),
						)
						if err := delivery.Nack(false, true); err != nil { // 拒绝消息并重新入队
							logger.LogError(err, "nack_failed", zap.String("queue", queueName))
						}
					}
				}()

				// 解析Message
				var message QueueMessage
				if err := json.Unmarshal(delivery.Body, &message); err != nil {
					logger.LogError(err, "message_parse_failed",
						zap.String("queue", queueName),
						zap.String("body", string(delivery.Body)),
					)
					if nackErr := delivery.Nack(false, false); nackErr != nil { // 拒绝消息且不重新入队
						logger.LogError(nackErr, "nack_failed", zap.String("queue", queueName))
					}
					return
				}

				// 处理Message
				if err := handler(&message); err != nil {
					logger.LogError(err, "message_handle_failed",
						zap.String("queue", queueName),
						zap.String("message_id", message.ID),
						zap.String("message_type", string(message.Type)),
					)

					// 检查是否需要重试（非阻塞方式）
					if message.Retry < r.config.MaxRetries {
						select {
						case retryQueue <- retryItem{
							queueName: queueName,
							message:   message,
							attempt:   message.Retry + 1,
						}:
							logger.Debug("消息已加入重试队列",
								zap.String("message_id", message.ID),
								zap.Int("attempt", message.Retry+1),
							)
						default:
							logger.Warn("重试队列已满，丢弃消息",
								zap.String("message_id", message.ID),
							)
						}
					}

					if nackErr := delivery.Nack(false, false); nackErr != nil { // 拒绝消息
						logger.LogError(nackErr, "nack_failed", zap.String("queue", queueName))
					}
					return
				}

				// 确认Message处理成功
				if err := delivery.Ack(false); err != nil {
					logger.LogError(err, "ack_failed",
						zap.String("queue", queueName),
						zap.String("message_id", message.ID),
					)
				} else {
					logger.Debug("消息处理成功",
						zap.String("queue", queueName),
						zap.String("message_id", message.ID),
						zap.String("message_type", string(message.Type)),
					)
				}
			}()
		}
	}
}

// markConsumerStopped 标记指定队列的消费者为已停止状态，清除运行时信息
func (r *rabbitMQService) markConsumerStopped(queueName string, doneCh chan struct{}) {
	r.mu.Lock()
	defer r.mu.Unlock()

	lifecycle, ok := r.consumers[queueName]
	if !ok || lifecycle == nil || lifecycle.doneCh != doneCh {
		return
	}
	lifecycle.running = false
	lifecycle.starting = false
	lifecycle.consumerTag = ""
	lifecycle.cancelFn = nil
	lifecycle.stopCh = nil
	lifecycle.doneCh = nil
}

// retryWorker 重试工作协程（非阻塞）
// 使用指数退避策略：delay = attempt^2 秒，最大 30 秒
func (r *rabbitMQService) retryWorker(retryQueue <-chan retryItem) {
	// 限制并发重试的协程数量，避免故障时 goroutine 爆炸
	sem := make(chan struct{}, 50)

	for item := range retryQueue {
		sem <- struct{}{}
		go func(ri retryItem) {
			defer func() { <-sem }()

			// 指数退避延迟：attempt^2 秒，最大 30 秒
			delay := time.Duration(ri.attempt*ri.attempt) * time.Second
			if delay > 30*time.Second {
				delay = 30 * time.Second
			}

			logger.Debug("等待重试",
				zap.String("message_id", ri.message.ID),
				zap.Int("attempt", ri.attempt),
				zap.Duration("delay", delay),
			)

			time.Sleep(delay)

			ri.message.Retry = ri.attempt
			if err := r.SendMessage(ri.queueName, &ri.message); err != nil {
				logger.LogError(err, "message_retry_failed",
					zap.String("message_id", ri.message.ID),
					zap.Int("attempt", ri.attempt),
				)
			} else {
				logger.Debug("消息重试发送成功",
					zap.String("message_id", ri.message.ID),
					zap.Int("attempt", ri.attempt),
				)
			}
		}(item)
	}
}

// GetQueueInfo 获取队列信息
func (r *rabbitMQService) GetQueueInfo(queueName string) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if !r.isConnectedInternal() {
		return 0, errors.New("RabbitMQ未连接")
	}

	queue, err := r.channel.QueueDeclarePassive(
		queueName, // 队列名称
		true,      // durable
		false,     // autoDelete
		false,     // exclusive
		false,     // noWait
		nil,       // arguments
	)
	if err != nil {
		return 0, fmt.Errorf("获取队列信息失败: %w", err)
	}

	return queue.Messages, nil
}

// PurgeQueue 清空队列
func (r *rabbitMQService) PurgeQueue(queueName string) error {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if !r.isConnectedInternal() {
		return errors.New("RabbitMQ未连接")
	}

	_, err := r.channel.QueuePurge(queueName, false)
	if err != nil {
		return fmt.Errorf("清空队列失败: %w", err)
	}

	logger.Info("队列已清空", zap.String("queue", queueName))
	return nil
}

// ReplayDLQ 回放死信队列消息
func (r *rabbitMQService) ReplayDLQ(dlqName, targetExchange string) (int, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if !r.isConnectedInternal() {
		return 0, errors.New("RabbitMQ未连接")
	}

	count := 0
	for {
		msg, ok, err := r.channel.Get(dlqName, false) // 手动获取，不自动确认
		if err != nil {
			return count, fmt.Errorf("从死信队列获取消息失败: %w", err)
		}
		if !ok {
			break // 队列已空
		}

		// 重新发布到目标交换机
		// 注意：路由键通常存储在 x-death header 中，或者我们可以通过其他方式确定
		// 这里简单处理：如果 header 中有 x-original-routing-key，则使用它；否则使用 msg.RoutingKey
		routingKey := msg.RoutingKey
		if originalKey, ok := msg.Headers["x-original-routing-key"].(string); ok {
			routingKey = originalKey
		}

		err = r.channel.Publish(
			targetExchange,
			routingKey,
			false,
			false,
			amqp091.Publishing{
				ContentType:  msg.ContentType,
				Body:         msg.Body,
				Headers:      msg.Headers,
				Priority:     msg.Priority,
				DeliveryMode: msg.DeliveryMode,
			},
		)

		if err != nil {
			// 发布失败，不确认Message，以便下次重试
			_ = msg.Nack(false, true)
			return count, fmt.Errorf("重新发布消息失败: %w", err)
		}

		// 发布成功，确认原始Message
		_ = msg.Ack(false)
		count++
	}

	logger.Info("死信队列回放完成", zap.String("dlq", dlqName), zap.Int("count", count))
	return count, nil
}

// GenerateMessageID 生成消息ID
func GenerateMessageID() string {
	now := time.Now()
	// 使用 crypto/rand 替代 math/rand 以增强安全性
	num, err := rand.Int(rand.Reader, big.NewInt(1000000))
	if err != nil {
		// 降级使用时间戳混合纳秒避免完全崩溃，实际极少发生
		return fmt.Sprintf("msg_%d_err", now.UnixNano())
	}
	return fmt.Sprintf("msg_%d_%06d", now.UnixNano(), num.Int64())
}

// NewQueueMessage 创建新的队列消息
func NewQueueMessage(messageType MessageType, userID uint, content string, data map[string]interface{}) *QueueMessage {
	return &QueueMessage{
		ID:        GenerateMessageID(),
		Version:   1, // 初始版本为 1
		Type:      messageType,
		UserID:    userID,
		Content:   content,
		Data:      data,
		Priority:  1,
		Retry:     0,
		CreatedAt: time.Now(),
	}
}
