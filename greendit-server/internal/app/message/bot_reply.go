// Package message 提供私信相关的应用层服务与用例实现
// 包含 bot 自动回复功能相关逻辑
package message

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	appchat "greendit-server/internal/app/chat"
	domainmessage "greendit-server/internal/domain/message"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/ports"

	"go.uber.org/zap"
)

// chatHistoryFetchLimit 构建 bot 对话历史时从数据库获取的最大消息条数
const chatHistoryFetchLimit = 30

// getBotReplyMutex 获取指定用户的 bot 回复互斥锁，防止并发回复
func (s *service) getBotReplyMutex(userID uint) *sync.Mutex {
	v, _ := s.botReplyMu.LoadOrStore(userID, &sync.Mutex{})
	return v.(*sync.Mutex)
}

// MaybeReplyAsBot 判断消息接收方是否为 bot，若是则加锁生成 AI 回复并实时推送
func (s *service) MaybeReplyAsBot(ctx context.Context, trigger BotReplyTrigger) error {
	if s.chatService == nil {
		return nil
	}

	botUser, err := s.chatService.GetBotUser(ctx)
	if err != nil {
		return fmt.Errorf("get bot user: %w", err)
	}
	if botUser == nil || botUser.ID != trigger.RecipientID {
		return nil
	}

	mu := s.getBotReplyMutex(trigger.SenderID)
	mu.Lock()
	defer mu.Unlock()

	history := s.buildChatHistory(ctx, trigger.SenderID, botUser.ID, trigger.TriggerMessageID, trigger.TriggerMessageTime)

	reply, err := s.chatService.Reply(ctx, trigger.SenderID, trigger.UserContent, history)
	if err != nil {
		return fmt.Errorf("chat reply: %w", err)
	}

	botMsg, err := s.SendRealtimeMessage(ctx, botUser.ID, trigger.SenderID, reply, "Re: 客服对话")
	if err != nil {
		return fmt.Errorf("send bot reply message: %w", err)
	}

	isOnline := false
	if s.pushProvider != nil {
		isOnline = s.pushProvider.IsUserOnlineWithContext(ctx, trigger.SenderID)
	}

	pushData := map[string]interface{}{
		"message_type": "text",
		"subject":      "Re: 客服对话",
		"message_id":   botMsg.ID,
		"sender_name":  botUser.Username,
		"is_bot_reply": true,
		"is_delivered": isOnline,
	}
	if trigger.ConversationID != 0 {
		pushData["conversation_id"] = trigger.ConversationID
	}

	delivered := false
	if s.pushProvider != nil {
		delivered = s.pushProvider.SendToUserWithContext(ctx, trigger.SenderID, ports.PushMessage{
			Type:      "chat",
			From:      botUser.ID,
			To:        trigger.SenderID,
			MessageID: botMsg.ID,
			Content:   reply,
			Timestamp: time.Now().UnixMilli(),
			Data:      pushData,
		})
	}
	if !delivered {
		logger.Warn("bot reply websocket delivery failed",
			zap.Uint("sender_id", trigger.SenderID),
			zap.Uint("bot_msg_id", botMsg.ID),
		)
	}

	logger.Info("客服 bot 回复已发送",
		zap.Uint("sender_id", trigger.SenderID),
		zap.Uint("bot_msg_id", botMsg.ID),
	)

	return nil
}

// buildChatHistory 从对话记录中构建用于 AI 上下文的历史消息列表
func (s *service) buildChatHistory(ctx context.Context, userID, botUserID uint, triggerMessageID uint, triggerMessageTime time.Time) []appchat.HistoryMessage {
	msgs, _, err := s.GetConversation(ctx, userID, botUserID, 1, chatHistoryFetchLimit)
	if err != nil {
		return nil
	}
	return buildHistoryFromMessages(msgs, botUserID, triggerMessageID, triggerMessageTime)
}

// buildHistoryFromMessages 将对话消息列表转换为 AI 历史格式，排除触发消息本身及其之后的消息
func buildHistoryFromMessages(msgs []domainmessage.MessageWithMinimalUser, botUserID, triggerMessageID uint, triggerMessageTime time.Time) []appchat.HistoryMessage {
	if len(msgs) == 0 {
		return nil
	}

	history := make([]appchat.HistoryMessage, 0, len(msgs))
	for i := len(msgs) - 1; i >= 0; i-- {
		m := msgs[i]

		if triggerMessageID != 0 && m.ID == triggerMessageID {
			continue
		}
		if !triggerMessageTime.IsZero() {
			if m.CreatedAt.After(triggerMessageTime) {
				continue
			}
			if triggerMessageID != 0 && m.CreatedAt.Equal(triggerMessageTime) && m.ID > triggerMessageID {
				continue
			}
		}

		content := strings.TrimSpace(m.Content)
		if content == "" {
			continue
		}

		role, ok := inferHistoryRole(m, botUserID)
		if !ok {
			continue
		}

		history = append(history, appchat.HistoryMessage{
			Role:    role,
			Content: content,
		})
	}

	if len(history) == 0 {
		return nil
	}
	return history
}

// inferHistoryRole 根据消息发送方/接收方推断在 AI 上下文中的角色（user/assistant）
func inferHistoryRole(m domainmessage.MessageWithMinimalUser, botUserID uint) (string, bool) {
	if m.SenderID != 0 {
		if m.SenderID == botUserID {
			return "assistant", true
		}
		return "user", true
	}
	if m.RecipientID != 0 {
		if m.RecipientID == botUserID {
			return "user", true
		}
		return "assistant", true
	}
	if m.Sender != nil {
		if m.Sender.ID == botUserID {
			return "assistant", true
		}
		return "user", true
	}
	if m.Recipient != nil {
		if m.Recipient.ID == botUserID {
			return "user", true
		}
		return "assistant", true
	}
	return "", false
}
