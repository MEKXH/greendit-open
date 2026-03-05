package bot

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"greendit-server/internal/ai"
	"greendit-server/internal/asyncx"
	"greendit-server/internal/infra/config"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/models"
	"greendit-server/internal/ports"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// mentionRegex 用于从评论文本中提取 @用户名 提及
var mentionRegex = regexp.MustCompile(`@(\w+)`)

// service 是当前模块的服务实现
type service struct {
	db               *gorm.DB
	aiProvider       ai.Provider
	cfg              *config.BotConfig
	notificationRepo ports.NotificationRepository
}

// NewService 创建 Bot Service
func NewService(db *gorm.DB, aiProvider ai.Provider, cfg *config.BotConfig, notificationRepo ports.NotificationRepository) Service {
	return &service{
		db:               db,
		aiProvider:       aiProvider,
		cfg:              cfg,
		notificationRepo: notificationRepo,
	}
}

// EnsureBotUser 确保 Bot 账号存在且可用于回复流程
func (s *service) EnsureBotUser(ctx context.Context) error {
	var user models.User
	err := s.db.WithContext(ctx).Where("username = ? AND is_bot = true", s.cfg.BotUsername).First(&user).Error
	if err == nil {
		logger.Info("Bot 用户已存在", zap.String("username", s.cfg.BotUsername), zap.Uint("id", user.ID))
		return nil
	}
	if err != gorm.ErrRecordNotFound {
		return fmt.Errorf("查询 bot 用户失败: %w", err)
	}

	// 创建 bot 用户
	user = models.User{
		Username:    s.cfg.BotUsername,
		Email:       fmt.Sprintf("%s@greendit.local", strings.ToLower(s.cfg.BotUsername)),
		Password:    "", // bot 无需密码
		IsBot:       true,
		BotProvider: s.cfg.Provider,
		SystemRole:  "bot",
		Bio:         "Greendit AI 助手，在评论中 @" + s.cfg.BotUsername + " 即可与我互动。",
	}

	if err := s.db.WithContext(ctx).Create(&user).Error; err != nil {
		return fmt.Errorf("创建 bot 用户失败: %w", err)
	}
	logger.Info("Bot 用户创建成功", zap.String("username", user.Username), zap.Uint("id", user.ID))
	return nil
}

// GetBotUser 获取当前配置对应的 Bot 账号
func (s *service) GetBotUser(ctx context.Context) (*models.User, error) {
	var user models.User
	if err := s.db.WithContext(ctx).Where("username = ? AND is_bot = true", s.cfg.BotUsername).First(&user).Error; err != nil {
		return nil, fmt.Errorf("获取 bot 用户失败: %w", err)
	}
	return &user, nil
}

// ProcessMention 处理评论中的 @Bot 提及并生成回复
func (s *service) ProcessMention(ctx context.Context, commentID uint) error {
	startTime := time.Now()

	// 1. 加载触发评论
	var comment models.Comment
	if err := s.db.WithContext(ctx).Preload("User").First(&comment, commentID).Error; err != nil {
		return fmt.Errorf("加载评论失败(id=%d): %w", commentID, err)
	}

	// 2. 提取 @mention 并验证是否包含 bot
	mentions := mentionRegex.FindAllStringSubmatch(comment.Content, -1)
	botMentioned := false
	for _, m := range mentions {
		if len(m) > 1 && strings.EqualFold(m[1], s.cfg.BotUsername) {
			botMentioned = true
			break
		}
	}
	if !botMentioned {
		return nil
	}

	// 3. 防循环检查
	if comment.User != nil && comment.User.IsBot {
		logger.Debug("跳过: 评论作者是 bot", zap.Uint("comment_id", commentID))
		return nil
	}
	if comment.IsBotReply {
		logger.Debug("跳过: 评论已标记为 bot 回复", zap.Uint("comment_id", commentID))
		return nil
	}

	// 检查是否已有 bot 回复
	var existingCount int64
	s.db.WithContext(ctx).Model(&models.Comment{}).
		Where("trigger_comment_id = ? AND is_bot_reply = true AND deleted_at IS NULL", commentID).
		Count(&existingCount)
	if existingCount > 0 {
		logger.Debug("跳过: 该评论已有 bot 回复", zap.Uint("comment_id", commentID))
		return nil
	}

	// 4. 获取 bot 用户
	botUser, err := s.GetBotUser(ctx)
	if err != nil {
		return err
	}

	// 5. 创建 BotInteraction 记录
	interaction := &models.BotInteraction{
		BotUserID:        botUser.ID,
		TriggerUserID:    comment.UserID,
		PostID:           comment.PostID,
		TriggerCommentID: commentID,
		AIProvider:       s.aiProvider.Name(),
		AIModel:          s.aiProvider.Model(),
		Status:           "processing",
	}
	if err := s.db.WithContext(ctx).Create(interaction).Error; err != nil {
		logger.Error("创建 BotInteraction 记录失败", zap.Error(err))
		// 不阻断流程
	}

	// 6. 构建上下文
	aiReq, err := s.buildAIRequest(ctx, &comment)
	if err != nil {
		s.updateInteractionFailed(ctx, interaction.ID, err, startTime)
		return fmt.Errorf("构建 AI 请求上下文失败: %w", err)
	}

	// 7. 调用 AI Provider
	resp, err := s.aiProvider.GenerateReply(ctx, aiReq)
	if err != nil {
		s.updateInteractionFailed(ctx, interaction.ID, err, startTime)
		return fmt.Errorf("AI 生成回复失败: %w", err)
	}

	// 8. 创建 bot 回复评论
	botComment := &models.Comment{
		Content:          resp.Content,
		UserID:           botUser.ID,
		PostID:           comment.PostID,
		ParentID:         &commentID,
		IsBotReply:       true,
		TriggerCommentID: &commentID,
		AIProvider:       resp.Model,
		AIModel:          resp.Model,
		AITokensUsed:     resp.TokensUsed,
	}

	// 使用事务创建评论并更新计数
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(botComment).Error; err != nil {
			return fmt.Errorf("创建 bot 回复失败: %w", err)
		}
		// 更新Post评论计数
		now := time.Now()
		if err := tx.Model(&models.Post{}).Where("id = ?", comment.PostID).Updates(map[string]interface{}{
			"comment_count":   gorm.Expr("comment_count + 1"),
			"last_comment_at": &now,
		}).Error; err != nil {
			return fmt.Errorf("更新帖子评论计数失败: %w", err)
		}
		// 更新父评论子评论计数
		if err := tx.Model(&models.Comment{}).Where("id = ?", commentID).
			Update("children_count", gorm.Expr("children_count + 1")).Error; err != nil {
			return fmt.Errorf("更新父评论子评论计数失败: %w", err)
		}
		return nil
	})
	if err != nil {
		s.updateInteractionFailed(ctx, interaction.ID, err, startTime)
		return err
	}

	// 9. 更新 BotInteraction 状态
	processingMs := int(time.Since(startTime).Milliseconds())
	s.db.WithContext(ctx).Model(&models.BotInteraction{}).Where("id = ?", interaction.ID).Updates(map[string]interface{}{
		"status":             "completed",
		"bot_reply_id":       botComment.ID,
		"tokens_used":        resp.TokensUsed,
		"processing_time_ms": processingMs,
	})

	// 10. 通知触发用户
	s.notifyTriggerUser(ctx, botUser.ID, comment.UserID, botComment, &comment)

	logger.Info("Bot 回复创建成功",
		zap.Uint("comment_id", commentID),
		zap.Uint("reply_id", botComment.ID),
		zap.Int("tokens", resp.TokensUsed),
		zap.Int("ms", processingMs),
	)

	return nil
}

// buildAIRequest 构建 AI 请求上下文
func (s *service) buildAIRequest(ctx context.Context, comment *models.Comment) (*ai.GenerateRequest, error) {
	// 查询PostTitle和Content
	var post models.Post
	if err := s.db.WithContext(ctx).Preload("ContentBlocks", func(db *gorm.DB) *gorm.DB {
		return db.Order("\"order\" ASC")
	}).First(&post, comment.PostID).Error; err != nil {
		return nil, fmt.Errorf("查询帖子失败: %w", err)
	}

	// 拼接PostContent（只取文字块）
	var postContent strings.Builder
	for _, block := range post.ContentBlocks {
		if block.Type == models.BlockTypeText && block.Content != "" {
			postContent.WriteString(block.Content)
			postContent.WriteString("\n")
		}
	}
	content := postContent.String()
	if len(content) > 2000 {
		content = content[:2000] + "..."
	}

	// 回溯评论链（最多 10 层）
	chain := s.buildCommentChain(ctx, comment, 10)

	triggerUser := "Unknown"
	if comment.User != nil {
		triggerUser = comment.User.Username
	}

	return &ai.GenerateRequest{
		SystemPrompt:   s.cfg.SystemPrompt,
		PostTitle:      post.Title,
		PostContent:    content,
		CommentChain:   chain,
		TriggerComment: comment.Content,
		TriggerUser:    triggerUser,
		BotName:        s.cfg.BotUsername,
		MaxTokens:      s.cfg.MaxTokens,
	}, nil
}

// buildCommentChain 向上回溯评论链
func (s *service) buildCommentChain(ctx context.Context, comment *models.Comment, maxDepth int) []ai.CommentContext {
	var chain []ai.CommentContext
	currentID := comment.ParentID

	for i := 0; i < maxDepth && currentID != nil; i++ {
		var parent models.Comment
		if err := s.db.WithContext(ctx).Preload("User").First(&parent, *currentID).Error; err != nil {
			break
		}
		username := "Unknown"
		isBot := false
		if parent.User != nil {
			username = parent.User.Username
			isBot = parent.User.IsBot
		}
		chain = append([]ai.CommentContext{{
			Username: username,
			Content:  parent.Content,
			IsBot:    isBot,
		}}, chain...)
		currentID = parent.ParentID
	}

	return chain
}

// notifyTriggerUser 通知触发用户有 bot 回复
func (s *service) notifyTriggerUser(ctx context.Context, botUserID, triggerUserID uint, botComment, triggerComment *models.Comment) {
	if s.notificationRepo == nil || triggerUserID == botUserID {
		return
	}
	go func() {
		asyncCtx, cancel := asyncx.DeriveTaskContext(ctx, 5*time.Second)
		defer cancel()

		// 查PostTitle
		var post models.Post
		if err := s.db.WithContext(asyncCtx).Select("title").First(&post, botComment.PostID).Error; err != nil {
			return
		}
		if err := s.notificationRepo.CreateCommentNotificationSync(
			asyncCtx,
			botUserID,
			triggerUserID,
			botComment.ID,
			botComment.PostID,
			botComment.ParentID,
			botComment.Content,
			post.Title,
			"comment_reply",
		); err != nil {
			logger.Error("发送 bot 回复通知失败", zap.Error(err))
		}
	}()
}

// updateInteractionFailed 更新交互记录为失败状态
func (s *service) updateInteractionFailed(ctx context.Context, interactionID uint, origErr error, startTime time.Time) {
	if interactionID == 0 {
		return
	}
	processingMs := int(time.Since(startTime).Milliseconds())
	errMsg := origErr.Error()
	if len(errMsg) > 500 {
		errMsg = errMsg[:500]
	}
	s.db.WithContext(ctx).Model(&models.BotInteraction{}).Where("id = ?", interactionID).Updates(map[string]interface{}{
		"status":             "failed",
		"error_message":      errMsg,
		"processing_time_ms": processingMs,
	})
}
