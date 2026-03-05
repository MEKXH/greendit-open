// Package workers 提供后台异步任务处理器，消费消息队列中的事件并执行相应的业务逻辑
package workers

import (
	"context"
	"fmt"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/infra/queue"
	"greendit-server/internal/models"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// PostWorker 处理帖子删除后的级联清理
type PostWorker struct {
	db           *gorm.DB
	queueService queue.QueueService
}

// NewPostWorker 创建新的 PostWorker 实例
func NewPostWorker(db *gorm.DB, queueService queue.QueueService) *PostWorker {
	return &PostWorker{
		db:           db,
		queueService: queueService,
	}
}

// Start 启动 Worker
func (w *PostWorker) Start(ctx context.Context) error {
	if w.queueService == nil {
		return nil
	}

	err := w.queueService.ConsumeMessages("post.cleanup", w.handleMessage)
	if err != nil {
		return err
	}

	logger.Info("Post worker 启动成功")
	<-ctx.Done()
	return nil
}

// handleMessage 处理帖子删除消息，解析 post_id 并触发级联清理
func (w *PostWorker) handleMessage(msg *queue.QueueMessage) error {
	if msg.Type != queue.MessageTypePostDeleted {
		return nil
	}

	postIDRaw, ok := msg.Data["post_id"]
	if !ok {
		return nil
	}

	var postID uint
	switch v := postIDRaw.(type) {
	case float64:
		postID = uint(v)
	case uint:
		postID = v
	}

	if postID == 0 {
		return nil
	}

	return w.cleanupPostData(postID)
}

// cleanupPostData 执行帖子关联数据的级联清理，包括软删除评论、删除投票和内容块
// 该方法具有幂等性，重复调用不会产生副作用
func (w *PostWorker) cleanupPostData(postID uint) error {
	// 幂等性检查：如果关联数据已经清理过，则跳过
	var commentCount int64
	w.db.Model(&models.Comment{}).Where("post_id = ?", postID).Count(&commentCount)
	var voteCount int64
	w.db.Model(&models.Vote{}).Where("post_id = ?", postID).Count(&voteCount)
	var blockCount int64
	w.db.Model(&models.ContentBlock{}).Where("post_id = ?", postID).Count(&blockCount)

	if commentCount == 0 && voteCount == 0 && blockCount == 0 {
		logger.Info("帖子关联数据已清理，跳过", zap.Uint("post_id", postID))
		return nil
	}

	logger.Info("开始异步清理帖子关联数据", zap.Uint("post_id", postID))
	start := time.Now()

	// 1. 软删除关联的评论
	// 注意：异步 worker 中分步执行评论的级联
	err := w.db.Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		// 软删除所有评论
		if err := tx.Model(&models.Comment{}).Where("post_id = ?", postID).Updates(map[string]interface{}{
			"is_deleted": true,
			"deleted_at": &now,
			"content":    "[此评论随帖子一同删除]",
		}).Error; err != nil {
			return err
		}

		// 2. 删除投票记录 (硬删除)
		if err := tx.Where("post_id = ?", postID).Delete(&models.Vote{}).Error; err != nil {
			return err
		}

		// 3. 删除帖子内容块 (一对多关系，需要清理以避免孤儿记录)
		if err := tx.Where("post_id = ?", postID).Delete(&models.ContentBlock{}).Error; err != nil {
			return fmt.Errorf("删除帖子内容块失败: %w", err)
		}

		// 4. 处理通知 (可以标记为已读或删除相关通知)
		// 这里暂不处理Notification清理，依赖 TTL

		return nil
	})

	if err != nil {
		logger.Error("清理帖子关联数据失败", zap.Error(err), zap.Uint("post_id", postID))
		return err
	}

	logger.Info("帖子关联数据清理完成", zap.Uint("post_id", postID), zap.Duration("duration", time.Since(start)))
	return nil
}
