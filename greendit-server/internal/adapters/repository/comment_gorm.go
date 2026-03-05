// Package repository 评论数据访问实现
package repository

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"time"

	"greendit-server/internal/asyncx"
	domaincomment "greendit-server/internal/domain/comment"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/infra/queue"
	"greendit-server/internal/models"
	"greendit-server/internal/ports"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// commentRepository 评论仓储的具体实现
type commentRepository struct {
	db                *gorm.DB
	cache             cache.CacheService
	keyBuilder        *cache.CacheKeyBuilder
	notificationRepo  ports.NotificationRepository              // 用于同步通知降级
	queueService      queue.QueueService                        // 用于发布 bot 提及事件
	botMentionHandler func(ctx context.Context, commentID uint) // 队列不可用时的降级回调
}

// toCommentView 将数据库评论模型转换为领域层评论视图，包含用户投票状态
func toCommentView(comment models.Comment, userVote int) domaincomment.View {
	view := domaincomment.View{
		ID:         comment.ID,
		Content:    comment.Content,
		Score:      comment.Score,
		Depth:      comment.Depth,
		Upvotes:    comment.Upvotes,
		Downvotes:  comment.Downvotes,
		UserVote:   userVote,
		UserID:     comment.UserID,
		PostID:     comment.PostID,
		ParentID:   comment.ParentID,
		IsEdited:   comment.IsEdited,
		IsDeleted:  comment.IsDeleted,
		IsBotReply: comment.IsBotReply,
		CreatedAt:  comment.CreatedAt,
		UpdatedAt:  comment.UpdatedAt,
	}

	if comment.User != nil {
		view.User = &domaincomment.UserSummary{
			ID:         comment.User.ID,
			Username:   comment.User.Username,
			Avatar:     comment.User.Avatar,
			Karma:      comment.User.Karma,
			IsVerified: comment.User.IsVerified,
			IsBot:      comment.User.IsBot,
		}
	}

	if comment.Post != nil {
		view.Post = &domaincomment.PostSummary{
			ID:    comment.Post.ID,
			Title: comment.Post.Title,
		}
	}

	return view
}

// NewCommentRepository 创建新的评论仓储实例
func NewCommentRepository(db *gorm.DB, cacheService cache.CacheService, notificationRepo ports.NotificationRepository, queueService queue.QueueService, botMentionHandler func(ctx context.Context, commentID uint)) ports.CommentRepository {
	return &commentRepository{
		db:                db,
		cache:             cacheService,
		keyBuilder:        cache.NewCacheKeyBuilder("greendit"),
		notificationRepo:  notificationRepo,
		queueService:      queueService,
		botMentionHandler: botMentionHandler,
	}
}

// launchAsyncTask 启动异步任务，用于评论相关的后台处理
func (s *commentRepository) launchAsyncTask(ctx context.Context, taskName string, task func(context.Context) error, fields ...zap.Field) {
	asyncx.Launch(ctx, "comment_repository."+taskName, asyncTaskTTL, task, fields...)
}

// CreateComment 创建新评论
func (s *commentRepository) CreateComment(ctx context.Context, input domaincomment.CreateInput) (uint, error) {
	db := s.db.WithContext(ctx)
	comment := &models.Comment{
		Content:  input.Content,
		UserID:   input.UserID,
		PostID:   input.PostID,
		ParentID: input.ParentID,
	}
	var parentComment *models.Comment

	// 验证Post是否存在
	post, err := validatePostExists(s.db, comment.PostID)
	if err != nil {
		return 0, err
	}

	// 验证User是否存在
	user, err := validateUserExists(s.db, comment.UserID)
	if err != nil {
		return 0, err
	}

	// 如果是回复评论，验证父评论是否存在且属于同一Post
	if comment.ParentID != nil {
		parentComment, err = validateCommentExists(s.db, *comment.ParentID)
		if err != nil {
			return 0, err
		}
		if parentComment.PostID != comment.PostID {
			return 0, newValidationError("父评论与当前帖子不匹配")
		}
	}

	// 计算评论深度（领域层）
	domainEntity := &domaincomment.Comment{ParentID: comment.ParentID, Content: comment.Content, PostID: comment.PostID, UserID: comment.UserID}
	if comment.ParentID == nil {
		domainEntity.ResetDepth()
	} else {
		if err := domainEntity.ApplyParentDepth(parentComment.Depth); err != nil {
			return 0, newValidationError(err.Error())
		}
	}
	comment.Depth = domainEntity.Depth

	// 设置默认值
	now := time.Now()
	comment.CreatedAt = now
	comment.UpdatedAt = now
	comment.Score = 0
	comment.IsDeleted = false

	// 在事务中执行创建操作
	err = executeInTransaction(db, func(tx *gorm.DB) error {
		// 创建评论
		if err := tx.Create(comment).Error; err != nil {
			serviceErr := newInternalError("创建评论失败", err).WithContext("create_comment", comment.UserID, comment.PostID)
			serviceErr.LogError()
			return serviceErr
		}

		// 更新Post评论计数和最后评论时间
		if err := tx.Model(post).Updates(map[string]interface{}{
			"comment_count":   gorm.Expr("comment_count + 1"),
			"last_comment_at": &now,
		}).Error; err != nil {
			serviceErr := newInternalError("更新帖子评论计数失败", err).WithContext("create_comment", comment.UserID, comment.PostID)
			serviceErr.LogError()
			return serviceErr
		}

		// 更新User评论计数
		if err := tx.Model(user).UpdateColumn("comment_count", gorm.Expr("comment_count + 1")).Error; err != nil {
			serviceErr := newInternalError("更新用户评论计数失败", err).WithContext("create_comment", comment.UserID, comment.PostID)
			serviceErr.LogError()
			return serviceErr
		}

		return nil
	})

	if err != nil {
		return 0, err
	}

	s.notifyCommentCreated(context.WithoutCancel(ctx), post.UserID, comment, post.Title)

	// 检测 @bot 提及并发布到队列
	s.checkAndPublishBotMention(context.WithoutCancel(ctx), comment)

	// 事务成功后，清除相关缓存
	if s.cache != nil {
		postID := comment.PostID
		s.launchAsyncTask(ctx, "create_comment_cache_cleanup", func(taskCtx context.Context) error {
			// 清除Post详情缓存（更新评论数）
			postDetailKey := s.keyBuilder.GetPostDetailKey(postID)
			if err := s.cache.Delete(taskCtx, postDetailKey); err != nil {
				return err
			}
			return nil
		}, zap.Uint("post_id", postID))
	}

	return comment.ID, nil
}

// notifyCommentCreated 异步发送评论创建通知给帖子作者或父评论作者
func (s *commentRepository) notifyCommentCreated(ctx context.Context, postAuthorID uint, comment *models.Comment, postTitle string) {
	if s.notificationRepo == nil || comment == nil {
		return
	}
	s.launchAsyncTask(ctx, "notify_comment_created", func(taskCtx context.Context) error {
		notifyUserID, notificationType := s.determineNotificationTarget(postAuthorID, comment.UserID, comment.PostID, comment.ParentID)
		if notifyUserID == 0 {
			return nil
		}

		return s.notificationRepo.CreateCommentNotificationSync(taskCtx, comment.UserID, notifyUserID, comment.ID, comment.PostID, comment.ParentID, comment.Content, postTitle, notificationType)
	}, zap.Uint("comment_id", comment.ID))
}

// determineNotificationTarget 确定通知的接收者和类型
func (s *commentRepository) determineNotificationTarget(postAuthorID, commenterID, postID uint, parentID *uint) (uint, string) {
	// 不要给自己发Notification
	if postAuthorID == commenterID && parentID == nil {
		return 0, ""
	}

	notifyUserID := postAuthorID
	notificationType := "post_comment"

	if parentID != nil {
		var parentComment models.Comment
		if err := s.db.Select("user_id").First(&parentComment, *parentID).Error; err == nil {
			if parentComment.UserID != commenterID {
				notifyUserID = parentComment.UserID
				notificationType = "comment_reply"
			} else if postAuthorID == commenterID {
				return 0, "" // 回复自己的评论且自己是帖子作者
			}
		}
	}

	return notifyUserID, notificationType
}

// botMentionRegex 检测 @用户名 的正则
var botMentionRegex = regexp.MustCompile(`@(\w+)`)

// checkAndPublishBotMention 检测评论中的 @bot 提及并发布事件
func (s *commentRepository) checkAndPublishBotMention(ctx context.Context, comment *models.Comment) {
	if comment == nil {
		return
	}

	// 正则检测评论Content是否包含 @用户名
	mentions := botMentionRegex.FindAllStringSubmatch(comment.Content, -1)
	if len(mentions) == 0 {
		return
	}

	// 检查评论作者是否为 bot（避免 bot 触发 bot）
	var user models.User
	if err := s.db.Select("is_bot").First(&user, comment.UserID).Error; err == nil && user.IsBot {
		return
	}

	// 检查提及的User中是否有 bot
	usernames := make([]string, 0, len(mentions))
	for _, m := range mentions {
		if len(m) > 1 {
			usernames = append(usernames, m[1])
		}
	}

	var botCount int64
	s.db.Model(&models.User{}).Where("username IN ? AND is_bot = true", usernames).Count(&botCount)
	if botCount == 0 {
		return
	}

	// 发布到队列
	msg := &queue.QueueMessage{
		Type:    queue.MessageTypeBotMention,
		Version: 1,
		Data: map[string]interface{}{
			"comment_id": comment.ID,
			"post_id":    comment.PostID,
			"user_id":    comment.UserID,
		},
	}

	if s.queueService != nil && s.queueService.IsConnected() {
		if err := s.queueService.SendMessage("system.bot_mentions", msg); err != nil {
			logger.Error("发布 bot 提及事件失败，降级为同步处理", zap.Error(err), zap.Uint("comment_id", comment.ID))
		} else {
			return // 发布成功
		}
	}

	// 降级：无队列或发布失败时，通过回调异步处理
	if s.botMentionHandler != nil {
		commentID := comment.ID
		s.launchAsyncTask(ctx, "bot_mention_fallback", func(taskCtx context.Context) error {
			s.botMentionHandler(taskCtx, commentID)
			return nil
		}, zap.Uint("comment_id", commentID))
	} else {
		logger.Warn("Bot 提及事件无法处理：队列不可用且无降级回调", zap.Uint("comment_id", comment.ID))
	}
}

// GetCommentByID 根据ID获取评论
func (s *commentRepository) GetCommentByID(ctx context.Context, id uint) (*domaincomment.View, error) {
	db := s.db.WithContext(ctx)
	var comment models.Comment
	err := db.
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, username, avatar, karma, is_verified")
		}).
		Preload("Post", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, title")
		}).
		First(&comment, id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newNotFoundError("评论不存在")
		}
		serviceErr := newInternalError("查询评论时发生错误", err).WithContext("get_comment_by_id", 0, id)
		serviceErr.LogError()
		return nil, serviceErr
	}

	view := toCommentView(comment, 0)
	return &view, nil
}

// GetCommentsByPostID 获取帖子的评论列表
func (s *commentRepository) GetCommentsByPostID(ctx context.Context, postID uint, page, limit int) ([]domaincomment.View, int64, error) {
	db := s.db.WithContext(ctx)
	// 验证Post是否存在
	post, err := validatePostExists(s.db, postID)
	if err != nil {
		return nil, 0, err
	}

	// 直接查询评论
	var comments []models.Comment
	var total int64
	offset := (page - 1) * limit

	// 构建查询
	query := db.Model(&models.Comment{}).Where("post_id = ? AND is_deleted = false", postID)

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		serviceErr := newInternalError("查询评论总数失败", err).WithContext("get_comments_by_post_id", 0, postID)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	// 获取评论数据
	err = query.
		// OPTIMIZATION: Select specific columns to reduce payload size
		Select("id, content, score, depth, upvotes, downvotes, user_id, post_id, parent_id, is_edited, is_deleted, created_at, updated_at").
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, username, avatar, karma, is_verified")
		}).
		Order("score DESC, created_at ASC").
		Limit(limit).Offset(offset).
		Find(&comments).Error

	if err != nil {
		serviceErr := newInternalError("查询评论列表失败", err).WithContext("get_comments_by_post_id", 0, postID)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	// Optimization: Manually attach the already fetched post to avoid N+1 query
	views := make([]domaincomment.View, len(comments))
	for i, comment := range comments {
		comments[i].Post = post
		views[i] = toCommentView(comment, 0)
	}

	return views, total, nil
}

// GetCommentsByPostIDWithQuery 获取帖子的评论列表(支持查询参数)
func (s *commentRepository) GetCommentsByPostIDWithQuery(ctx context.Context, postID uint, page, limit int, orderBy, orderDirection, search string, viewerID *uint) ([]domaincomment.View, int64, error) {
	db := s.db.WithContext(ctx)
	// 验证Post是否存在
	post, err := validatePostExists(s.db, postID)
	if err != nil {
		return nil, 0, err
	}

	// 直接查询评论
	var comments []models.Comment
	var total int64
	offset := (page - 1) * limit

	// 构建查询
	query := db.Model(&models.Comment{}).Where("post_id = ? AND is_deleted = false", postID)

	// 添加搜索条件
	if search != "" {
		query = query.Where("content LIKE ?", "%"+search+"%")
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		serviceErr := newInternalError("查询评论总数失败", err).WithContext("get_comments_by_post_id_with_query", 0, postID)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	// 构建排序条件
	orderClause := "score DESC, created_at ASC" // 默认排序
	if orderBy != "" {
		// 验证排序字段（白名单机制）
		allowedFields := map[string]bool{
			"created_at": true,
			"score":      true,
			"updated_at": true,
			"id":         true,
		}

		validOrderBy := ValidateOrderBy(orderBy, allowedFields)
		if validOrderBy != "" {
			orderDir := "ASC"
			if orderDirection != "" {
				if orderDirection == "desc" {
					orderDir = "DESC"
				}
			}
			orderClause = validOrderBy + " " + orderDir
		}
	}

	// 获取评论数据
	err = query.
		Select("id, content, score, depth, upvotes, downvotes, user_id, post_id, parent_id, is_edited, is_deleted, created_at, updated_at").
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, username, avatar, karma, is_verified")
		}).
		Order(orderClause).
		Limit(limit).Offset(offset).
		Find(&comments).Error

	if err != nil {
		serviceErr := newInternalError("查询评论列表失败", err).WithContext("get_comments_by_post_id_with_query", 0, postID)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	// 获取投票状态
	voteStatus := make(map[uint]int)
	if viewerID != nil && len(comments) > 0 {
		commentIDs := make([]uint, len(comments))
		for i, c := range comments {
			commentIDs[i] = c.ID
		}
		status, err := s.BatchCheckCommentsVoteStatus(ctx, *viewerID, commentIDs)
		if err != nil {
			logger.Warn("Failed to check vote status for comments", zap.Error(err))
			// 即使失败也继续，投票状态将为0
		} else {
			voteStatus = status
		}
	}

	// 转换为DTO
	commentViews := make([]domaincomment.View, len(comments))
	for i, comment := range comments {
		// Optimization: Manually attach the already fetched post to avoid N+1 query
		comment.Post = post
		userVote := voteStatus[comment.ID] // 默认为0
		commentViews[i] = toCommentView(comment, userVote)
	}

	return commentViews, total, nil
}

// BatchCheckCommentsVoteStatus 批量检查多个评论的投票状态
func (s *commentRepository) BatchCheckCommentsVoteStatus(ctx context.Context, userID uint, commentIDs []uint) (map[uint]int, error) {
	result := make(map[uint]int, len(commentIDs))

	// 初始化所有为0（未投票）
	for _, id := range commentIDs {
		result[id] = 0
	}

	if len(commentIDs) == 0 {
		return result, nil
	}

	var missingCommentIDs []uint

	// 1. 尝试从缓存批量获取
	if s.cache != nil {
		keys := make([]string, len(commentIDs))
		keyToCommentID := make(map[string]uint, len(commentIDs))

		for i, commentID := range commentIDs {
			// 缓存 key 格式需与 VoteRepository 一致：prefix:vote:comment:userID:commentID
			key := s.keyBuilder.Build(cache.VoteKey, "comment", strconv.Itoa(int(userID)), strconv.Itoa(int(commentID)))
			keys[i] = key
			keyToCommentID[key] = commentID
		}

		cachedVotes, err := s.cache.GetMultiple(contextOrBackground(ctx), keys)
		if err == nil {
			// 处理缓存命中
			for key, val := range cachedVotes {
				if commentID, ok := keyToCommentID[key]; ok {
					switch v := val.(type) {
					case float64:
						result[commentID] = int(v)
					case int:
						result[commentID] = v
					case int64:
						result[commentID] = int(v)
					}
				}
			}

			// 找出缓存未命中的ID
			for _, key := range keys {
				if _, found := cachedVotes[key]; !found {
					if commentID, ok := keyToCommentID[key]; ok {
						missingCommentIDs = append(missingCommentIDs, commentID)
					}
				}
			}
		} else {
			logger.Warn("Failed to batch get vote status from cache", zap.Error(err))
			missingCommentIDs = commentIDs
		}
	} else {
		missingCommentIDs = commentIDs
	}

	// 2. 查询数据库获取缺失项
	if len(missingCommentIDs) > 0 {
		db := s.db.WithContext(ctx)

		var votes []models.Vote
		// Optimization: Select only required fields to avoid over-fetching
		err := db.Select("comment_id, is_upvote").Where("user_id = ? AND comment_id IN (?)", userID, missingCommentIDs).Find(&votes).Error
		if err != nil {
			return nil, err
		}

		dbHits := make(map[uint]int)
		for _, vote := range votes {
			if vote.CommentID != nil {
				val := -1
				if vote.IsUpvote {
					val = 1
				}
				result[*vote.CommentID] = val
				dbHits[*vote.CommentID] = val
			}
		}

		// 3. 异步回填缓存
		if s.cache != nil {
			items := make(map[string]interface{})
			for _, commentID := range missingCommentIDs {
				val := 0
				if v, ok := dbHits[commentID]; ok {
					val = v
				}
				key := s.keyBuilder.Build(cache.VoteKey, "comment", strconv.Itoa(int(userID)), strconv.Itoa(int(commentID)))
				items[key] = val
			}

			if len(items) > 0 {
				go func() {
					if err := s.cache.SetMultiple(contextOrBackground(nil), items, ttlVoteStatus); err != nil {
						logger.Warn("Failed to populate vote status cache", zap.Error(err))
					}
				}()
			}
		}
	}

	return result, nil
}

// UpdateComment 更新评论
func (s *commentRepository) UpdateComment(ctx context.Context, commentID uint, userID uint, content string) error {
	db := s.db.WithContext(ctx)
	// 验证评论所有权
	_, err := validateCommentOwnership(db, commentID, userID)
	if err != nil {
		return err
	}

	// 更新评论
	updates := map[string]interface{}{
		"content":    content,
		"updated_at": time.Now(),
	}

	if err := db.Model(&models.Comment{}).Where("id = ?", commentID).Updates(updates).Error; err != nil {
		serviceErr := newInternalError("更新评论失败", err).WithContext("update_comment", userID, commentID)
		serviceErr.LogError()
		return serviceErr
	}

	return nil
}

// DeleteComment 删除评论（软删除）
func (s *commentRepository) DeleteComment(ctx context.Context, commentID uint, userID uint) error {
	db := s.db.WithContext(ctx)
	// 验证评论所有权
	_, err := validateCommentOwnership(db, commentID, userID)
	if err != nil {
		return err
	}

	var comment *models.Comment
	// 在事务中执行删除操作
	err = executeInTransaction(db, func(tx *gorm.DB) error {
		// 获取评论信息用于更新计数
		var err error
		comment, err = validateCommentExists(tx, commentID)
		if err != nil {
			return err
		}

		// 软删除评论（标记为已删除）
		now := time.Now()
		if err := tx.Model(comment).Updates(map[string]interface{}{
			"is_deleted": true,
			"deleted_at": &now,
			"content":    "[此评论已被删除]",
			"updated_at": now,
		}).Error; err != nil {
			serviceErr := newInternalError("删除评论失败", err).WithContext("delete_comment", userID, commentID)
			serviceErr.LogError()
			return serviceErr
		}

		// 更新Post评论计数
		if err := tx.Model(&models.Post{}).
			Where("id = ?", comment.PostID).
			UpdateColumn("comment_count", gorm.Expr("CASE WHEN comment_count > 0 THEN comment_count - 1 ELSE 0 END")).Error; err != nil {
			serviceErr := newInternalError("更新帖子评论计数失败", err).WithContext("delete_comment", userID, commentID)
			serviceErr.LogError()
			return serviceErr
		}

		// 更新User评论计数
		if err := tx.Model(&models.User{}).
			Where("id = ?", comment.UserID).
			UpdateColumn("comment_count", gorm.Expr("CASE WHEN comment_count > 0 THEN comment_count - 1 ELSE 0 END")).Error; err != nil {
			serviceErr := newInternalError("更新用户评论计数失败", err).WithContext("delete_comment", userID, commentID)
			serviceErr.LogError()
			return serviceErr
		}

		return nil
	})

	// 事务成功后，清除相关缓存
	if err == nil && s.cache != nil {
		postID := comment.PostID
		s.launchAsyncTask(ctx, "delete_comment_cache_cleanup", func(taskCtx context.Context) error {
			// 1. 清除被删除评论所属帖子的详情缓存（更新评论数）
			// 注意：这里需要获取 comment.PostID，由于是在事务外，我们需要确保 comment 对象仍然有效
			// 在 executeInTransaction 之前的 validateCommentExists 已填充了 comment
			postDetailKey := s.keyBuilder.GetPostDetailKey(postID)
			return s.cache.Delete(taskCtx, postDetailKey)
		}, zap.Uint("post_id", postID))
	}

	return err
}
