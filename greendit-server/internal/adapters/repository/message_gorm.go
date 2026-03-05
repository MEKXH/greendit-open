// Package repository 消息仓储实现
// 集成WebSocket实时通信、RabbitMQ异步队列和数据库持久化，提供完整的Message功能
package repository

import (
	"context"
	"errors"
	"fmt"
	"greendit-server/internal/asyncx"
	domainmessage "greendit-server/internal/domain/message"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/models"
	"greendit-server/internal/ports"
	"log"
	"strconv"
	"time"

	json "github.com/bytedance/sonic"

	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

const (
	// TTLs for different cache types
	ttlObject = 30 * time.Minute // For individual objects (messages)
	// ttlList 会话消息列表缓存的过期时间
	ttlList = 5 * time.Minute // For lists of IDs like conversation messages
	// ttlUnreadCount 未读计数缓存的过期时间
	ttlUnreadCount = 5 * time.Minute // For user's unread count (Audit: 5min for accuracy)
	// ttlOnlineUser 在线状态缓存的过期时间
	ttlOnlineUser = 15 * time.Minute // For user's online status heartbeat (Audit: 15min)
	// asyncTaskTTL 异步补偿任务的执行超时时间
	asyncTaskTTL = 5 * time.Second
)

// messageSelectFields defines the fields to select for message queries to avoid over-fetching
// Optimization: Explicitly select fields to prevent SELECT * and over-fetching unused columns (like deleted_at or future large columns)
const messageSelectFields = "id, subject, content, sender_id, recipient_id, is_read, read_at, is_delivered, delivered_at, is_revoked, revoked_at, revoked_by, revoke_reason, created_at, updated_at"

// messageRepository 消息仓储的具体实现
type messageRepository struct {
	pushProvider     ports.RealtimePushProvider
	db               *gorm.DB
	cache            cache.CacheService
	keyBuilder       *cache.CacheKeyBuilder
	validatorService MessageValidator

	rateLimitEnabled             bool
	rateLimitFailureState        rateLimitFailureState
	maxMessagesPerMinute         int
	rateLimitFailOpenWindow      time.Duration
	rateLimitFailOpenThreshold   int
	rateLimitFailOpenWarnEveryN  int
	rateLimitFailCloseErrorHints string
}

// MessageRateLimitOptions 定义消息发送限流配置
type MessageRateLimitOptions struct {
	Enabled              bool
	MaxMessagesPerMinute int
	FailOpenWindow       time.Duration
	FailOpenThreshold    int
	FailOpenWarnEveryN   int
	FailCloseErrorHints  string
}

// DefaultMessageRateLimitOptions 返回默认的消息发送限流配置
func DefaultMessageRateLimitOptions() MessageRateLimitOptions {
	return MessageRateLimitOptions{
		Enabled:              true,
		MaxMessagesPerMinute: defaultMessageSendPerMinute,
		FailOpenWindow:       time.Duration(defaultRateLimitFailOpenWindowSeconds) * time.Second,
		FailOpenThreshold:    defaultRateLimitFailOpenThreshold,
		FailOpenWarnEveryN:   defaultRateLimitFailOpenWarnEveryN,
		FailCloseErrorHints:  defaultRateLimitFailCloseErrorHints,
	}
}

// NewMessageRepository 创建新的消息仓储实例
func NewMessageRepository(db *gorm.DB, pushProvider ports.RealtimePushProvider, cacheService cache.CacheService, validatorService MessageValidator, rateLimitOptions MessageRateLimitOptions) ports.MessageRepository {
	if validatorService == nil {
		validatorService = NewMessageValidator()
	}
	if rateLimitOptions.MaxMessagesPerMinute <= 0 {
		rateLimitOptions.MaxMessagesPerMinute = defaultMessageSendPerMinute
	}
	if rateLimitOptions.FailOpenWindow <= 0 {
		rateLimitOptions.FailOpenWindow = time.Duration(defaultRateLimitFailOpenWindowSeconds) * time.Second
	}
	if rateLimitOptions.FailOpenThreshold <= 0 {
		rateLimitOptions.FailOpenThreshold = defaultRateLimitFailOpenThreshold
	}
	if rateLimitOptions.FailOpenWarnEveryN <= 0 {
		rateLimitOptions.FailOpenWarnEveryN = defaultRateLimitFailOpenWarnEveryN
	}
	if rateLimitOptions.FailCloseErrorHints == "" {
		rateLimitOptions.FailCloseErrorHints = defaultRateLimitFailCloseErrorHints
	}

	service := &messageRepository{
		pushProvider:                 pushProvider,
		db:                           db,
		cache:                        cacheService,
		keyBuilder:                   cache.NewCacheKeyBuilder("greendit"),
		validatorService:             validatorService,
		rateLimitEnabled:             rateLimitOptions.Enabled,
		maxMessagesPerMinute:         rateLimitOptions.MaxMessagesPerMinute,
		rateLimitFailOpenWindow:      rateLimitOptions.FailOpenWindow,
		rateLimitFailOpenThreshold:   rateLimitOptions.FailOpenThreshold,
		rateLimitFailOpenWarnEveryN:  rateLimitOptions.FailOpenWarnEveryN,
		rateLimitFailCloseErrorHints: rateLimitOptions.FailCloseErrorHints,
	}

	return service
}

// launchAsyncTask 启动异步任务，用于消息相关的后台处理
func (s *messageRepository) launchAsyncTask(ctx context.Context, taskName string, task func(context.Context) error, fields ...zap.Field) {
	asyncx.Launch(ctx, "message_repository."+taskName, asyncTaskTTL, task, fields...)
}

// =============================================================================
// 核心Message发送与读取
// =============================================================================

// GetUndeliveredMessages 获取未送达的消息
func (s *messageRepository) GetUndeliveredMessages(ctx context.Context, userID uint, limit int) ([]*domainmessage.Message, error) {
	db := s.db.WithContext(ctx)
	var messages []*models.Message
	err := db.Select(messageSelectFields).
		Where("recipient_id = ? AND is_read = false AND is_delivered = false", userID).
		Order("created_at ASC").
		Limit(limit).
		Find(&messages).Error
	if err != nil {
		return nil, err
	}

	result := make([]*domainmessage.Message, len(messages))
	for i, msg := range messages {
		result[i] = toDomainMessage(msg)
	}
	return result, nil
}

// GetConversation 获取对话历史
func (s *messageRepository) GetConversation(ctx context.Context, userID, otherUserID uint, page, limit int) ([]domainmessage.MessageWithMinimalUser, int64, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	if userID > otherUserID {
		userID, otherUserID = otherUserID, userID
	}

	// Optimization: Fetch users upfront to avoid Preload overhead and N+1 queries (GORM Preload uses separate queries)
	var users []models.User
	if err := db.Select("id, username, avatar").Find(&users, []uint{userID, otherUserID}).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to find users: %w", err)
	}
	userMap := make(map[uint]*models.User)
	for i := range users {
		userMap[users[i].ID] = &users[i]
	}

	key := s.keyBuilder.GetMessageConversationKey(userID, otherUserID, page, limit)

	// 1. 尝试从缓存获取消息ID列表
	var cachedData cachedMessageList
	err := s.cache.Get(ctx, key, &cachedData)
	if err == nil {
		// 缓存命中ID列表, 批量获取消息对象
		messages, err := s.getMessagesByIDs(ctx, cachedData.IDs)
		if err == nil {
			// 手动填充发送者/接收者信息
			for i := range messages {
				if sender, ok := userMap[messages[i].SenderID]; ok {
					messages[i].Sender = sender
				}
				if recipient, ok := userMap[messages[i].RecipientID]; ok {
					messages[i].Recipient = recipient
				}
			}
			return toMessagesWithMinimalUser(messages), cachedData.Total, nil
		}
	}

	// 2. 缓存未命中, 从数据库查询
	var messages []models.Message
	var total int64

	offset := (page - 1) * limit
	dbQuery := db.Model(&models.Message{}).
		Where("(sender_id = ? AND recipient_id = ?) OR (sender_id = ? AND recipient_id = ?)", userID, otherUserID, otherUserID, userID)

	if err := dbQuery.Count(&total).Error; err != nil {
		return nil, 0, fmt.Errorf("failed to count messages: %w", err)
	}

	err = dbQuery.
		// Optimization: Select only required fields to avoid over-fetching
		Select(messageSelectFields).
		// Removed Preload("Sender") and Preload("Recipient") as we fetch them upfront manually
		Order("created_at DESC").Offset(offset).Limit(limit).Find(&messages).Error
	if err != nil {
		return nil, 0, fmt.Errorf("failed to find messages: %w", err)
	}

	// 手动填充发送者/接收者信息
	for i := range messages {
		if sender, ok := userMap[messages[i].SenderID]; ok {
			messages[i].Sender = sender
		}
		if recipient, ok := userMap[messages[i].RecipientID]; ok {
			messages[i].Recipient = recipient
		}
	}

	// 3. 同步回填缓存 (优化：改为同步以避免竞态，确保后续请求能命中缓存)
	newIDs := make([]string, len(messages))
	itemsToCache := make(map[string]interface{})
	for i, msg := range messages {
		newIDs[i] = strconv.Itoa(int(msg.ID))
		// Optimize: Batch cache messages to reduce Redis round-trips
		key := s.keyBuilder.Build("message:detail", strconv.Itoa(int(msg.ID)))
		itemsToCache[key] = &messages[i]
	}

	if len(itemsToCache) > 0 {
		if err := s.cache.SetMultiple(ctx, itemsToCache, ttlObject); err != nil {
			log.Printf("Error batch caching messages: %v", err)
		}
	}

	cachedData = cachedMessageList{
		IDs:   newIDs,
		Total: total,
	}
	if err := s.cache.Set(ctx, key, cachedData, ttlList); err != nil {
		log.Printf("Error caching conversation message IDs: %v", err)
	}

	return toMessagesWithMinimalUser(messages), total, nil
}

// GetConversations 获取用户的会话列表
func (s *messageRepository) GetConversations(ctx context.Context, userID uint, page, limit int) ([]domainmessage.ConversationWithMinimalUser, int64, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	var conversations []models.Conversation
	var total int64

	query := db.Model(&models.Conversation{}).
		Where("(user1_id = ? OR user2_id = ?) AND is_active = true", userID, userID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	offset := (page - 1) * limit
	err := query.
		// Optimization: Select specific fields and truncate last_message_内容 to avoid fetching potentially large text
		Select("id, user1_id, user2_id, SUBSTRING(last_message_content, 1, 200) as last_message_content, last_message_time, user1_unread_count, user2_unread_count, is_active, created_at, updated_at").
		Preload("User1", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, username, avatar")
		}).
		Preload("User2", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, username, avatar")
		}).
		Order("last_message_time DESC NULLS LAST, updated_at DESC").
		Offset(offset).Limit(limit).
		Find(&conversations).Error

	if err != nil {
		return nil, 0, err
	}

	// 转换DTO
	resultViews := toConversationsWithMinimalUser(conversations)

	return resultViews, total, nil
}

// MarkAsRead 标记消息为已读
func (s *messageRepository) MarkAsRead(ctx context.Context, messageID uint, userID uint) error {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	var message models.Message
	// 找到需要标记的Message, 确保是发给自己的, 且未读
	err := db.Where("id = ? AND recipient_id = ? AND is_read = false", messageID, userID).First(&message).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil // 消息不存在或已读, 静默处理
		}
		return err
	}

	now := time.Now()
	domainMsg := &domainmessage.Message{IsRead: message.IsRead, ReadAt: message.ReadAt}
	if !domainMsg.MarkAsRead(now) {
		return nil
	}

	// 更新数据库
	result := db.Model(&message).Updates(map[string]interface{}{"is_read": domainMsg.IsRead, "read_at": domainMsg.ReadAt})
	if result.Error != nil {
		return result.Error
	}

	// 更新缓存
	s.launchAsyncTask(ctx, "mark_as_read_cache_update", func(taskCtx context.Context) error {
		// 1. 使被读消息的缓存失效
		s.invalidateMessageCache(taskCtx, messageID)
		// 2. 原子性安全减少未读数 (使用Lua脚本保证原子性和防负数)
		s.decrementUnreadCountSafely(taskCtx, userID)
		return nil
	},
		zap.Uint("message_id", messageID),
		zap.Uint("user_id", userID),
	)

	// 发送Read回执
	if err := s.SendReadReceipt(ctx, messageID, message.SenderID, userID); err != nil {
		log.Printf("Failed to send read receipt for message %d: %v", messageID, err)
	}

	return nil
}

// GetUnreadCount 获取未读消息数
func (s *messageRepository) GetUnreadCount(ctx context.Context, userID uint) (int64, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	key := s.keyBuilder.GetMessageUnreadCountKey(userID)
	var count int64

	// 1. 从缓存获取
	err := s.cache.Get(ctx, key, &count)
	if err == nil {
		return count, nil
	}

	// 2. 缓存未命中, 从数据库查询
	err = db.Model(&models.Message{}).Where("recipient_id = ? AND is_read = false", userID).Count(&count).Error
	if err != nil {
		return 0, err
	}

	// 3. 回填缓存
	s.launchAsyncTask(ctx, "refresh_unread_count_cache", func(taskCtx context.Context) error {
		return s.cache.Set(taskCtx, key, count, ttlUnreadCount)
	},
		zap.Uint("user_id", userID),
	)

	return count, nil
}

// MarkAsDelivered 标记消息为已送达
func (s *messageRepository) MarkAsDelivered(ctx context.Context, messageID uint) error {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	var message models.Message
	if err := db.First(&message, messageID).Error; err != nil {
		return err
	}

	now := time.Now()
	domainMsg := &domainmessage.Message{IsDelivered: message.IsDelivered, DeliveredAt: message.DeliveredAt}
	if !domainMsg.MarkAsDelivered(now) {
		return nil
	}

	return db.Model(&message).Updates(map[string]interface{}{"is_delivered": domainMsg.IsDelivered, "delivered_at": domainMsg.DeliveredAt}).Error
}

// =============================================================================
// 辅助方法
// =============================================================================

// --- 私有缓存辅助方法 ---

// cacheMessage 将单条消息写入缓存，减少重复数据库读取
func (s *messageRepository) cacheMessage(ctx context.Context, msg *models.Message) {
	key := s.keyBuilder.Build("message:detail", strconv.Itoa(int(msg.ID)))
	if err := s.cache.Set(ctx, key, msg, ttlObject); err != nil {
		log.Printf("Error caching message %d: %v", msg.ID, err)
	}
}

// invalidateMessageCache 使单条消息缓存失效
func (s *messageRepository) invalidateMessageCache(ctx context.Context, messageID uint) {
	key := s.keyBuilder.Build("message:detail", strconv.Itoa(int(messageID)))
	if err := s.cache.Delete(ctx, key); err != nil {
		log.Printf("Error invalidating message cache %d: %v", messageID, err)
	}
}

// invalidateConversationMessagesCache 使会话消息列表缓存失效
func (s *messageRepository) invalidateConversationMessagesCache(ctx context.Context, userID1, userID2 uint) {
	if userID1 > userID2 {
		userID1, userID2 = userID2, userID1
	}
	// 策略: 只删除第一页的缓存，因为新消息主要影响第一页
	key := s.keyBuilder.GetMessageConversationKey(userID1, userID2, 1, 20)
	if err := s.cache.Delete(ctx, key); err != nil {
		log.Printf("Error invalidating conversation message cache for page 1: %v", err)
	}
}

// updateConversationSet 更新会话设置
func (s *messageRepository) updateConversationSet(ctx context.Context, userID, partnerID uint, score float64) {
	key := s.keyBuilder.GetMessageConversationsSetKey(userID)
	if err := s.cache.ZAdd(ctx, key, redis.Z{Score: score, Member: partnerID}); err != nil {
		log.Printf("Error updating conversation set for user %d: %v", userID, err)
	}
}

// getMessagesByIDs 按消息 ID 列表批量加载消息
func (s *messageRepository) getMessagesByIDs(ctx context.Context, ids []string) ([]models.Message, error) {
	keys := make([]string, len(ids))
	keyMap := make(map[string]int, len(ids))
	for i, id := range ids {
		keys[i] = s.keyBuilder.Build("message:detail", id)
		keyMap[keys[i]] = i
	}

	results := make([]models.Message, len(ids))
	foundCount := 0

	// 1. 批量从缓存获取
	cached, err := s.cache.GetMultipleRaw(ctx, keys)
	if err == nil {
		for key, data := range cached {
			var msg models.Message
			// GetMultipleRaw returns map[string][]byte, allowing direct unmarshaling
			if err := json.Unmarshal(data, &msg); err != nil {
				log.Printf("Error unmarshaling cached message: %v", err)
				continue
			}
			results[keyMap[key]] = msg
			foundCount++
		}
	}

	if foundCount == len(ids) {
		return results, nil // 全部命中
	}

	// 2. 对未命中的部分，从数据库查询
	var missingIDs []uint
	for i, idStr := range ids {
		if results[i].ID == 0 {
			id, err := strconv.ParseUint(idStr, 10, 64)
			if err != nil {
				log.Printf("Error parsing message ID %s: %v", idStr, err)
				continue
			}
			missingIDs = append(missingIDs, uint(id))
		}
	}

	if len(missingIDs) > 0 {
		var dbMessages []models.Message
		if err := s.db.WithContext(ctx).Find(&dbMessages, missingIDs).Error; err != nil {
			return nil, err
		}

		itemsToCache := make(map[string]interface{})

		for i, msg := range dbMessages {
			key := s.keyBuilder.Build("message:detail", strconv.Itoa(int(msg.ID)))
			if idx, ok := keyMap[key]; ok {
				results[idx] = msg
				// Create explicit copy to avoid race condition with async task
				msgCopy := dbMessages[i]
				itemsToCache[key] = &msgCopy
			}
		}

		// Optimize: Batch cache backfill to reduce goroutine spawning and Redis round-trips
		if len(itemsToCache) > 0 {
			s.launchAsyncTask(ctx, "cache_backfill_messages", func(taskCtx context.Context) error {
				return s.cache.SetMultiple(taskCtx, itemsToCache, ttlObject)
			}, zap.Int("count", len(itemsToCache)))
		}
	}

	return results, nil
}

// pushMessage 将消息推送到实时通道，并在必要时降级为离线消息
func (s *messageRepository) pushMessage(ctx context.Context, message *models.Message) {
	pushMsg := ports.PushMessage{
		Type:      "chat",
		From:      message.SenderID,
		To:        message.RecipientID,
		MessageID: message.ID,
		Content:   message.Content,
		Timestamp: time.Now().UnixMilli(),
	}
	if s.pushProvider != nil {
		s.pushProvider.SendToUserWithContext(contextOrBackground(ctx), message.RecipientID, pushMsg)
	}
}

// validateSendFrequency 验证发送频率（使用Redis实现）
func (s *messageRepository) validateSendFrequency(ctx context.Context, userID uint) error {
	if !s.rateLimitEnabled {
		return nil
	}

	ctx = contextOrBackground(ctx)
	key := s.keyBuilder.GetMessageSendLimitKey(userID)

	// 使用Redis原子操作实现滑动窗口限流
	// 获取当前分钟内发送的Message数
	count, err := s.cache.Incr(ctx, key)
	if err != nil {
		failCount, shouldFailClose := s.trackRateLimitFailOpen(time.Now())

		// 先走 fail-open，避免单点故障直接阻断主流程；当连续失败过多时升级为 fail-close 保护系统
		if failCount == 1 || failCount%s.rateLimitFailOpenWarnEveryN == 0 || shouldFailClose {
			logger.Warn("消息发送限流降级：Redis不可用，进入 fail-open 保护窗口",
				zap.Uint("user_id", userID),
				zap.Int("fail_count_in_window", failCount),
				zap.Duration("window", s.rateLimitFailOpenWindow),
				zap.Error(err),
			)
		}

		if shouldFailClose {
			logger.Error("消息发送限流降级阈值触发：升级为 fail-close",
				zap.Int("threshold", s.rateLimitFailOpenThreshold),
				zap.Int("fail_count_in_window", failCount),
			)
			return errors.New(s.rateLimitFailCloseErrorHints)
		}
		return nil
	}
	s.resetRateLimitFailOpen()

	// 如果是第一次，设置过期时间为1分钟
	if count == 1 {
		if err := s.cache.Expire(ctx, key, time.Minute); err != nil {
			logger.Warn("消息发送限流键设置TTL失败",
				zap.Uint("user_id", userID),
				zap.String("key", key),
				zap.Error(err),
			)
		}
	}

	// 检查是否超过限制（每分钟30条）
	if count > int64(s.maxMessagesPerMinute) {
		return fmt.Errorf("发送过于频繁，请稍后再试（限制：每分钟%d条）", s.maxMessagesPerMinute)
	}

	return nil
}

// decrementUnreadCountSafely 安全地减少未读数
func (s *messageRepository) decrementUnreadCountSafely(ctx context.Context, userID uint) {
	key := s.keyBuilder.GetMessageUnreadCountKey(userID)

	// 使用Redis Lua脚本保证原子性：只有当值>0时才减1
	luaScript := `
		local current = redis.call('GET', KEYS[1])
		if current and tonumber(current) > 0 then
			return redis.call('DECR', KEYS[1])
		end
		return 0
	`

	// 执行Lua脚本
	if redisCache, ok := s.cache.(*cache.RedisCache); ok {
		client := redisCache.GetClient()
		_, err := client.Eval(ctx, luaScript, []string{key}).Result()
		if err != nil {
			log.Printf("Error decrementing unread count for user %d: %v", userID, err)
		}
	} else {
		// 如果不是Redis缓存，使用简单的Decr（虽然不完美但可以工作）
		if _, err := s.cache.Decr(ctx, key); err != nil {
			log.Printf("Error decrementing unread count for user %d (fallback): %v", userID, err)
		}
	}
}

// updateConversationRecord 更新会话记录表
func (s *messageRepository) updateConversationRecord(_ context.Context, senderID, recipientID uint, message *models.Message) {
	// 确保userID顺序一致
	user1ID, user2ID := senderID, recipientID
	if user1ID > user2ID {
		user1ID, user2ID = user2ID, user1ID
	}

	// 查找或创建Conversation
	var conversation models.Conversation
	err := s.db.Where("user1_id = ? AND user2_id = ?", user1ID, user2ID).First(&conversation).Error

	if err != nil {
		// Conversation不存在，创建新Conversation
		conversation = models.Conversation{
			User1ID:            user1ID,
			User2ID:            user2ID,
			LastMessageContent: message.Content,
			LastMessageTime:    message.CreatedAt,
			IsActive:           true,
		}
		// 增加接收者的未读数
		if recipientID == user1ID {
			conversation.User1UnreadCount = 1
		} else {
			conversation.User2UnreadCount = 1
		}
		if err := s.db.Create(&conversation).Error; err != nil {
			log.Printf("Error creating conversation: %v", err)
		}
		return
	}

	// Conversation已存在，更新最后Message和未读数
	updates := map[string]interface{}{
		"last_message_content": message.Content,
		"last_message_time":    message.CreatedAt,
		"is_active":            true,
	}

	// 增加接收者的未读数
	if recipientID == user1ID {
		updates["user1_unread_count"] = gorm.Expr("user1_unread_count + ?", 1)
	} else {
		updates["user2_unread_count"] = gorm.Expr("user2_unread_count + ?", 1)
	}

	if err := s.db.Model(&conversation).Updates(updates).Error; err != nil {
		log.Printf("Error updating conversation: %v", err)
	}
}

// =============================================================================
// 其他服务方法
// =============================================================================

// HandleUserOnline 处理用户上线事件，设置在线状态到缓存
func (s *messageRepository) HandleUserOnline(ctx context.Context, userID uint) error {
	ctx = contextOrBackground(ctx)
	log.Printf("用户 %d 上线", userID)
	key := s.keyBuilder.GetMessageUserOnlineKey(userID)
	if err := s.cache.Set(contextOrBackground(ctx), key, true, ttlOnlineUser); err != nil {
		log.Printf("Failed to set user %d online status: %v", userID, err)
		// 不返回错误，因为这不应该阻止User上线
	}
	return nil
}

// HandleUserOffline 处理用户离线事件，删除在线状态缓存
func (s *messageRepository) HandleUserOffline(ctx context.Context, userID uint) error {
	ctx = contextOrBackground(ctx)
	log.Printf("用户 %d 离线", userID)
	key := s.keyBuilder.GetMessageUserOnlineKey(userID)
	if err := s.cache.Delete(contextOrBackground(ctx), key); err != nil {
		log.Printf("Failed to delete user %d online status: %v", userID, err)
		// 不返回错误，不应该阻止UserOffline
	}
	return nil
}

// IsUserOnline 检查用户是否在线（基于缓存中的在线状态键）
func (s *messageRepository) IsUserOnline(ctx context.Context, userID uint) bool {
	ctx = contextOrBackground(ctx)
	key := s.keyBuilder.GetMessageUserOnlineKey(userID)
	return s.cache.Exists(contextOrBackground(ctx), key)
}

// GetOnlineUsers 获取当前在线的所有用户ID列表
func (s *messageRepository) GetOnlineUsers(ctx context.Context) []uint {
	ctx = contextOrBackground(ctx)
	key := s.keyBuilder.GetMessageOnlineUsersKey()
	members, err := s.cache.SMembers(contextOrBackground(ctx), key)
	if err != nil {
		log.Printf("Failed to get online users from cache: %v", err)
		// 回退到实时推送提供者（如果可用）
		if s.pushProvider != nil {
			return s.pushProvider.GetOnlineUsersWithContext(ctx)
		}
		return []uint{}
	}

	userIDs := make([]uint, 0, len(members))
	for _, member := range members {
		id, err := strconv.ParseUint(member, 10, 32)
		if err == nil {
			userIDs = append(userIDs, uint(id))
		}
	}
	return userIDs
}

// CreateMessage 创建消息（仅持久化）
func (s *messageRepository) CreateMessage(ctx context.Context, input *domainmessage.Message) (*domainmessage.Message, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)

	if err := s.validateSendFrequency(ctx, input.SenderID); err != nil {
		return nil, err
	}

	message := &models.Message{
		SenderID:    input.SenderID,
		RecipientID: input.RecipientID,
		Subject:     input.Subject,
		Content:     input.Content,
		IsRead:      false,
	}

	if err := db.Create(message).Error; err != nil {
		return nil, fmt.Errorf("保存消息失败: %w", err)
	}

	return toDomainMessage(message), nil
}

// GetMessageByID 根据ID获取消息
func (s *messageRepository) GetMessageByID(ctx context.Context, id uint, userID uint) (*domainmessage.Message, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	var message models.Message
	key := s.keyBuilder.Build("message:detail", strconv.Itoa(int(id)))
	nullKey := s.keyBuilder.Build("message:null", strconv.Itoa(int(id)))

	// 1. 检查是否缓存了空值（防穿透）
	if s.cache.Exists(contextOrBackground(ctx), nullKey) {
		return nil, gorm.ErrRecordNotFound
	}

	// 2. 从缓存获取
	err := s.cache.Get(contextOrBackground(ctx), key, &message)
	if err == nil {
		// 验证权限
		if message.SenderID == userID || message.RecipientID == userID {
			return toDomainMessage(&message), nil
		}
		return nil, fmt.Errorf("无权查看此消息")
	}

	// 3. 缓存未命中, 从DB获取
	err = db.Select(messageSelectFields).Where("id = ?", id).First(&message).Error
	if err != nil {
		// 如果记录不存在，缓存Empty值防止穿透
		if errors.Is(err, gorm.ErrRecordNotFound) {
			s.launchAsyncTask(ctx, "cache_null_message", func(taskCtx context.Context) error {
				return s.cache.Set(taskCtx, nullKey, true, 5*time.Minute)
			}, zap.Uint("message_id", id))
		}
		return nil, err
	}
	// 验证权限
	if message.SenderID != userID && message.RecipientID != userID {
		return nil, fmt.Errorf("无权查看此消息")
	}

	// 4. 回填缓存
	msgCopy := message
	s.launchAsyncTask(ctx, "cache_message_detail", func(taskCtx context.Context) error {
		s.cacheMessage(taskCtx, &msgCopy)
		return nil
	}, zap.Uint("message_id", message.ID))

	return toDomainMessage(&message), nil
}

// UpdateMessage 更新消息
func (s *messageRepository) UpdateMessage(ctx context.Context, message *domainmessage.Message) error {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	if message == nil {
		return fmt.Errorf("message is nil")
	}
	model := toModelMessage(message)
	if err := db.Save(model).Error; err != nil {
		return err
	}
	s.invalidateMessageCache(contextOrBackground(ctx), model.ID)
	return nil
}

// DeleteMessage 删除消息
func (s *messageRepository) DeleteMessage(ctx context.Context, messageID uint, userID uint) error {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)

	// 先获取Message信息，用于后续缓存失效
	var message models.Message
	// Optimization: Select is_read to avoid unnecessary unread count cache invalidation if message was already read
	if err := db.Select("sender_id, recipient_id, is_read").Where("id = ? AND (sender_id = ? OR recipient_id = ?)", messageID, userID, userID).First(&message).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil // 消息不存在，视为成功
		}
		return err
	}

	// 验证权限并删除
	if err := db.Delete(&models.Message{}, messageID).Error; err != nil {
		return err
	}

	// 使缓存失效
	s.launchAsyncTask(ctx, "delete_message_cache_cleanup", func(taskCtx context.Context) error {
		s.invalidateMessageCache(taskCtx, messageID)
		s.invalidateConversationMessagesCache(taskCtx, message.SenderID, message.RecipientID)

		// 如果是被删除的未读Message，清除未读数缓存以触发重算
		if !message.IsRead {
			key := s.keyBuilder.GetMessageUnreadCountKey(message.RecipientID)
			if err := s.cache.Delete(taskCtx, key); err != nil {
				return fmt.Errorf("delete unread count cache: %w", err)
			}
		}
		return nil
	},
		zap.Uint("message_id", messageID),
		zap.Uint("recipient_id", message.RecipientID),
	)

	return nil
}

// PushOfflineMessages 批量推送用户离线消息
func (s *messageRepository) PushOfflineMessages(ctx context.Context, userID uint) error {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	var messages []*models.Message
	err := db.Select(messageSelectFields).
		Where("recipient_id = ? AND is_read = false AND is_delivered = false", userID).
		Order("created_at ASC"). // 推送时按时间正序
		Limit(100).              // 避免一次推送过多
		Find(&messages).Error
	if err != nil {
		return err
	}

	if len(messages) == 0 {
		return nil
	}

	log.Printf("Pushing %d offline messages to user %d", len(messages), userID)
	var deliveredIDs []uint
	for _, msg := range messages {
		pushMsg := ports.PushMessage{
			Type:      "chat",
			From:      msg.SenderID,
			To:        msg.RecipientID,
			MessageID: msg.ID,
			Content:   msg.Content,
			Timestamp: msg.CreatedAt.UnixMilli(),
			Data:      map[string]interface{}{"is_offline": true},
		}
		if s.pushProvider != nil && s.pushProvider.SendToUserWithContext(ctx, userID, pushMsg) {
			deliveredIDs = append(deliveredIDs, msg.ID)
		}
	}

	// 批量更新为已送达
	if len(deliveredIDs) > 0 {
		return db.Model(&models.Message{}).Where("id IN ?", deliveredIDs).Update("is_delivered", true).Error
	}

	return nil
}

// SendReadReceipt 发送消息已读回执事件
func (s *messageRepository) SendReadReceipt(ctx context.Context, messageID, senderID, readerID uint) error {
	ctx = contextOrBackground(ctx)
	// 这是一个通知事件，不是状态变更。状态变更在 MarkAsRead 中处理。
	pushMsg := ports.PushMessage{
		Type:      "read",
		From:      readerID,
		To:        senderID,
		MessageID: messageID,
		Timestamp: time.Now().UnixMilli(), // 使用毫秒时间戳
	}
	if s.pushProvider != nil {
		s.pushProvider.SendToUserWithContext(ctx, senderID, pushMsg)
	}
	return nil
}

// NotifyTypingStatus 广播会话输入状态
func (s *messageRepository) NotifyTypingStatus(ctx context.Context, fromUserID, toUserID uint, isTyping bool) error {
	ctx = contextOrBackground(ctx)
	pushMsg := ports.PushMessage{
		Type:      "typing",
		From:      fromUserID,
		To:        toUserID,
		Timestamp: time.Now().UnixMilli(),
		Data: map[string]interface{}{
			"is_typing": isTyping,
		},
	}

	if s.pushProvider != nil {
		s.pushProvider.SendToUserWithContext(ctx, toUserID, pushMsg)
	}
	return nil
}

// NotifyOnlineStatus 通知在线状态
func (s *messageRepository) NotifyOnlineStatus(ctx context.Context, userID uint, isOnline bool) error {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	pushMsg := ports.PushMessage{
		Type:      "online_status",
		From:      userID,
		Timestamp: time.Now().UnixMilli(),
		Data: map[string]interface{}{
			"user_id":   userID,
			"is_online": isOnline,
		},
	}

	// 获取需要Notification的User列表 (好友和最近的聊天伙伴)
	var targetUserIDs []uint
	// 实际应用中，应该有更高效的好友关系查询
	if err := db.Raw(`
		SELECT DISTINCT partner_id FROM (
			SELECT recipient_id as partner_id FROM messages WHERE sender_id = ?
			UNION
			SELECT sender_id as partner_id FROM messages WHERE recipient_id = ?
		) as partners
	`, userID, userID).Pluck("partner_id", &targetUserIDs).Error; err != nil {
		log.Printf("Failed to get conversation partners for user %d: %v", userID, err)
		return err
	}

	// 过滤掉自己并只发送给OnlineUser
	for _, targetID := range targetUserIDs {
		if targetID != userID && s.IsUserOnline(ctx, targetID) {
			if s.pushProvider != nil {
				s.pushProvider.SendToUserWithContext(ctx, targetID, pushMsg)
			}
		}
	}

	return nil
}

// GetUnreadMessages 获取未读消息
func (s *messageRepository) GetUnreadMessages(ctx context.Context, userID uint, limit int) ([]domainmessage.Message, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	var messages []models.Message
	err := db.
		Select(messageSelectFields).
		Where("recipient_id = ? AND is_read = false", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&messages).Error
	return toDomainMessages(messages), err
}

// MarkConversationAsRead 将会话中的未读消息标记为已读
func (s *messageRepository) MarkConversationAsRead(ctx context.Context, userID, otherUserID uint) error {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	var messageIDs []uint
	if err := db.Model(&models.Message{}).
		Where("recipient_id = ? AND sender_id = ? AND is_read = false", userID, otherUserID).
		Pluck("id", &messageIDs).Error; err != nil {
		return fmt.Errorf("failed to get unread message IDs: %w", err)
	}

	// 批量标记Message为Read
	if len(messageIDs) > 0 {
		if err := s.BulkMarkAsRead(ctx, messageIDs, userID); err != nil {
			return err
		}
	}

	// 更新Conversation表的未读计数
	user1ID, user2ID := userID, otherUserID
	if user1ID > user2ID {
		user1ID, user2ID = user2ID, user1ID
	}

	// 查找Conversation
	var conversation models.Conversation
	if err := db.Where("user1_id = ? AND user2_id = ?", user1ID, user2ID).First(&conversation).Error; err != nil {
		// 如果Conversation不存在，不是错误（可能Message在Conversation创建前发送）
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		return fmt.Errorf("failed to find conversation: %w", err)
	}

	// 重置对应User的未读计数为0
	updates := make(map[string]interface{})
	if userID == user1ID {
		updates["user1_unread_count"] = 0
	} else {
		updates["user2_unread_count"] = 0
	}

	if err := db.Model(&conversation).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to update conversation unread count: %w", err)
	}

	return nil
}

// BulkMarkAsRead 批量将消息标记为已读
func (s *messageRepository) BulkMarkAsRead(ctx context.Context, messageIDs []uint, userID uint) error {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	if len(messageIDs) == 0 {
		return nil
	}
	// 1. 更新数据库
	result := db.Model(&models.Message{}).
		Where("id IN ? AND recipient_id = ? AND is_read = false", messageIDs, userID).
		Updates(map[string]interface{}{"is_read": true, "read_at": time.Now()})

	if result.Error != nil {
		return result.Error
	}

	// 2. 更新缓存
	s.launchAsyncTask(ctx, "bulk_mark_read_cache_update", func(taskCtx context.Context) error {
		// 使Message对象缓存失效
		for _, msgID := range messageIDs {
			s.invalidateMessageCache(taskCtx, msgID)
		}

		// 重新计算未读数并更新缓存，比循环 DECR 更高效且一致性更好
		if _, err := s.GetUnreadCount(taskCtx, userID); err != nil {
			return fmt.Errorf("refresh unread count cache: %w", err)
		}
		return nil
	}, zap.Uint("user_id", userID))

	return nil
}

// BulkDelete 批量软删除消息并回收相关缓存
func (s *messageRepository) BulkDelete(ctx context.Context, messageIDs []uint, userID uint) error {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	if len(messageIDs) == 0 {
		return nil
	}

	// 1. 为安全起见和缓存失效，先找出这些消息涉及的会话和用户
	var messages []models.Message
	// Optimization: Select only required fields to avoid over-fetching potentially large 内容 fields
	if err := db.Select("id, sender_id, recipient_id, is_read").
		Where("id IN ? AND (sender_id = ? OR recipient_id = ?)", messageIDs, userID, userID).
		Find(&messages).Error; err != nil {
		return fmt.Errorf("failed to find messages: %w", err)
	}

	if len(messages) == 0 {
		return nil // 没有可删除的消息
	}

	// Extract valid IDs that belong to the user
	var validIDs []uint
	for _, msg := range messages {
		validIDs = append(validIDs, msg.ID)
	}

	// 2. 执行删除
	if err := db.Delete(&models.Message{}, validIDs).Error; err != nil {
		return fmt.Errorf("failed to delete messages: %w", err)
	}

	// 3. 异步处理缓存失效
	s.launchAsyncTask(ctx, "bulk_delete_cache_cleanup", func(taskCtx context.Context) error {
		conversationPeers := make(map[string]struct{})
		recipientIDs := make(map[uint]struct{})

		for _, msg := range messages {
			// 删除单个Message缓存
			s.invalidateMessageCache(taskCtx, msg.ID)

			// 记录需要失效的对话
			uid1, uid2 := msg.SenderID, msg.RecipientID
			if uid1 > uid2 {
				uid1, uid2 = uid2, uid1
			}
			conversationPeers[fmt.Sprintf("%d:%d", uid1, uid2)] = struct{}{}

			// 记录需要重算未读数的接收者
			if !msg.IsRead {
				recipientIDs[msg.RecipientID] = struct{}{}
			}
		}

		// 失效对话列表缓存
		for peerPair := range conversationPeers {
			var u1, u2 uint
			if _, err := fmt.Sscanf(peerPair, "%d:%d", &u1, &u2); err != nil {
				log.Printf("Error parsing peer pair %s: %v", peerPair, err)
				continue
			}
			s.invalidateConversationMessagesCache(taskCtx, u1, u2)
		}

		// 删除未读数缓存以触发重算
		for uid := range recipientIDs {
			key := s.keyBuilder.GetMessageUnreadCountKey(uid)
			if err := s.cache.Delete(taskCtx, key); err != nil {
				log.Printf("Error deleting unread count cache for user %d: %v", uid, err)
			}
		}
		return nil
	}, zap.Uint("operator_user_id", userID))

	return nil
}

// SearchMessages 检索消息
func (s *messageRepository) SearchMessages(ctx context.Context, userID uint, keyword string, page, limit int) ([]domainmessage.Message, int64, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	var messages []models.Message
	var total int64

	query := db.Model(&models.Message{}).
		Where("(sender_id = ? OR recipient_id = ?) AND content LIKE ?", userID, userID, "%"+keyword+"%")

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	offset := (page - 1) * limit
	err := query.
		Select(messageSelectFields).
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&messages).Error

	return toDomainMessages(messages), total, err
}

// GetMessagesByDateRange 按时间范围查询消息
func (s *messageRepository) GetMessagesByDateRange(ctx context.Context, userID uint, startDate, endDate string, page, limit int) ([]domainmessage.Message, int64, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	start, err := time.Parse("2006-01-02", startDate)
	if err != nil {
		return nil, 0, fmt.Errorf("invalid start date format, use YYYY-MM-DD: %w", err)
	}
	end, err := time.Parse("2006-01-02", endDate)
	if err != nil {
		return nil, 0, fmt.Errorf("invalid end date format, use YYYY-MM-DD: %w", err)
	}
	// 结束日期应为当天的最后一秒
	end = end.Add(24*time.Hour - time.Second)

	var messages []models.Message
	var total int64

	query := db.Model(&models.Message{}).
		Where("(sender_id = ? OR recipient_id = ?) AND created_at BETWEEN ? AND ?", userID, userID, start, end)

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	offset := (page - 1) * limit
	err = query.
		Select(messageSelectFields).
		Order("created_at DESC").
		Offset(offset).Limit(limit).
		Find(&messages).Error

	return toDomainMessages(messages), total, err
}

// GetOrCreateConversation 获取或创建两个用户之间的会话
func (s *messageRepository) GetOrCreateConversation(ctx context.Context, user1ID, user2ID uint) (*domainmessage.Conversation, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	if user1ID == user2ID {
		return nil, fmt.Errorf("不能创建与自己的会话")
	}
	if user1ID > user2ID {
		user1ID, user2ID = user2ID, user1ID
	}

	var conversation models.Conversation
	err := db.Where("user1_id = ? AND user2_id = ?", user1ID, user2ID).First(&conversation).Error

	if err == nil {
		return toDomainConversation(&conversation), nil // 找到现有会话
	}

	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err // 其他数据库错误
	}

	// 未找到，创建新Conversation
	conversation = models.Conversation{
		User1ID:  user1ID,
		User2ID:  user2ID,
		IsActive: true,
	}
	if err := db.Create(&conversation).Error; err != nil {
		return nil, err
	}
	return toDomainConversation(&conversation), nil
}

// DeleteConversation 删除会话及其所有历史消息
func (s *messageRepository) DeleteConversation(ctx context.Context, conversationID, userID uint) error {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	var convo models.Conversation
	// 1) find conversation and verify permission
	if err := db.Where("id = ? AND (user1_id = ? OR user2_id = ?)", conversationID, userID, userID).First(&convo).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("conversation not found or permission denied")
		}
		return fmt.Errorf("failed to find conversation: %w", err)
	}

	user1ID := convo.User1ID
	user2ID := convo.User2ID

	// 2) delete all history messages between both participants and delete conversation
	if err := db.Transaction(func(tx *gorm.DB) error {
		if err := tx.
			Where(
				"(sender_id = ? AND recipient_id = ?) OR (sender_id = ? AND recipient_id = ?)",
				user1ID, user2ID, user2ID, user1ID,
			).
			Delete(&models.Message{}).Error; err != nil {
			return fmt.Errorf("failed to delete conversation messages: %w", err)
		}

		if err := tx.Delete(&models.Conversation{}, conversationID).Error; err != nil {
			return fmt.Errorf("failed to delete conversation: %w", err)
		}

		return nil
	}); err != nil {
		return err
	}

	// 3) invalidate related caches asynchronously
	s.launchAsyncTask(ctx, "delete_conversation_cache_cleanup", func(taskCtx context.Context) error {
		key1 := s.keyBuilder.GetMessageConversationsSetKey(user1ID)
		key2 := s.keyBuilder.GetMessageConversationsSetKey(user2ID)
		if err := s.cache.ZRem(taskCtx, key1, user2ID); err != nil {
			log.Printf("Failed to remove user %d from conversation set of user %d: %v", user2ID, user1ID, err)
		}
		if err := s.cache.ZRem(taskCtx, key2, user1ID); err != nil {
			log.Printf("Failed to remove user %d from conversation set of user %d: %v", user1ID, user2ID, err)
		}

		if err := s.cache.Delete(taskCtx, s.keyBuilder.GetMessageUnreadCountKey(user1ID)); err != nil {
			log.Printf("Failed to invalidate unread count cache for user %d: %v", user1ID, err)
		}
		if err := s.cache.Delete(taskCtx, s.keyBuilder.GetMessageUnreadCountKey(user2ID)); err != nil {
			log.Printf("Failed to invalidate unread count cache for user %d: %v", user2ID, err)
		}

		s.invalidateConversationMessagesCache(taskCtx, user1ID, user2ID)

		if user1ID > user2ID {
			user1ID, user2ID = user2ID, user1ID
		}
		pattern := s.keyBuilder.Build(cache.MessageConversationKey, strconv.Itoa(int(user1ID)), strconv.Itoa(int(user2ID))) + ":*"
		if err := s.cache.DeleteByPattern(taskCtx, pattern); err != nil {
			log.Printf("Failed to invalidate conversation message caches by pattern %s: %v", pattern, err)
		}
		return nil
	},
		zap.Uint("conversation_id", conversationID),
		zap.Uint("user1_id", user1ID),
		zap.Uint("user2_id", user2ID),
	)

	return nil
}

// ConversationExists 检查两个用户之间是否已存在会话
func (s *messageRepository) ConversationExists(ctx context.Context, user1ID, user2ID uint) (bool, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	if user1ID > user2ID {
		user1ID, user2ID = user2ID, user1ID
	}

	var count int64
	err := db.Model(&models.Conversation{}).Where("user1_id = ? AND user2_id = ?", user1ID, user2ID).Count(&count).Error
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// RevokeMessage 撤回消息，仅发送者可在限定时间内操作
func (s *messageRepository) RevokeMessage(ctx context.Context, messageID, userID uint, reason string) error {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	var message models.Message
	// 1. 从数据库找到消息，并验证权限和时间
	// Optimization: Select only required fields to avoid over-fetching large content
	if err := db.Select("id, sender_id, created_at, is_revoked").Where("id = ? AND sender_id = ?", messageID, userID).First(&message).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return fmt.Errorf("消息不存在或无权操作")
		}
		return fmt.Errorf("failed to find message: %w", err)
	}

	now := time.Now()
	// Note: content is empty here but it's fine because Revoke() overwrites it anyway
	domainMsg := &domainmessage.Message{CreatedAt: message.CreatedAt, IsRevoked: message.IsRevoked, Content: ""}
	if err := domainMsg.Revoke(now, userID, reason); err != nil {
		return newValidationError(err.Error())
	}

	// 2. 更新数据库
	// use Updates instead of Save because we loaded partial model
	updates := map[string]interface{}{
		"is_revoked":    domainMsg.IsRevoked,
		"content":       domainMsg.Content,
		"revoke_reason": domainMsg.RevokeReason,
		"revoked_at":    domainMsg.RevokedAt,
		"revoked_by":    domainMsg.RevokedBy,
		"updated_at":    domainMsg.UpdatedAt,
	}

	if err := db.Model(&message).Updates(updates).Error; err != nil {
		return fmt.Errorf("failed to save revoked message: %w", err)
	}

	s.invalidateMessageCache(contextOrBackground(ctx), message.ID)

	return nil
}

// BatchRevokeMessages 批量撤回消息，仅撤回发送者在限定时间内的消息
func (s *messageRepository) BatchRevokeMessages(ctx context.Context, messageIDs []uint, userID uint, reason string) error {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	if len(messageIDs) == 0 {
		return nil
	}

	var revocableMessages []models.Message
	// 1. 查找所有可撤回的消息
	twoMinsAgo := domainmessage.RevokeThreshold(time.Now())
	// Optimization: Select only required fields to avoid over-fetching large content
	if err := db.Select("id, sender_id, created_at, is_revoked").
		Where("id IN ? AND sender_id = ? AND is_revoked = false AND created_at > ?", messageIDs, userID, twoMinsAgo).
		Find(&revocableMessages).Error; err != nil {
		return fmt.Errorf("failed to find revocable messages: %w", err)
	}

	if len(revocableMessages) == 0 {
		return fmt.Errorf("no messages could be revoked")
	}

	var idsToRevoke []uint
	for _, msg := range revocableMessages {
		idsToRevoke = append(idsToRevoke, msg.ID)
	}

	// 2. 在事务中批量更新
	err := db.Transaction(func(tx *gorm.DB) error {
		return tx.Model(&models.Message{}).Where("id IN ?", idsToRevoke).Updates(map[string]interface{}{
			"is_revoked":    true,
			"content":       domainmessage.RevokedContent,
			"revoke_reason": reason,
			"revoked_at":    time.Now(),
			"revoked_by":    userID,
		}).Error
	})

	if err == nil {
		s.launchAsyncTask(ctx, "batch_revoke_cache_cleanup", func(taskCtx context.Context) error {
			for _, id := range idsToRevoke {
				s.invalidateMessageCache(taskCtx, id)
			}
			return nil
		}, zap.Uint("user_id", userID))
	}

	return err
}

// GetRevokedMessages 获取用户的已撤回消息列表
func (s *messageRepository) GetRevokedMessages(ctx context.Context, userID uint, page, limit int) ([]domainmessage.Message, int64, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	var messages []models.Message
	var total int64

	query := db.Model(&models.Message{}).
		Where("(sender_id = ? OR recipient_id = ?) AND is_revoked = true", userID, userID)

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取分页数据
	offset := (page - 1) * limit
	err := query.
		Select(messageSelectFields).
		Order("revoked_at DESC").
		Offset(offset).Limit(limit).
		Find(&messages).Error

	return toDomainMessages(messages), total, err
}
