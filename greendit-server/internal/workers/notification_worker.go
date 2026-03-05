// Package workers 提供后台异步任务处理器，消费消息队列中的事件并执行相应的业务逻辑
package workers

import (
	"context"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/infra/queue"
	ws "greendit-server/internal/infra/websocket"
	"time"

	"go.uber.org/zap"
)

// NotificationWorker 处理通知的实时推送
type NotificationWorker struct {
	queueService queue.QueueService
	wsManager    *ws.Manager
}

// NewNotificationWorker 创建新的 NotificationWorker 实例
func NewNotificationWorker(queueService queue.QueueService, wsManager *ws.Manager) *NotificationWorker {
	return &NotificationWorker{
		queueService: queueService,
		wsManager:    wsManager,
	}
}

// Start 启动 Worker
func (w *NotificationWorker) Start(ctx context.Context) error {
	if w.queueService == nil || w.wsManager == nil {
		return nil
	}

	// 监听Notification创建事件
	err := w.queueService.ConsumeMessages("notification.push", w.handleMessage)
	if err != nil {
		return err
	}

	logger.Info("Notification worker 启动成功")
	<-ctx.Done()
	return nil
}

// handleMessage 处理通知推送消息，检查用户在线状态并通过 WebSocket 实时推送
func (w *NotificationWorker) handleMessage(msg *queue.QueueMessage) error {
	if msg.Type != queue.MessageTypeNotificationCreated {
		return nil
	}

	// 检查User是否Online
	userID := msg.UserID
	if userID == 0 {
		return nil
	}

	if !w.wsManager.IsUserOnline(userID) {
		// User不Online，不需要实时推送
		return nil
	}

	// 构建 WebSocket 消息
	wsMessage := ws.WSMessage{
		Type:      ws.MessageTypeNotification,
		To:        userID,
		Content:   msg.Content,
		Timestamp: time.Now().UnixMilli(),
		Data:      msg.Data, // 包含通知元数据
	}

	// 执行推送
	if success := w.wsManager.SendToUser(userID, wsMessage); success {
		logger.Debug("实时通知推送成功", zap.Uint("user_id", userID))
	} else {
		logger.Warn("实时通知推送失败", zap.Uint("user_id", userID))
	}

	return nil
}
