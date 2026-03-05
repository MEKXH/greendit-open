// Package workers 提供后台异步任务处理器，消费消息队列中的事件并执行相应的业务逻辑
package workers

import (
	"context"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/infra/queue"
	"greendit-server/internal/models"
	"sync"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// CommunityStats 社区统计信息的聚合增量，用于在缓冲区中累积变更后批量写入数据库
type CommunityStats struct {
	// PostCountDelta 帖子数量变化增量
	PostCountDelta int64
	// SubscribersDelta 订阅者数量变化增量
	SubscribersDelta int64
}

// CommunityWorker 异步聚合处理社区统计信息变更
type CommunityWorker struct {
	db           *gorm.DB
	queueService queue.QueueService
	buffer       map[uint]*CommunityStats
	mu           sync.Mutex
	interval     time.Duration
}

// NewCommunityWorker 创建新的 CommunityWorker 实例
func NewCommunityWorker(db *gorm.DB, queueService queue.QueueService) *CommunityWorker {
	return &CommunityWorker{
		db:           db,
		queueService: queueService,
		buffer:       make(map[uint]*CommunityStats),
		interval:     5 * time.Second, // 5秒聚合窗口
	}
}

// Start 启动 Worker
func (w *CommunityWorker) Start(ctx context.Context) error {
	if w.queueService == nil {
		return nil
	}

	err := w.queueService.ConsumeMessages("community.stats", w.handleMessage)
	if err != nil {
		return err
	}

	w.runFlusher(ctx)

	return nil
}

// handleMessage 处理社区统计变更消息，将增量数据累积到缓冲区
func (w *CommunityWorker) handleMessage(msg *queue.QueueMessage) error {
	communityIDRaw, ok1 := msg.Data["community_id"]

	if !ok1 {
		logger.Warn("无效的社区统计变更消息格式", zap.Any("data", msg.Data))
		return nil
	}

	var communityID uint
	switch v := communityIDRaw.(type) {
	case float64:
		communityID = uint(v)
	case uint:
		communityID = v
	}

	if communityID == 0 {
		return nil
	}

	w.mu.Lock()
	stats, exists := w.buffer[communityID]
	if !exists {
		stats = &CommunityStats{}
		w.buffer[communityID] = stats
	}

	if delta, ok := msg.Data["post_count_delta"].(float64); ok {
		stats.PostCountDelta += int64(delta)
	}
	if delta, ok := msg.Data["subscribers_delta"].(float64); ok {
		stats.SubscribersDelta += int64(delta)
	}
	w.mu.Unlock()

	return nil
}

// runFlusher 启动定期刷新协程，按固定时间间隔将缓冲区中的聚合数据写入数据库
// 当 ctx 取消时会执行最后一次刷新以确保数据不丢失
func (w *CommunityWorker) runFlusher(ctx context.Context) {
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			w.flush()
			return
		case <-ticker.C:
			w.flush()
		}
	}
}

// flush 将缓冲区中的社区统计增量批量写入数据库
// 写入失败时会将数据恢复到缓冲区，等待下次重试
func (w *CommunityWorker) flush() {
	w.mu.Lock()
	if len(w.buffer) == 0 {
		w.mu.Unlock()
		return
	}
	updates := w.buffer
	w.buffer = make(map[uint]*CommunityStats)
	w.mu.Unlock()

	err := w.db.Transaction(func(tx *gorm.DB) error {
		for communityID, stats := range updates {
			updateFields := make(map[string]interface{})
			if stats.PostCountDelta != 0 {
				updateFields["post_count"] = gorm.Expr("post_count + ?", stats.PostCountDelta)
			}
			if stats.SubscribersDelta != 0 {
				updateFields["subscribers"] = gorm.Expr("subscribers + ?", stats.SubscribersDelta)
			}

			if len(updateFields) > 0 {
				if err := tx.Model(&models.Community{}).Where("id = ?", communityID).Updates(updateFields).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})

	if err != nil {
		logger.Error("批量刷新社区统计失败，恢复到 buffer", zap.Error(err))
		w.mu.Lock()
		for communityID, stats := range updates {
			buffered, exists := w.buffer[communityID]
			if !exists {
				w.buffer[communityID] = stats
			} else {
				buffered.PostCountDelta += stats.PostCountDelta
				buffered.SubscribersDelta += stats.SubscribersDelta
			}
		}
		w.mu.Unlock()
	} else {
		logger.Debug("批量刷新社区统计成功", zap.Int("community_count", len(updates)))
	}
}
