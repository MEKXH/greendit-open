// Package workers 提供后台异步任务处理器，消费消息队列中的事件并执行相应的业务逻辑
package workers

import (
	"context"
	"log"

	appbot "greendit-server/internal/app/bot"
	"greendit-server/internal/infra/queue"
)

// BotWorker 处理 system.bot_mentions 队列消息
type BotWorker struct {
	queueService queue.QueueService
	botService   appbot.Service
}

// NewBotWorker 创建 Bot Worker
func NewBotWorker(queueService queue.QueueService, botService appbot.Service) *BotWorker {
	return &BotWorker{
		queueService: queueService,
		botService:   botService,
	}
}

// Start 启动 Worker
func (w *BotWorker) Start(ctx context.Context) error {
	if w.queueService == nil || w.botService == nil {
		return nil
	}

	if err := w.queueService.ConsumeMessages("system.bot_mentions", w.handleMessage); err != nil {
		return err
	}

	<-ctx.Done()
	return nil
}

// handleMessage 处理单条 Bot 提及消息，解析 comment_id 并调用 BotService 生成回复
func (w *BotWorker) handleMessage(msg *queue.QueueMessage) error {
	if msg.Type != queue.MessageTypeBotMention {
		return nil
	}

	commentID, ok := toUint(msg.Data["comment_id"])
	if !ok {
		log.Printf("错误：bot_mention 消息缺少 comment_id")
		return nil
	}

	log.Printf("处理 Bot 提及: comment_id=%d", commentID)

	if err := w.botService.ProcessMention(context.Background(), commentID); err != nil {
		log.Printf("Bot 处理提及失败: comment_id=%d, err=%v", commentID, err)
		return err
	}

	return nil
}
