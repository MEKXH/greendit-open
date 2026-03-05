// manager_workers.go 负责启动和管理 ServiceManager 的后台异步工作协程

package services

import (
	"context"

	"greendit-server/internal/infra/logger"
	"greendit-server/internal/ports"
	"greendit-server/internal/workers"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// startWorkers 启动所有后台消息队列消费者工作协程
// 仅在 queueService 可用时生效；每个 worker 在独立 goroutine 中运行
func (m *serviceManager) startWorkers(db *gorm.DB, notificationRepo ports.NotificationRepository) {
	if m.queueService == nil {
		return
	}

	m.launchWorker("karma worker", workers.NewKarmaWorker(db, m.queueService).Start)
	m.launchWorker("community worker", workers.NewCommunityWorker(db, m.queueService).Start)
	m.launchWorker("post worker", workers.NewPostWorker(db, m.queueService).Start)
	m.launchWorker("notification event worker", workers.NewNotificationEventWorker(m.queueService, notificationRepo).Start)

	if m.botService != nil {
		m.launchWorker("bot worker", workers.NewBotWorker(m.queueService, m.botService).Start)
	}
}

// launchWorker 在新的 goroutine 中启动指定名称的 worker，并纳入 workerWg 等待组管理
func (m *serviceManager) launchWorker(name string, startFn func(context.Context) error) {
	m.workerWg.Add(1)
	go func() {
		defer m.workerWg.Done()
		if err := startFn(m.appCtx); err != nil {
			logger.Error("Failed to start "+name, zap.Error(err))
		}
	}()
}
