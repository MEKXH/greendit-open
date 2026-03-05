// Package repository 通知仓储实现
// 提供Notification的增删改查、批量操作、实时推送及缓存管理功能
package repository

import (
	"context"
	"errors"
	"fmt"
	"greendit-server/internal/asyncx"
	domainnotification "greendit-server/internal/domain/notification"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/models"
	"greendit-server/internal/ports"
	"log"
	"strconv"
	"time"

	json "github.com/bytedance/sonic"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// notificationListSelectFields 定义通知列表查询时需要选择的字段
// Optimization: Select only required fields to avoid over-fetching
const notificationListSelectFields = "id, user_id, type, title, content, metadata, related_post_id, related_comment_id, is_read, is_pushed, priority, created_at"

// notificationRepository 通知服务的具体实现
type notificationRepository struct {
	pushProvider ports.RealtimePushProvider
	cache        cache.CacheService
	db           *gorm.DB
	keyBuilder   *cache.CacheKeyBuilder
}

// cachedNotificationList 缓存的通知列表结构
type cachedNotificationList struct {
	Notifications []models.Notification `json:"notifications"`
	Total         int64                 `json:"total"`
}

// toDomainNotificationType 将数据库通知类型转换为领域层通知类型
func toDomainNotificationType(notificationType models.NotificationType) domainnotification.NotificationType {
	return domainnotification.NotificationType(notificationType)
}

// toModelNotificationType 将领域层通知类型转换为数据库通知类型
func toModelNotificationType(notificationType domainnotification.NotificationType) models.NotificationType {
	return models.NotificationType(notificationType)
}

// toDomainNotification 将数据库通知模型转换为领域层通知对象
func toDomainNotification(notification *models.Notification) *domainnotification.Notification {
	if notification == nil {
		return nil
	}
	var metadata map[string]interface{}
	if notification.Metadata != "" {
		_ = json.Unmarshal([]byte(notification.Metadata), &metadata)
	}
	return &domainnotification.Notification{
		ID:               notification.ID,
		UserID:           notification.UserID,
		Type:             toDomainNotificationType(notification.Type),
		Title:            notification.Title,
		Content:          notification.Content,
		Metadata:         metadata,
		RelatedPostID:    notification.RelatedPostID,
		RelatedCommentID: notification.RelatedCommentID,
		IsRead:           notification.IsRead,
		IsPushed:         notification.IsPushed,
		Priority:         notification.Priority,
		CreatedAt:        notification.CreatedAt,
		ReadAt:           notification.ReadAt,
	}
}

// toDomainNotifications 批量将数据库通知模型转换为领域层通知对象列表
func toDomainNotifications(notifications []models.Notification) []domainnotification.Notification {
	if len(notifications) == 0 {
		return []domainnotification.Notification{}
	}
	result := make([]domainnotification.Notification, len(notifications))
	for i := range notifications {
		domain := toDomainNotification(&notifications[i])
		if domain != nil {
			result[i] = *domain
		}
	}
	return result
}

// toModelNotification 将领域层通知对象转换为数据库通知模型
func toModelNotification(notification *domainnotification.Notification) *models.Notification {
	if notification == nil {
		return nil
	}
	var metadataStr string
	if notification.Metadata != nil {
		if b, err := json.Marshal(notification.Metadata); err == nil {
			metadataStr = string(b)
		}
	}
	return &models.Notification{
		ID:               notification.ID,
		UserID:           notification.UserID,
		Type:             toModelNotificationType(notification.Type),
		Title:            notification.Title,
		Content:          notification.Content,
		Metadata:         metadataStr,
		RelatedPostID:    notification.RelatedPostID,
		RelatedCommentID: notification.RelatedCommentID,
		IsRead:           notification.IsRead,
		IsPushed:         notification.IsPushed,
		Priority:         notification.Priority,
		CreatedAt:        notification.CreatedAt,
		ReadAt:           notification.ReadAt,
	}
}

// NewNotificationRepository 创建新的通知仓储实例
func NewNotificationRepository(db *gorm.DB, pushProvider ports.RealtimePushProvider, cacheService cache.CacheService) ports.NotificationRepository {
	service := &notificationRepository{
		pushProvider: pushProvider,
		cache:        cacheService,
		db:           db,
		keyBuilder:   cache.NewCacheKeyBuilder("greendit"),
	}

	return service
}

// launchAsyncTask 启动异步任务，用于通知相关的后台处理
func (s *notificationRepository) launchAsyncTask(ctx context.Context, taskName string, task func(context.Context) error, fields ...zap.Field) {
	asyncx.Launch(ctx, "notification_repository."+taskName, asyncTaskTTL, task, fields...)
}

// =============================================================================
// Message队列相关功能
// =============================================================================

// BuildVoteNotification 从投票数据构建通知模型
func (s *notificationRepository) BuildVoteNotification(voterID, targetUserID uint, postID, commentID uint, isUpvote bool, postTitle string) *models.Notification {
	// 构建NotificationContent
	var content string
	var notificationType models.NotificationType

	if postID > 0 {
		voteType := "踩"
		if isUpvote {
			voteType = "赞"
		}
		content = fmt.Sprintf("您的帖子《%s》收到新%s", postTitle, voteType)
		notificationType = models.NotificationTypePostVote
	} else if commentID > 0 {
		voteType := "踩"
		if isUpvote {
			voteType = "赞"
		}
		content = fmt.Sprintf("您的评论收到新%s", voteType)
		notificationType = models.NotificationTypeCommentVote
	} else {
		return nil
	}

	return &models.Notification{
		UserID:   targetUserID,
		Type:     notificationType,
		Title:    "收到新投票",
		Content:  content,
		Metadata: fmt.Sprintf(`{"post_id": %d, "comment_id": %d, "voter_id": %d, "is_upvote": %t}`, postID, commentID, voterID, isUpvote),
		Priority: domainnotification.ClampPriority(2),
		IsRead:   false,
	}
}

// BuildCommentNotification 从评论数据构建通知模型
func (s *notificationRepository) BuildCommentNotification(commenterID, targetUserID, commentID, postID uint, parentID *uint, content, postTitle, notificationType string) *models.Notification {
	var title, notifyContent string
	var modelNotificationType models.NotificationType

	if notificationType == "comment_reply" {
		title = "收到新回复"
		contentPreview := content
		if len(content) > 50 {
			contentPreview = content[:50] + "..."
		}
		notifyContent = fmt.Sprintf("用户回复了您的评论：%s", contentPreview)
		modelNotificationType = models.NotificationTypeNewComment
	} else {
		title = "收到新评论"
		contentPreview := content
		if len(content) > 50 {
			contentPreview = content[:50] + "..."
		}
		notifyContent = fmt.Sprintf("您的帖子《%s》收到新评论：%s", postTitle, contentPreview)
		modelNotificationType = models.NotificationTypeNewComment
	}

	// 构建元数据
	metadata := fmt.Sprintf(`{"comment_id": %d, "post_id": %d, "commenter_id": %d, "notification_type": "%s"}`,
		commentID, postID, commenterID, notificationType)
	if parentID != nil {
		metadata = fmt.Sprintf(`{"comment_id": %d, "post_id": %d, "commenter_id": %d, "parent_id": %d, "notification_type": "%s"}`,
			commentID, postID, commenterID, *parentID, notificationType)
	}

	return &models.Notification{
		UserID:           targetUserID,
		Type:             modelNotificationType,
		Title:            title,
		Content:          notifyContent,
		Metadata:         metadata,
		RelatedPostID:    &postID,
		RelatedCommentID: &commentID,
		Priority:         1,
		IsRead:           false,
	}
}

// CreateVoteNotificationSync 同步创建投票通知 (用于 MQ 降级)
func (s *notificationRepository) CreateVoteNotificationSync(ctx context.Context, voterID, targetUserID, postID, commentID uint, isUpvote bool, postTitle string) error {
	notification := s.BuildVoteNotification(voterID, targetUserID, postID, commentID, isUpvote, postTitle)
	if notification == nil {
		return nil
	}
	return s.createNotificationModel(ctx, notification)
}

// CreateCommentNotificationSync 同步创建评论通知 (用于 MQ 降级)
func (s *notificationRepository) CreateCommentNotificationSync(ctx context.Context, commenterID, targetUserID, commentID, postID uint, parentID *uint, content, postTitle, notificationType string) error {
	notification := s.BuildCommentNotification(commenterID, targetUserID, commentID, postID, parentID, content, postTitle, notificationType)
	return s.createNotificationModel(ctx, notification)
}

// CreateNotification 创建新通知
func (s *notificationRepository) CreateNotification(ctx context.Context, notification *domainnotification.Notification) error {
	return s.createNotificationModel(ctx, toModelNotification(notification))
}

// createNotificationModel 使用模型创建通知（简化版，逻辑移至应用层）
func (s *notificationRepository) createNotificationModel(ctx context.Context, notification *models.Notification) error {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)

	// 设置默认值
	if !notification.IsRead {
		notification.IsRead = false
	}
	notification.CreatedAt = time.Now()

	// 保存到数据库
	if err := db.Create(notification).Error; err != nil {
		return newInternalError("保存通知失败", err)
	}

	// 清理未读数量缓存和Notification列表缓存
	s.clearUnreadCountCache(ctx, notification.UserID)
	s.clearNotificationsCache(ctx, notification.UserID)

	// 异步推送，避免阻塞当前请求链路
	notificationCopy := *notification
	s.launchAsyncTask(ctx, "push_notification", func(taskCtx context.Context) error {
		return s.pushRealtimeNotification(taskCtx, &notificationCopy)
	}, zap.Uint("notification_id", notification.ID), zap.Uint("user_id", notification.UserID))

	return nil
}

// GetNotificationByID 根据ID获取通知
func (s *notificationRepository) GetNotificationByID(ctx context.Context, id uint, userID uint) (*domainnotification.Notification, error) {
	db := s.db.WithContext(ctx)
	var notification models.Notification
	err := db.
		Where("id = ? AND user_id = ?", id, userID).
		First(&notification).Error
	if err != nil {
		return nil, err
	}
	return toDomainNotification(&notification), nil
}

// UpdateNotification 更新通知
func (s *notificationRepository) UpdateNotification(ctx context.Context, notification *domainnotification.Notification) error {
	if notification == nil {
		return newValidationError("通知不能为空")
	}
	db := s.db.WithContext(ctx)
	// 验证Notification存在和权限
	var existingNotification models.Notification
	err := db.Where("id = ? AND user_id = ?", notification.ID, notification.UserID).First(&existingNotification).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return newNotFoundError("通知不存在或无权限访问")
		}
		return newInternalError("查询通知失败", err)
	}

	// 只允许更新特定字段
	updates := make(map[string]interface{})
	if notification.Title != "" && notification.Title != existingNotification.Title {
		updates["title"] = notification.Title
	}
	if notification.Content != "" && notification.Content != existingNotification.Content {
		updates["content"] = notification.Content
	}
	if notification.Metadata != nil {
		if b, err := json.Marshal(notification.Metadata); err == nil {
			metadataStr := string(b)
			if metadataStr != existingNotification.Metadata {
				updates["metadata"] = metadataStr
			}
		}
	}
	if notification.Priority != existingNotification.Priority {
		updates["priority"] = domainnotification.ClampPriority(notification.Priority)
	}

	// 如果没有需要更新的字段，直接返回
	if len(updates) == 0 {
		return nil
	}

	// 添加更新时间
	updates["updated_at"] = time.Now()

	// 执行更新
	if err := db.Model(&models.Notification{}).
		Where("id = ? AND user_id = ?", notification.ID, notification.UserID).
		Updates(updates).Error; err != nil {
		return newInternalError("更新通知失败", err)
	}

	// 清理缓存
	s.clearUnreadCountCache(ctx, notification.UserID)
	s.clearNotificationsCache(ctx, notification.UserID)

	// 记录更新日志
	log.Printf("通知更新成功: ID=%d, UserID=%d, 更新字段=%v", notification.ID, notification.UserID, updates)

	return nil
}

// DeleteNotification 删除通知
func (s *notificationRepository) DeleteNotification(ctx context.Context, notificationID uint, userID uint) error {
	db := s.db.WithContext(ctx)
	// 验证Notification存在和权限
	var notification models.Notification
	err := db.Where("id = ? AND user_id = ?", notificationID, userID).First(&notification).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return newNotFoundError("通知不存在或无权限访问")
		}
		return newInternalError("查询通知失败", err)
	}

	// 检查是否已经被删除
	if !notification.DeletedAt.Time.IsZero() {
		return newValidationError("通知已被删除")
	}

	// 软删除Notification
	if err := db.Delete(&notification).Error; err != nil {
		return newInternalError("删除通知失败", err)
	}

	// 更新未读数量缓存
	s.clearUnreadCountCache(ctx, userID)
	s.clearNotificationsCache(ctx, userID)

	// 记录删除日志
	log.Printf("通知删除成功: ID=%d, UserID=%d", notificationID, userID)

	return nil
}

// GetUserNotifications 获取用户通知列表
func (s *notificationRepository) GetUserNotifications(ctx context.Context, userID uint, page, limit int) ([]domainnotification.Notification, int64, error) {
	db := s.db.WithContext(ctx)
	// 尝试从缓存获取
	if notifications, total, found := s.getNotificationsFromCache(ctx, userID, page, limit); found {
		return toDomainNotifications(notifications), total, nil
	}

	// 从数据库获取
	offset := (page - 1) * limit
	var notifications []models.Notification
	var total int64

	// 获取总数
	if err := db.Model(&models.Notification{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 获取Notification列表
	err := db.
		// Optimization: Select only required fields
		Select(notificationListSelectFields).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&notifications).Error
	if err != nil {
		return nil, 0, err
	}

	// 设置缓存
	s.setNotificationsToCache(ctx, userID, page, limit, notifications, total)

	return toDomainNotifications(notifications), total, nil
}

// GetUnreadNotifications 获取未读通知列表
func (s *notificationRepository) GetUnreadNotifications(ctx context.Context, userID uint, limit int) ([]domainnotification.Notification, error) {
	db := s.db.WithContext(ctx)
	var notifications []models.Notification

	// 查询User的未读Notification，按优先级降序、创建时间降序排序
	query := db.
		// Optimization: Select only required fields
		Select(notificationListSelectFields).
		Where("user_id = ? AND is_read = false", userID).
		Order("priority DESC, created_at DESC")

	// 限制返回数量
	if limit > 0 {
		query = query.Limit(limit)
	}

	err := query.Find(&notifications).Error
	if err != nil {
		return nil, newInternalError("获取未读通知失败", err)
	}

	return toDomainNotifications(notifications), nil
}

// GetNotificationsByType 按类型获取通知
func (s *notificationRepository) GetNotificationsByType(ctx context.Context, userID uint, notificationType domainnotification.NotificationType, page, limit int) ([]domainnotification.Notification, int64, error) {
	db := s.db.WithContext(ctx)
	// 验证参数
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	offset := (page - 1) * limit
	modelType := toModelNotificationType(notificationType)

	// 查询总数
	var total int64
	err := db.Model(&models.Notification{}).
		Where("user_id = ? AND type = ?", userID, modelType).
		Count(&total).Error
	if err != nil {
		return nil, 0, newInternalError("查询通知总数失败", err)
	}

	// 查询指定类型的Notification列表
	var notifications []models.Notification
	err = db.
		// Optimization: Select only required fields
		Select(notificationListSelectFields).
		Where("user_id = ? AND type = ?", userID, modelType).
		Order("created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&notifications).Error
	if err != nil {
		return nil, 0, newInternalError("查询通知列表失败", err)
	}

	return toDomainNotifications(notifications), total, nil
}

// MarkAsRead 标记为已读
func (s *notificationRepository) MarkAsRead(ctx context.Context, notificationID uint, userID uint) error {
	db := s.db.WithContext(ctx)
	// 验证Notification存在和权限
	var notification models.Notification
	err := db.Where("id = ? AND user_id = ?", notificationID, userID).First(&notification).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return newNotFoundError("通知不存在或无权限访问")
		}
		return newInternalError("查询通知失败", err)
	}

	now := time.Now()
	domainEntity := &domainnotification.Notification{IsRead: notification.IsRead, ReadAt: notification.ReadAt}
	if !domainEntity.MarkAsRead(now) {
		return nil // 已经是已读状态，无需操作
	}

	// 标记为Read
	if err := db.Model(&models.Notification{}).
		Where("id = ? AND user_id = ?", notificationID, userID).
		Updates(map[string]interface{}{"is_read": domainEntity.IsRead, "read_at": domainEntity.ReadAt}).Error; err != nil {
		return newInternalError("标记通知已读失败", err)
	}

	// 清理未读数量缓存
	s.clearUnreadCountCache(ctx, userID)

	return nil
}

// MarkAllAsRead 标记所有通知为已读
func (s *notificationRepository) MarkAllAsRead(ctx context.Context, userID uint) error {
	db := s.db.WithContext(ctx)
	// 验证User是否存在
	err := checkUserExists(db, userID)
	if err != nil {
		return err
	}

	// 批量更新User的所有未读Notification为Read状态
	result := db.Model(&models.Notification{}).
		Where("user_id = ? AND is_read = ?", userID, false).
		Updates(map[string]interface{}{"is_read": true, "read_at": time.Now()})

	if result.Error != nil {
		return newInternalError("批量更新通知状态失败", result.Error)
	}

	// 记录更新数量
	affectedCount := result.RowsAffected
	log.Printf("标记所有通知为已读完成: UserID=%d, 影响记录数=%d", userID, affectedCount)

	// 清Empty未读数量缓存
	s.clearUnreadCountCache(ctx, userID)
	s.clearNotificationsCache(ctx, userID)

	return nil
}

// GetUnreadCount 获取未读通知数量
func (s *notificationRepository) GetUnreadCount(ctx context.Context, userID uint) (int64, error) {
	db := s.db.WithContext(ctx)
	// 尝试从缓存获取
	if count, found := s.getUnreadCountFromCache(ctx, userID); found {
		return count, nil
	}

	// 从数据库获取
	var count int64
	err := db.Model(&models.Notification{}).
		Where("user_id = ? AND is_read = false", userID).
		Count(&count).Error
	if err != nil {
		return 0, newInternalError("获取未读通知数量失败", err)
	}

	// 设置缓存
	s.setUnreadCountToCache(ctx, userID, count)

	return count, nil
}

// BulkMarkAsRead 批量标记为已读
func (s *notificationRepository) BulkMarkAsRead(ctx context.Context, notificationIDs []uint, userID uint) error {
	db := s.db.WithContext(ctx)
	// 验证参数
	if len(notificationIDs) == 0 {
		return newValidationError("通知ID列表不能为空")
	}

	// 验证User是否存在
	err := checkUserExists(db, userID)
	if err != nil {
		return err
	}

	// 验证所有Notification的权限 - 确保所有通知都属于该用户且未被删除
	var notifications []models.Notification
	err = db.Where("id IN ? AND user_id = ? AND deleted_at IS NULL", notificationIDs, userID).Find(&notifications).Error
	if err != nil {
		return newInternalError("查询通知失败", err)
	}

	// 检查是否有权限问题（User请求了不属于他的NotificationID）
	if len(notifications) != len(notificationIDs) {
		return newValidationError("部分通知不存在或无权限访问")
	}

	// 批量更新Read状态
	result := db.Model(&models.Notification{}).
		Where("id IN ? AND user_id = ? AND is_read = ?", notificationIDs, userID, false).
		Updates(map[string]interface{}{"is_read": true, "read_at": time.Now()})

	if result.Error != nil {
		return newInternalError("批量更新通知状态失败", result.Error)
	}

	// 记录更新数量
	affectedCount := result.RowsAffected
	log.Printf("批量标记为已读完成: UserID=%d, 影响记录数=%d", userID, affectedCount)

	// 清Empty未读数量缓存
	s.clearUnreadCountCache(ctx, userID)
	s.clearNotificationsCache(ctx, userID)

	return nil
}

// BulkDelete 批量删除
func (s *notificationRepository) BulkDelete(ctx context.Context, notificationIDs []uint, userID uint) error {
	db := s.db.WithContext(ctx)
	// 验证参数
	if len(notificationIDs) == 0 {
		return newValidationError("通知ID列表不能为空")
	}

	// 验证User是否存在
	err := checkUserExists(db, userID)
	if err != nil {
		return err
	}

	// 在事务中执行批量删除
	tx := db.Begin()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	// 验证所有Notification的权限 - 确保所有通知都属于该用户且未被删除
	var notifications []models.Notification
	err = tx.Where("id IN ? AND user_id = ? AND deleted_at IS NULL", notificationIDs, userID).Find(&notifications).Error
	if err != nil {
		tx.Rollback()
		return newInternalError("查询通知失败", err)
	}

	// 检查是否有权限问题（User请求了不属于他的NotificationID）
	if len(notifications) != len(notificationIDs) {
		tx.Rollback()
		return newValidationError("部分通知不存在或无权限访问")
	}

	// 批量软删除Notification
	result := tx.Where("id IN ? AND user_id = ?", notificationIDs, userID).Delete(&models.Notification{})
	if result.Error != nil {
		tx.Rollback()
		return newInternalError("批量删除通知失败", result.Error)
	}

	// 提交事务
	if err := tx.Commit().Error; err != nil {
		return newInternalError("提交事务失败", err)
	}

	// 记录删除数量
	affectedCount := result.RowsAffected
	log.Printf("批量删除通知完成: UserID=%d, 影响记录数=%d", userID, affectedCount)

	// 清Empty相关缓存
	s.clearUnreadCountCache(ctx, userID)
	s.clearNotificationsCache(ctx, userID)

	return nil
}

// CreateSystemNotification 创建系统通知
func (s *notificationRepository) CreateSystemNotification(ctx context.Context, userID uint, title, content string, metadata map[string]interface{}) error {
	// 序列化元数据
	var metadataStr string
	if metadata != nil {
		if jsonData, err := json.Marshal(metadata); err == nil {
			metadataStr = string(jsonData)
		}
	}

	// 创建系统Notification
	notification := &models.Notification{
		UserID:   userID,
		Type:     models.NotificationTypeSystem,
		Title:    title,
		Content:  content,
		Metadata: metadataStr,
		Priority: domainnotification.ClampPriority(1), // 系统通知优先级较高
		IsRead:   false,
	}

	return s.createNotificationModel(ctx, notification)
}

// CreatePostNotification 创建帖子相关通知
func (s *notificationRepository) CreatePostNotification(ctx context.Context, userID uint, postID uint, notificationType domainnotification.NotificationType, content string) error {
	db := s.db.WithContext(ctx)
	modelType := toModelNotificationType(notificationType)
	// 验证Post是否存在
	var post models.Post
	if err := db.First(&post, postID).Error; err != nil {
		return newNotFoundError("帖子不存在")
	}

	// 创建Post相关Notification
	notification := &models.Notification{
		UserID:   userID,
		Type:     modelType,
		Title:    "帖子相关通知",
		Content:  content,
		Metadata: fmt.Sprintf(`{"post_id": %d}`, postID),
		Priority: domainnotification.ClampPriority(1), // 默认优先级
		IsRead:   false,
	}

	// 使用 CreateNotification 来创建通知，这样会自动检查用户设置和权限
	return s.createNotificationModel(ctx, notification)
}

// CreateCommentNotification 创建评论相关通知
func (s *notificationRepository) CreateCommentNotification(ctx context.Context, userID uint, commentID uint, postID uint, content string) error {
	db := s.db.WithContext(ctx)
	// 验证评论是否存在
	var comment models.Comment
	if err := db.First(&comment, commentID).Error; err != nil {
		return newNotFoundError("评论不存在")
	}

	// 验证Post是否存在
	var post models.Post
	if err := db.First(&post, postID).Error; err != nil {
		return newNotFoundError("帖子不存在")
	}

	// 创建评论相关Notification
	notification := &models.Notification{
		UserID:   userID,
		Type:     models.NotificationTypeNewComment,
		Title:    "评论相关通知",
		Content:  content,
		Metadata: fmt.Sprintf(`{"comment_id": %d, "post_id": %d}`, commentID, postID),
		Priority: domainnotification.ClampPriority(1), // 默认优先级
		IsRead:   false,
	}

	// 使用 CreateNotification 来创建通知，这样会自动检查用户设置和权限
	return s.createNotificationModel(ctx, notification)
}

// CreateVoteNotification 创建投票相关通知
func (s *notificationRepository) CreateVoteNotification(ctx context.Context, userID uint, relatedID uint, notificationType domainnotification.NotificationType, content string) error {
	db := s.db.WithContext(ctx)
	modelType := toModelNotificationType(notificationType)
	// 验证User是否存在
	if err := checkUserExists(db, userID); err != nil {
		return err
	}

	// 创建投票Notification
	notification := &models.Notification{
		UserID:   userID,
		Type:     modelType,
		Title:    "收到新投票",
		Content:  content,
		Metadata: fmt.Sprintf(`{"related_id": %d}`, relatedID),
		Priority: domainnotification.ClampPriority(2), // 中等优先级
		IsRead:   false,
	}

	return s.createNotificationModel(ctx, notification)
}

// BroadcastNotification 广播通知给所有用户
func (s *notificationRepository) BroadcastNotification(ctx context.Context, title, content string, notificationType domainnotification.NotificationType, metadata map[string]interface{}) error {
	db := s.db.WithContext(ctx)
	// 序列化元数据
	var metadataStr string
	if metadata != nil {
		jsonData, err := json.Marshal(metadata)
		if err != nil {
			return newInternalError("序列化元数据失败", err)
		}
		metadataStr = string(jsonData)
	}

	// 获取所有活跃UserID
	var userIDs []uint
	err := db.Model(&models.User{}).Pluck("id", &userIDs).Error
	if err != nil {
		return newInternalError("获取用户列表失败", err)
	}

	if len(userIDs) == 0 {
		log.Println("没有活跃用户，广播通知跳过")
		return nil
	}

	// 准备Notification数据
	notifications := make([]models.Notification, 0, len(userIDs))
	for _, userID := range userIDs {
		notification := models.Notification{
			UserID:   userID,
			Type:     toModelNotificationType(notificationType),
			Title:    title,
			Content:  content,
			Metadata: metadataStr,
			Priority: domainnotification.ClampPriority(3), // 广播通知通常优先级较高
			IsRead:   false,
		}
		notifications = append(notifications, notification)
	}

	// 批量插入Notification记录
	if err := db.CreateInBatches(notifications, 100).Error; err != nil {
		return newInternalError("批量创建通知记录失败", err)
	}

	log.Printf("广播通知创建完成: 总用户数=%d, 通知数=%d", len(userIDs), len(notifications))

	// 清理所有User的缓存并触发异步推送 (通过单独发送推送事件或直接调用)
	for i := range notifications {
		notification := &notifications[i]
		userID := notification.UserID

		s.clearUnreadCountCache(ctx, userID)
		s.clearNotificationsCache(ctx, userID)

		notificationCopy := *notification
		s.launchAsyncTask(ctx, "broadcast_push_notification", func(taskCtx context.Context) error {
			return s.pushRealtimeNotification(taskCtx, &notificationCopy)
		}, zap.Uint("notification_id", notification.ID), zap.Uint("user_id", userID))
	}

	return nil
}

// BroadcastToUsers 向指定用户列表广播通知
func (s *notificationRepository) BroadcastToUsers(ctx context.Context, userIDs []uint, title, content string, notificationType domainnotification.NotificationType) error {
	db := s.db.WithContext(ctx)
	modelType := toModelNotificationType(notificationType)
	// 验证参数
	if len(userIDs) == 0 {
		return newValidationError("用户ID列表不能为空")
	}

	// 验证User列表中的所有User是否都存在
	var existingUsers []models.User
	err := db.Where("id IN ?", userIDs).Find(&existingUsers).Error
	if err != nil {
		return newInternalError("查询用户列表失败", err)
	}

	// 检查是否有不存在的UserID
	if len(existingUsers) != len(userIDs) {
		return newValidationError("部分用户不存在")
	}

	// 验证每个UserID是否都在查询结果中
	existingUserMap := make(map[uint]bool)
	for _, user := range existingUsers {
		existingUserMap[user.ID] = true
	}

	for _, userID := range userIDs {
		if !existingUserMap[userID] {
			return newValidationError("部分用户不存在")
		}
	}

	// 准备Notification数据
	notifications := make([]models.Notification, 0, len(userIDs))
	for _, userID := range userIDs {
		notification := models.Notification{
			UserID:   userID,
			Type:     modelType,
			Title:    title,
			Content:  content,
			Priority: domainnotification.ClampPriority(3), // 广播通知通常优先级较高
			IsRead:   false,
		}
		notifications = append(notifications, notification)
	}

	// 批量插入Notification记录
	if err := db.CreateInBatches(notifications, 100).Error; err != nil {
		return newInternalError("批量创建通知记录失败", err)
	}

	log.Printf("指定用户广播通知创建完成: 总用户数=%d", len(userIDs))

	// 清理相关User的缓存并触发异步推送
	for i := range notifications {
		notification := &notifications[i]
		userID := notification.UserID
		s.clearUnreadCountCache(ctx, userID)
		s.clearNotificationsCache(ctx, userID)

		notificationCopy := *notification
		s.launchAsyncTask(ctx, "broadcast_users_push_notification", func(taskCtx context.Context) error {
			return s.pushRealtimeNotification(taskCtx, &notificationCopy)
		}, zap.Uint("notification_id", notification.ID), zap.Uint("user_id", userID))
	}

	return nil
}

// GetNotificationSettings 获取用户通知设置
func (s *notificationRepository) GetNotificationSettings(ctx context.Context, userID uint) (map[string]bool, error) {
	db := s.db.WithContext(ctx)
	var user models.User
	err := db.First(&user, userID).Error
	if err != nil {
		return nil, newInternalError("获取用户失败", err)
	}

	settings := make(map[string]bool)

	// 系统Notification设置
	settings["system_notifications"] = user.NotificationSettings.SystemNotifications
	settings["welcome_notifications"] = user.NotificationSettings.WelcomeNotifications
	settings["moderation_notifications"] = user.NotificationSettings.ModerationNotifications

	// 社交Notification设置
	settings["new_post_notifications"] = user.NotificationSettings.NewPostNotifications
	settings["new_comment_notifications"] = user.NotificationSettings.NewCommentNotifications
	settings["post_vote_notifications"] = user.NotificationSettings.PostVoteNotifications
	settings["comment_vote_notifications"] = user.NotificationSettings.CommentVoteNotifications

	// 邮件Notification设置
	settings["email_notifications"] = user.NotificationSettings.EmailNotifications
	settings["email_digest"] = user.NotificationSettings.EmailDigest

	// 推送Notification设置
	settings["push_notifications"] = user.NotificationSettings.PushNotifications
	settings["sound_enabled"] = user.NotificationSettings.SoundEnabled
	settings["vibration_enabled"] = user.NotificationSettings.VibrationEnabled

	// 静默时间设置
	settings["quiet_hours_enabled"] = user.NotificationSettings.QuietHoursEnabled

	return settings, nil
}

// UpdateNotificationSettings 更新用户通知设置
func (s *notificationRepository) UpdateNotificationSettings(ctx context.Context, userID uint, settings map[string]bool) error {
	if len(settings) == 0 {
		return nil
	}

	db := s.db.WithContext(ctx)

	// Optimization: Direct mapping of valid settings keys to DB column names.
	// This avoids a full 'SELECT * FROM users WHERE id = ?' and an expensive 'UPDATE users SET <all_columns> WHERE id = ?' (db.Save)
	updates := make(map[string]interface{}, len(settings))
	for key, value := range settings {
		switch key {
		case "system_notifications", "welcome_notifications", "moderation_notifications",
			"new_post_notifications", "new_comment_notifications", "post_vote_notifications",
			"comment_vote_notifications", "email_notifications", "email_digest",
			"push_notifications", "sound_enabled", "vibration_enabled", "quiet_hours_enabled":
			updates[key] = value
		}
	}

	if len(updates) == 0 {
		return nil
	}

	// 只更新用户对应的配置字段
	result := db.Model(&models.User{}).Where("id = ?", userID).Updates(updates)
	if result.Error != nil {
		return newInternalError("保存通知设置失败", result.Error)
	}
	if result.RowsAffected == 0 {
		return newInternalError("获取用户失败", gorm.ErrRecordNotFound)
	}

	return nil
}

// DeleteOldNotifications 删除过期通知
func (s *notificationRepository) DeleteOldNotifications(ctx context.Context, days int) error {
	db := s.db.WithContext(ctx)
	if days <= 0 {
		return newValidationError("天数必须大于0")
	}

	// 计算过期时间点
	expirationTime := time.Now().AddDate(0, 0, -days)

	// 首先查询需要删除的Notification数量（用于统计）
	var countBefore int64
	err := db.Model(&models.Notification{}).Where("created_at < ?", expirationTime).Count(&countBefore).Error
	if err != nil {
		return newInternalError("查询过期通知数量失败", err)
	}

	if countBefore == 0 {
		log.Printf("没有过期通知需要删除（%d天前）", days)
		return nil
	}

	// 物理删除过期Notification（软删除使用Unscoped()）
	result := db.Unscoped().Where("created_at < ?", expirationTime).Delete(&models.Notification{})

	if result.Error != nil {
		return newInternalError("删除过期通知失败", result.Error)
	}

	// 记录清理统计
	log.Printf("过期通知清理完成: 天数=%d, 删除记录数=%d", days, result.RowsAffected)

	// 清理所有User的缓存（因为Notification总数可能变化）
	// 获取所有UserID并清理缓存
	var userIDs []uint
	err = db.Model(&models.User{}).Pluck("id", &userIDs).Error
	if err != nil {
		log.Printf("获取用户列表用于清理缓存失败: %v", err)
		// 即使失败也继续，不影响主要功能
	} else {
		for _, userID := range userIDs {
			s.clearUnreadCountCache(ctx, userID)
			s.clearNotificationsCache(ctx, userID)
		}
	}

	return nil
}

// GetNotificationStats 获取用户通知统计
func (s *notificationRepository) GetNotificationStats(ctx context.Context, userID uint) (map[string]int64, error) {
	db := s.db.WithContext(ctx)
	var total, unread int64

	// 获取总Notification数
	if err := db.Model(&models.Notification{}).Where("user_id = ?", userID).Count(&total).Error; err != nil {
		return nil, err
	}

	// 获取未读Notification数
	if err := db.Model(&models.Notification{}).Where("user_id = ? AND is_read = false", userID).Count(&unread).Error; err != nil {
		return nil, err
	}

	stats := map[string]int64{
		"total":  total,
		"unread": unread,
	}

	return stats, nil
}

// =============================================================================
// 辅助方法
// =============================================================================

// clearUnreadCountCache 清理未读数量缓存
func (s *notificationRepository) clearUnreadCountCache(ctx context.Context, userID uint) {
	ctx = contextOrBackground(ctx)
	cacheKey := fmt.Sprintf("notification:unread:%d", userID)
	if err := s.cache.Delete(ctx, cacheKey); err != nil {
		log.Printf("清理未读数量缓存失败: %v", err)
	}
}

// preparePushMessage 准备推送消息
func (s *notificationRepository) preparePushMessage(notification *models.Notification) ports.PushMessage {
	// 序列化元数据
	var metadata map[string]interface{}
	if notification.Metadata != "" {
		if err := json.Unmarshal([]byte(notification.Metadata), &metadata); err != nil {
			log.Printf("解析通知元数据失败: %v", err)
			metadata = make(map[string]interface{})
		}
	} else {
		metadata = make(map[string]interface{})
	}

	// 添加Notification基本信息到元数据
	metadata["notification_id"] = notification.ID
	metadata["type"] = notification.Type
	metadata["priority"] = notification.Priority
	metadata["created_at"] = notification.CreatedAt.UnixMilli() // 使用毫秒时间戳

	return ports.PushMessage{
		Type:      "notification",
		To:        notification.UserID,
		Content:   notification.Content,
		Timestamp: time.Now().UnixMilli(),
		Data:      metadata,
	}
}

// pushRealtimeNotification 推送实时通知
// 推送成功后会标记 is_pushed = true，用户不在线时保持 is_pushed = false（待推送）
func (s *notificationRepository) pushRealtimeNotification(ctx context.Context, notification *models.Notification) error {
	ctx = contextOrBackground(ctx)
	if s.pushProvider == nil {
		log.Printf("WebSocket管理器不可用，跳过实时推送")
		return nil
	}

	// 检查User是否Online
	if !s.pushProvider.IsUserOnlineWithContext(ctx, notification.UserID) {
		log.Printf("用户 %d 不在线，通知 %d 待推送（is_pushed=false）", notification.UserID, notification.ID)
		return nil // is_pushed 保持 false，等待用户上线后推送
	}

	pushMessage := s.preparePushMessage(notification)

	// 发送Message
	if success := s.pushProvider.SendToUserWithContext(ctx, notification.UserID, pushMessage); success {
		log.Printf("实时通知推送成功: 用户 %d, 通知 %d", notification.UserID, notification.ID)

		// 标记为已推送
		if err := s.db.Model(&models.Notification{}).Where("id = ?", notification.ID).Update("is_pushed", true).Error; err != nil {
			return fmt.Errorf("更新通知推送状态失败: %w", err)
		}
	} else {
		return fmt.Errorf("实时通知推送失败: user=%d notification=%d", notification.UserID, notification.ID)
	}
	return nil
}

// batchPushNotifications 批量推送通知
func (s *notificationRepository) batchPushNotifications(ctx context.Context, userID uint, notifications []models.Notification) error {
	ctx = contextOrBackground(ctx)
	if s.pushProvider == nil {
		return nil
	}

	// 检查User是否Online (batch check)
	if !s.pushProvider.IsUserOnlineWithContext(ctx, userID) {
		log.Printf("用户 %d 不在线，跳过批量推送", userID)
		return nil
	}

	var pushedIDs []uint
	for _, notification := range notifications {
		pushMessage := s.preparePushMessage(&notification)
		if success := s.pushProvider.SendToUserWithContext(ctx, userID, pushMessage); success {
			log.Printf("实时通知批量推送成功: 用户 %d, 通知 %d", userID, notification.ID)
			pushedIDs = append(pushedIDs, notification.ID)
		} else {
			log.Printf("实时通知批量推送失败: user=%d notification=%d", userID, notification.ID)
		}
	}

	// 批量更新推送状态
	if len(pushedIDs) > 0 {
		if err := s.db.WithContext(ctx).Model(&models.Notification{}).Where("id IN ?", pushedIDs).Update("is_pushed", true).Error; err != nil {
			return fmt.Errorf("批量更新通知推送状态失败: %w", err)
		}
	}

	return nil
}

// PushPendingNotifications 推送用户的待推送通知（用户上线时调用）
func (s *notificationRepository) PushPendingNotifications(ctx context.Context, userID uint) error {
	db := s.db.WithContext(ctx)
	// 获取未推送且未读的Notification，限制数量防止阻塞
	var pending []models.Notification
	err := db.Where("user_id = ? AND is_pushed = ? AND is_read = ?", userID, false, false).
		Order("created_at DESC").
		Limit(50).
		Find(&pending).Error

	if err != nil {
		return newInternalError("获取待推送通知失败", err)
	}

	if len(pending) == 0 {
		return nil
	}

	log.Printf("用户 %d 上线，开始推送 %d 条待推送通知", userID, len(pending))

	// 异步批量推送
	s.launchAsyncTask(ctx, "push_pending_notifications_batch", func(taskCtx context.Context) error {
		return s.batchPushNotifications(taskCtx, userID, pending)
	}, zap.Uint("user_id", userID), zap.Int("count", len(pending)))

	return nil
}

// getUnreadCountFromCache 从缓存获取未读数量
func (s *notificationRepository) getUnreadCountFromCache(ctx context.Context, userID uint) (int64, bool) {
	ctx = contextOrBackground(ctx)
	cacheKey := s.keyBuilder.Build(cache.NotificationUnreadKey, strconv.Itoa(int(userID)))
	var count int64
	if err := s.cache.Get(ctx, cacheKey, &count); err == nil {
		return count, true
	}
	return 0, false
}

// setUnreadCountToCache 设置未读数量到缓存
func (s *notificationRepository) setUnreadCountToCache(ctx context.Context, userID uint, count int64) {
	ctx = contextOrBackground(ctx)
	cacheKey := s.keyBuilder.Build(cache.NotificationUnreadKey, strconv.Itoa(int(userID)))
	if err := s.cache.Set(ctx, cacheKey, count, ttlNotificationUnread); err != nil {
		logger.Warn("设置未读数量缓存失败", zap.Error(err), zap.Uint("user_id", userID))
	}
}

// getNotificationsFromCache 从缓存获取通知列表
func (s *notificationRepository) getNotificationsFromCache(ctx context.Context, userID uint, page, limit int) ([]models.Notification, int64, bool) {
	ctx = contextOrBackground(ctx)
	cacheKey := s.keyBuilder.Build(cache.NotificationListKey, strconv.Itoa(int(userID)), strconv.Itoa(page), strconv.Itoa(limit))
	var result cachedNotificationList
	if err := s.cache.Get(ctx, cacheKey, &result); err == nil {
		return result.Notifications, result.Total, true
	}
	return nil, 0, false
}

// setNotificationsToCache 设置通知列表到缓存
func (s *notificationRepository) setNotificationsToCache(ctx context.Context, userID uint, page, limit int, notifications []models.Notification, total int64) {
	ctx = contextOrBackground(ctx)
	cacheKey := s.keyBuilder.Build(cache.NotificationListKey, strconv.Itoa(int(userID)), strconv.Itoa(page), strconv.Itoa(limit))
	result := cachedNotificationList{
		Notifications: notifications,
		Total:         total,
	}
	if err := s.cache.Set(ctx, cacheKey, result, ttlNotificationList); err != nil {
		logger.Warn("设置通知列表缓存失败", zap.Error(err), zap.Uint("user_id", userID))
	}
}

// clearNotificationsCache 清理用户的通知缓存
func (s *notificationRepository) clearNotificationsCache(ctx context.Context, userID uint) {
	ctx = contextOrBackground(ctx)

	// 优化：不再使用 DeleteByPattern (SCAN)，避免阻塞 Redis
	// 仅清理第一页最常用的 limit 组合，其余页靠 TTL 自然过期
	// 这是性能与实时性的平衡折中
	commonLimits := []int{10, 20, 50}
	var keysToDelete []string
	for _, limit := range commonLimits {
		cacheKey := s.keyBuilder.Build(cache.NotificationListKey, strconv.Itoa(int(userID)), "1", strconv.Itoa(limit))
		keysToDelete = append(keysToDelete, cacheKey)
	}

	if err := s.cache.DeleteMultiple(ctx, keysToDelete); err != nil {
		logger.Warn("清理通知列表缓存失败", zap.Error(err), zap.Uint("user_id", userID))
	}

	// 清理未读数量缓存（精确key）
	unreadKey := s.keyBuilder.Build(cache.NotificationUnreadKey, strconv.Itoa(int(userID)))
	if err := s.cache.Delete(ctx, unreadKey); err != nil {
		logger.Warn("清理未读数量缓存失败", zap.Error(err), zap.Uint("user_id", userID))
	}
}
