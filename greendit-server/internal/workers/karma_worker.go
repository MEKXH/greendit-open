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

// KarmaWorker 异步聚合处理用户 Karma 变更
type KarmaWorker struct {
	db           *gorm.DB
	queueService queue.QueueService
	buffer       map[uint]int64
	mu           sync.Mutex
	interval     time.Duration
}

// NewKarmaWorker 创建新的 KarmaWorker 实例
func NewKarmaWorker(db *gorm.DB, queueService queue.QueueService) *KarmaWorker {
	return &KarmaWorker{
		db:           db,
		queueService: queueService,
		buffer:       make(map[uint]int64),
		interval:     5 * time.Second, // 5秒聚合窗口
	}
}

// Start 启动 Worker
func (w *KarmaWorker) Start(ctx context.Context) error {
	if w.queueService == nil {
		return nil
	}

	// 监听专门的 karma 变更队列
	err := w.queueService.ConsumeMessages("user.karma", w.handleMessage)
	if err != nil {
		return err
	}

	// 启动定期刷新缓冲区的协程
	w.runFlusher(ctx)

	return nil
}

// handleMessage 处理队列中的消息
func (w *KarmaWorker) handleMessage(msg *queue.QueueMessage) error {
	// 从Message中提取 user_id 和 delta
	// 注意：JSON 解析后的数字默认为 float64
	userIDRaw, ok1 := msg.Data["user_id"]
	deltaRaw, ok2 := msg.Data["delta"]

	if !ok1 || !ok2 {
		logger.Warn("无效的 Karma 变更消息格式", zap.Any("data", msg.Data))
		return nil
	}

	var userID uint
	var delta int64

	switch v := userIDRaw.(type) {
	case float64:
		userID = uint(v)
	case uint:
		userID = v
	case int:
		userID = uint(v)
	}

	switch v := deltaRaw.(type) {
	case float64:
		delta = int64(v)
	case int64:
		delta = v
	case int:
		delta = int64(v)
	}

	if userID == 0 {
		return nil
	}

	w.mu.Lock()
	w.buffer[userID] += delta
	w.mu.Unlock()

	return nil
}

// runFlusher 定期刷新缓冲区
func (w *KarmaWorker) runFlusher(ctx context.Context) {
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

// flush 将缓冲区中的数据批量写入数据库
func (w *KarmaWorker) flush() {
	w.mu.Lock()
	if len(w.buffer) == 0 {
		w.mu.Unlock()
		return
	}
	// 复制缓冲区并重置
	updates := w.buffer
	w.buffer = make(map[uint]int64)
	w.mu.Unlock()

	// 批量更新数据库
	// 优化：可以使用一条复杂的 SQL (CASE WHEN) 进行批量更新，
	// 这里先采用简单的循环，因为是在后台协程且带事务，压力较小
	err := w.db.Transaction(func(tx *gorm.DB) error {
		for userID, totalDelta := range updates {
			if totalDelta == 0 {
				continue
			}
			if err := tx.Model(&models.User{}).Where("id = ?", userID).UpdateColumn("karma", gorm.Expr("karma + ?", totalDelta)).Error; err != nil {
				return err
			}
		}
		return nil
	})

	if err != nil {
		logger.Error("批量刷新 Karma 变更失败，恢复到 buffer", zap.Error(err))
		w.mu.Lock()
		for userID, delta := range updates {
			w.buffer[userID] += delta
		}
		w.mu.Unlock()
	} else {
		logger.Debug("批量刷新 Karma 变更成功", zap.Int("user_count", len(updates)))
	}
}
