// Package chat 提供客服聊天服务，基于 AI 生成回复
package chat

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"greendit-server/internal/ai"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/models"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// defaultChatSystemPrompt 是未配置角色人格时的默认系统提示词
const defaultChatSystemPrompt = "你是 Greendit 论坛的客服助手丰川祥子，请友好地回答用户问题。"

// service 是当前模块的服务实现
type service struct {
	provider    ai.Provider
	soul        *ai.Soul
	cfg         *ai.Config
	db          *gorm.DB
	botUsername string
}

// NewService 创建客服聊天服务
func NewService(provider ai.Provider, soul *ai.Soul, cfg *ai.Config, db *gorm.DB, botUsername string) Service {
	if cfg == nil {
		cfg = &ai.Config{}
	}
	return &service{provider: provider, soul: soul, cfg: cfg, db: db, botUsername: botUsername}
}

// EnsureBotUser 确保机器人用户
func (s *service) EnsureBotUser(ctx context.Context) error {
	if s.db == nil {
		return errors.New("数据库未初始化")
	}
	if strings.TrimSpace(s.botUsername) == "" {
		return errors.New("客服 bot 用户名不能为空")
	}
	if s.provider == nil {
		return errors.New("AI provider 未初始化")
	}

	var user models.User
	err := s.db.WithContext(ctx).Where("username = ? AND is_bot = true", s.botUsername).First(&user).Error
	if err == nil {
		logger.Info("客服 Bot 用户已存在", zap.String("username", s.botUsername), zap.Uint("id", user.ID))
		return nil
	}
	if err != gorm.ErrRecordNotFound {
		return fmt.Errorf("查询客服 bot 用户失败: %w", err)
	}

	user = models.User{
		Username:    s.botUsername,
		Email:       fmt.Sprintf("%s@greendit.local", strings.ToLower(s.botUsername)),
		Password:    "",
		IsBot:       true,
		BotProvider: s.provider.Name(),
		SystemRole:  "bot",
		Bio:         "Greendit 客服助手，有问题随时找我聊天~",
	}
	if err := s.db.WithContext(ctx).Create(&user).Error; err != nil {
		return fmt.Errorf("创建客服 bot 用户失败: %w", err)
	}
	logger.Info("客服 Bot 用户创建成功", zap.String("username", user.Username), zap.Uint("id", user.ID))
	return nil
}

// GetBotUser 获取机器人用户
func (s *service) GetBotUser(ctx context.Context) (*models.User, error) {
	if s.db == nil {
		return nil, errors.New("数据库未初始化")
	}
	if strings.TrimSpace(s.botUsername) == "" {
		return nil, errors.New("客服 bot 用户名不能为空")
	}

	var user models.User
	if err := s.db.WithContext(ctx).Where("username = ? AND is_bot = true", s.botUsername).First(&user).Error; err != nil {
		return nil, fmt.Errorf("获取客服 bot 用户失败: %w", err)
	}
	return &user, nil
}

// Reply 基于历史上下文生成客服回复
func (s *service) Reply(ctx context.Context, userID uint, message string, history []HistoryMessage) (string, error) {
	if s.provider == nil {
		return "", errors.New("AI provider 未初始化")
	}

	msgs := buildChatMessages(s.systemPrompt(), history, message)

	resp, err := s.provider.Chat(ctx, &ai.ChatRequest{
		Messages:  msgs,
		MaxTokens: s.maxTokens(),
	})
	if err != nil {
		logger.Error("客服 AI 回复失败", zap.Uint("user_id", userID), zap.Error(err))
		return "", fmt.Errorf("AI 回复生成失败: %w", err)
	}

	logger.Info("客服 AI 回复成功",
		zap.Uint("user_id", userID),
		zap.Int("tokens", resp.TokensUsed),
		zap.Int("ms", resp.ProcessTimeMs),
	)

	return resp.Content, nil
}

// systemPrompt 返回最终生效的系统提示词（优先使用 Soul 配置）
func (s *service) systemPrompt() string {
	if s != nil && s.soul != nil {
		if prompt := strings.TrimSpace(s.soul.Prompt()); prompt != "" {
			return prompt
		}
	}
	return defaultChatSystemPrompt
}

// maxTokens 返回当前请求使用的最大输出 token 数
func (s *service) maxTokens() int {
	if s != nil && s.cfg != nil && s.cfg.MaxTokens > 0 {
		return s.cfg.MaxTokens
	}
	return 0
}

// buildChatMessages 构建聊天消息
func buildChatMessages(systemPrompt string, history []HistoryMessage, message string) []ai.ChatMessage {
	msgs := make([]ai.ChatMessage, 0, len(history)+2)
	msgs = append(msgs, ai.ChatMessage{
		Role:    "system",
		Content: strings.TrimSpace(systemPrompt),
	})

	for _, h := range history {
		content := strings.TrimSpace(h.Content)
		if content == "" {
			continue
		}
		msgs = append(msgs, ai.ChatMessage{
			Role:    normalizeHistoryRole(h.Role),
			Content: content,
		})
	}

	msgs = append(msgs, ai.ChatMessage{
		Role:    "user",
		Content: strings.TrimSpace(message),
	})

	return msgs
}

// normalizeHistoryRole 规范化历史消息角色，非法值降级为 user
func normalizeHistoryRole(role string) string {
	switch strings.ToLower(strings.TrimSpace(role)) {
	case "assistant":
		return "assistant"
	default:
		return "user"
	}
}
