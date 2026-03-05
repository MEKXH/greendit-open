// Package workers 提供后台异步任务处理器，消费消息队列中的事件并执行相应的业务逻辑
package workers

import (
	"context"
	"log"

	"greendit-server/internal/infra/queue"
	"greendit-server/internal/ports"
)

// NotificationEventWorker 处理 system.notifications 领域事件
type NotificationEventWorker struct {
	queueService     queue.QueueService
	notificationRepo ports.NotificationRepository
}

// NewNotificationEventWorker 创建通知事件 Worker
func NewNotificationEventWorker(queueService queue.QueueService, notificationRepo ports.NotificationRepository) *NotificationEventWorker {
	return &NotificationEventWorker{
		queueService:     queueService,
		notificationRepo: notificationRepo,
	}
}

// Start 启动 Worker
func (w *NotificationEventWorker) Start(ctx context.Context) error {
	if w.queueService == nil || w.notificationRepo == nil {
		return nil
	}

	if err := w.queueService.ConsumeMessages("system.notifications", w.handleMessage); err != nil {
		return err
	}

	<-ctx.Done()
	return nil
}

// handleMessage 处理通知领域事件，根据消息版本和类型分发到对应的处理方法
func (w *NotificationEventWorker) handleMessage(msg *queue.QueueMessage) error {
	log.Printf("处理通知事件: 用户%d, 类型:%s, 版本:%d", msg.UserID, msg.Type, msg.Version)

	switch {
	case msg.Version == 0:
		log.Printf("警告：收到旧版本消息 (v0)，尝试兼容处理")
	case msg.Version == 1:
		// 当前支持版本
	case msg.Version > 1:
		log.Printf("错误：收到未知版本消息 (%d)，当前仅支持 v1", msg.Version)
		return nil
	}

	if msg.UserID == 0 {
		log.Printf("错误：消息缺少目标用户ID")
		return nil
	}

	switch msg.Type {
	case queue.MessageTypePostVoted, queue.MessageTypeCommentVoted:
		return w.handleVoteNotification(msg)
	case queue.MessageTypeCommentAdded:
		return w.handleCommentNotification(msg)
	default:
		log.Printf("未知通知事件类型: %s", msg.Type)
		return nil
	}
}

// handleVoteNotification 处理投票类通知事件，提取投票信息并创建通知记录
func (w *NotificationEventWorker) handleVoteNotification(msg *queue.QueueMessage) error {
	data := msg.Data
	if data == nil {
		log.Printf("错误：投票通知消息数据为空")
		return nil
	}

	voterID, ok := toUint(data["voter_id"])
	if !ok {
		log.Printf("错误：投票通知缺少 voter_id")
		return nil
	}

	postID, hasPostID := toUint(data["post_id"])
	commentID, hasCommentID := toUint(data["comment_id"])
	if !hasPostID && !hasCommentID {
		log.Printf("错误：投票通知缺少 post_id 或 comment_id")
		return nil
	}

	isUpvote, _ := data["is_upvote"].(bool)
	postTitle, _ := data["post_title"].(string)

	return w.notificationRepo.CreateVoteNotificationSync(
		context.Background(),
		voterID,
		msg.UserID,
		postID,
		commentID,
		isUpvote,
		postTitle,
	)
}

// handleCommentNotification 处理评论类通知事件，提取评论信息并创建通知记录
func (w *NotificationEventWorker) handleCommentNotification(msg *queue.QueueMessage) error {
	data := msg.Data
	if data == nil {
		log.Printf("错误：评论通知消息数据为空")
		return nil
	}

	commentID, ok := toUint(data["comment_id"])
	if !ok {
		log.Printf("错误：评论通知缺少 comment_id")
		return nil
	}
	postID, ok := toUint(data["post_id"])
	if !ok {
		log.Printf("错误：评论通知缺少 post_id")
		return nil
	}
	commenterID, ok := toUint(data["commenter_id"])
	if !ok {
		log.Printf("错误：评论通知缺少 commenter_id")
		return nil
	}

	var parentID *uint
	if pid, ok := toUint(data["parent_id"]); ok {
		parentID = &pid
	}
	content, _ := data["content"].(string)
	postTitle, _ := data["post_title"].(string)
	notificationType, _ := data["notification_type"].(string)

	return w.notificationRepo.CreateCommentNotificationSync(
		context.Background(),
		commenterID,
		msg.UserID,
		commentID,
		postID,
		parentID,
		content,
		postTitle,
		notificationType,
	)
}

// toUint 将 interface{} 类型的值安全转换为 uint
// 支持 float64、float32、int、int64、uint、uint64 等数值类型
func toUint(v interface{}) (uint, bool) {
	switch n := v.(type) {
	case float64:
		return uint(n), true
	case float32:
		return uint(n), true
	case int:
		return uint(n), true
	case int64:
		return uint(n), true
	case uint:
		return n, true
	case uint64:
		return uint(n), true
	default:
		return 0, false
	}
}
