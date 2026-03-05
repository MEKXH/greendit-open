// Package repository 投票仓储实现
package repository

import (
	"context"
	"errors"
	"fmt"
	domainvote "greendit-server/internal/domain/vote"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/models"
	"greendit-server/internal/ports"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// voteRepository 投票仓储的具体实现
type voteRepository struct {
	db               *gorm.DB
	cache            cache.CacheService
	keyBuilder       *cache.CacheKeyBuilder
	notificationRepo ports.NotificationRepository // 用于同步通知降级
	flushMu          sync.Mutex                   // 防止并发 flush
	stopFlusher      context.CancelFunc           // 停止后台 flusher 协程
	flusherDone      chan struct{}                // flusher 协程退出信号
}

// startVoteBufferFlusher 启动后台任务，定期刷新投票缓冲区
// 通过 context 控制生命周期，避免协程泄漏
func (s *voteRepository) startVoteBufferFlusher(ctx context.Context) {
	defer close(s.flusherDone)

	// 如果没有缓存服务，直接返回（降级为同步模式）
	if s.cache == nil {
		logger.Warn("Cache service not available, vote buffering disabled")
		return
	}

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			logger.Info("Vote buffer flusher stopped")
			return
		case <-ticker.C:
			if err := s.flushVotes(contextOrBackground(nil)); err != nil {
				logger.Error("Failed to flush vote buffer", zap.Error(err))
			}
		}
	}
}

// flushVotes 将Redis中的投票数据批量写入数据库
func (s *voteRepository) flushVotes(ctx context.Context) error {
	// 防止并发 flush
	if !s.flushMu.TryLock() {
		logger.Debug("Another flush is already in progress, skipping")
		return nil
	}
	defer s.flushMu.Unlock()

	ctx = contextOrBackground(ctx)
	bufferKey := s.keyBuilder.GetVoteBufferKey()

	// 1. 原子性获取并删除缓冲区中的所有数据 (Fetch-and-Reset)
	// 使用 HGetAllAndDel (底层Lua脚本) 保证读取和删除之间没有空隙，防止并发丢数据
	votesMap, err := s.cache.HGetAllAndDel(ctx, bufferKey)
	if err != nil {
		return err
	}

	if len(votesMap) == 0 {
		return nil
	}

	// 2. 遍历数据，按目标ID分组聚合
	// key格式: "targetType:targetID:voteType" -> value: count
	// 例如: "post:123:upvote" -> "5", "comment:456:downvote" -> "2"
	updates := make(map[string]map[uint]int64) // targetType -> targetID -> scoreChange

	for key, countStr := range votesMap {
		count, err := strconv.ParseInt(countStr, 10, 64)
		if err != nil {
			logger.Error("Invalid vote count in buffer", zap.String("key", key), zap.Error(err))
			continue
		}

		parts := strings.Split(key, ":")
		if len(parts) != 3 {
			logger.Error("Invalid vote key format in buffer", zap.String("key", key))
			continue
		}

		targetType := parts[0] // "post" or "comment"
		targetIDStr := parts[1]
		voteTypeStr := parts[2] // "upvote" or "downvote"

		targetIDUint, err := strconv.ParseUint(targetIDStr, 10, 64)
		if err != nil {
			logger.Error("Invalid target ID in buffer", zap.String("key", key), zap.Error(err))
			continue
		}
		targetID := uint(targetIDUint)

		if _, ok := updates[targetType]; !ok {
			updates[targetType] = make(map[uint]int64)
		}

		// 计算分数变化：upvote +1, downvote -1
		switch voteTypeStr {
		case "upvote":
			updates[targetType][targetID] += count
		case "downvote":
			updates[targetType][targetID] -= count
		}
	}

	// 3. 批量更新数据库
	if err := s.executeBatchScoreUpdates(updates); err != nil {
		// 注意：如果这里更新失败，由于Redis数据已经删除了，数据确实会丢失
		// 为实现简单且健壮的重试，我们将失败的数据重新加回 Redis
		logger.Error("Batch update failed, attempting to restore vote buffer", zap.Error(err))
		s.restoreVotesToBuffer(ctx, updates)
		return err
	}

	return nil
}

// executeBatchScoreUpdates 执行批量数据库更新
// 使用 CASE WHEN 语句合并 SQL，减少 DB 交互次数
func (s *voteRepository) executeBatchScoreUpdates(updates map[string]map[uint]int64) error {
	// 对每种类型 (post, comment) 分别构建批量 SQL
	for targetType, targetUpdates := range updates {
		if len(targetUpdates) == 0 {
			continue
		}

		// 构建 SQL: UPDATE table SET score = score + CASE id WHEN 1 THEN 5 WHEN 2 THEN -1 ... END WHERE id IN (1, 2, ...)
		var tableName string
		switch targetType {
		case "post":
			tableName = "posts"
		case "comment":
			tableName = "comments"
		default:
			continue
		}

		var cases []string
		var args []interface{}
		var ids []uint

		for id, scoreChange := range targetUpdates {
			if scoreChange == 0 {
				continue
			}
			cases = append(cases, "WHEN ? THEN ?")
			args = append(args, id, scoreChange)
			ids = append(ids, id)
		}

		if len(ids) == 0 {
			continue
		}

		sql := "UPDATE " + tableName + " SET score = score + CASE id " + strings.Join(cases, " ") + " END WHERE id IN ?"
		args = append(args, ids)

		// 执行 SQL
		if err := s.db.Exec(sql, args...).Error; err != nil {
			return err
		}
	}
	return nil
}

// restoreVotesToBuffer 将处理失败的数据重新加回 Redis 缓冲区
func (s *voteRepository) restoreVotesToBuffer(ctx context.Context, updates map[string]map[uint]int64) {
	ctx = contextOrBackground(ctx)
	bufferKey := s.keyBuilder.GetVoteBufferKey()

	// 将净值写入 upvote 字段，保持格式一致性
	// 正分加到 upvote，负分加到 downvote

	for targetType, targetUpdates := range updates {
		for id, scoreChange := range targetUpdates {
			if scoreChange == 0 {
				continue
			}

			var field string
			var value int64

			if scoreChange > 0 {
				field = fmt.Sprintf("%s:%d:upvote", targetType, id)
				value = scoreChange
			} else {
				field = fmt.Sprintf("%s:%d:downvote", targetType, id)
				value = -scoreChange // downvote 记录的是正数次数，逻辑扣分
			}

			// 重新加回缓冲区
			s.cache.HIncrBy(ctx, bufferKey, field, value)
		}
	}
}

// NewVoteRepository 创建新的投票仓储实例
func NewVoteRepository(db *gorm.DB, cacheService cache.CacheService, notificationRepo ports.NotificationRepository) ports.VoteRepository {
	ctx, cancel := context.WithCancel(contextOrBackground(nil))
	vs := &voteRepository{
		db:               db,
		cache:            cacheService,
		keyBuilder:       cache.NewCacheKeyBuilder("greendit"),
		notificationRepo: notificationRepo,
		stopFlusher:      cancel,
		flusherDone:      make(chan struct{}),
	}

	// 启动后台任务，定期将Redis中的投票数据同步到数据库
	go vs.startVoteBufferFlusher(ctx)

	return vs
}

// handleVoteWithResponse 处理投票逻辑并返回操作类型
// voteType: 1=upvote, -1=downvote, 0=cancel (专门用于取消投票)
func (s *voteRepository) handleVoteWithResponse(ctx context.Context, userID uint, targetID uint, voteType int, targetType string) (domainvote.VoteActionType, error) {
	var existingVote models.Vote
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)

	if err := domainvote.ValidateTargetType(targetType); err != nil {
		return domainvote.VoteActionCreated, newValidationError(err.Error())
	}

	var err error
	if targetType == "post" {
		err = db.Where("user_id = ? AND post_id = ?", userID, targetID).First(&existingVote).Error
	} else { // targetType == "comment"
		err = db.Where("user_id = ? AND comment_id = ?", userID, targetID).First(&existingVote).Error
	}

	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		serviceErr := newInternalError("查询现有投票时发生错误", err).WithContext("handle_vote", userID, targetID)
		serviceErr.LogError()
		return domainvote.VoteActionCreated, serviceErr
	}

	existing := domainvote.ExistingVote{Exists: err == nil, IsUpvote: existingVote.IsUpvote}
	decision, decideErr := domainvote.Decide(existing, voteType)
	if decideErr != nil {
		return domainvote.VoteActionCreated, newValidationError(decideErr.Error())
	}

	action := decision.Action
	scoreChange := decision.ScoreChange

	if existing.Exists {
		switch action {
		case domainvote.VoteActionRemoved:
			if err := db.Delete(&existingVote).Error; err != nil {
				serviceErr := newInternalError("删除投票失败", err).WithContext("handle_vote", userID, targetID)
				serviceErr.LogError()
				return domainvote.VoteActionRemoved, serviceErr
			}
		case domainvote.VoteActionUpdated:
			newIsUpvote := voteType == 1
			if err := db.Model(&existingVote).Update("is_upvote", newIsUpvote).Error; err != nil {
				serviceErr := newInternalError("更新投票失败", err).WithContext("handle_vote", userID, targetID)
				serviceErr.LogError()
				return domainvote.VoteActionUpdated, serviceErr
			}
		case domainvote.VoteActionCreated:
			return domainvote.VoteActionCreated, newValidationError("已对此内容投过相同类型的票")
		}
	} else {
		if action == domainvote.VoteActionRemoved {
			return action, nil
		}

		isUpvote := voteType == 1
		if targetType == "post" {
			postIDPtr := &targetID
			vote := &models.Vote{
				UserID:   userID,
				PostID:   postIDPtr,
				IsUpvote: isUpvote,
			}
			if err := db.Create(vote).Error; err != nil {
				serviceErr := newInternalError("创建投票失败", err).WithContext("handle_vote", userID, targetID)
				serviceErr.LogError()
				return domainvote.VoteActionCreated, serviceErr
			}
		} else { // targetType == "comment"
			commentIDPtr := &targetID
			vote := &models.Vote{
				UserID:    userID,
				CommentID: commentIDPtr,
				IsUpvote:  isUpvote,
			}
			if err := db.Create(vote).Error; err != nil {
				serviceErr := newInternalError("创建投票失败", err).WithContext("handle_vote", userID, targetID)
				serviceErr.LogError()
				return domainvote.VoteActionCreated, serviceErr
			}
		}
	}

	// 2. 更新分数 (Write-Back: 使用 Redis 缓冲高频写入)
	// 如果缓存可用，则写入 Redis 缓冲区；否则降级为直接写 DB
	if s.cache != nil {
		ctx = contextOrBackground(ctx)
		bufferKey := s.keyBuilder.GetVoteBufferKey()

		// 计算 upvotesChange 和 downvotesChange
		upvotesChange := int64(decision.UpvotesChange)
		downvotesChange := int64(decision.DownvotesChange)

		if upvotesChange != 0 {
			field := fmt.Sprintf("%s:%d:upvote", targetType, targetID)
			if _, err := s.cache.HIncrBy(ctx, bufferKey, field, upvotesChange); err != nil {
				logger.Error("Failed to buffer upvote", zap.Error(err))
				// 降级处理：直接写库（略，为保持一致性暂忽略错误，依赖定时任务或下次操作）
			}
		}
		if downvotesChange != 0 {
			field := fmt.Sprintf("%s:%d:downvote", targetType, targetID)
			if _, err := s.cache.HIncrBy(ctx, bufferKey, field, downvotesChange); err != nil {
				logger.Error("Failed to buffer downvote", zap.Error(err))
			}
		}

	} else {
		// 降级模式：直接更新数据库
		if targetType == "post" {
			var post models.Post
			if err := db.First(&post, targetID).Error; err != nil {
				serviceErr := newInternalError("查询帖子时发生错误", err).WithContext("handle_vote", userID, targetID)
				serviceErr.LogError()
				return action, serviceErr
			}

			if err := db.Model(&post).UpdateColumn("score", gorm.Expr("score + ?", scoreChange)).Error; err != nil {
				serviceErr := newInternalError("更新帖子分数失败", err).WithContext("handle_vote", userID, targetID)
				serviceErr.LogError()
				return action, serviceErr
			}

			// 更新点赞/点踩数
			upvotesChange := decision.UpvotesChange
			downvotesChange := decision.DownvotesChange

			if upvotesChange != 0 {
				db.Model(&post).UpdateColumn("upvotes", gorm.Expr("upvotes + ?", upvotesChange))
			}
			if downvotesChange != 0 {
				db.Model(&post).UpdateColumn("downvotes", gorm.Expr("downvotes + ?", downvotesChange))
			}

		} else { // targetType == "comment"
			var comment models.Comment
			if err := db.Where("is_deleted = false").First(&comment, targetID).Error; err != nil {
				return action, err
			}
			if err := db.Model(&comment).UpdateColumn("score", gorm.Expr("score + ?", scoreChange)).Error; err != nil {
				return action, err
			}
			// 更新点赞/点踩数 (同上，略)
			upvotesChange := decision.UpvotesChange
			downvotesChange := decision.DownvotesChange
			if upvotesChange != 0 {
				db.Model(&comment).UpdateColumn("upvotes", gorm.Expr("upvotes + ?", upvotesChange))
			}
			if downvotesChange != 0 {
				db.Model(&comment).UpdateColumn("downvotes", gorm.Expr("downvotes + ?", downvotesChange))
			}
		}
	}

	// 3. 更新用户 Karma
	// 优化：使用Message队列异步聚合 Karma 变更，降低高频投票时的 DB 写压力
	var updatedUserID uint
	if targetType == "post" {
		var post models.Post
		if err := db.Select("user_id").First(&post, targetID).Error; err == nil {
			updatedUserID = post.UserID
		}
	} else {
		var comment models.Comment
		if err := db.Select("user_id").First(&comment, targetID).Error; err == nil {
			updatedUserID = comment.UserID
		}
	}

	if updatedUserID > 0 {
		if err := db.Model(&models.User{}).Where("id = ?", updatedUserID).
			UpdateColumn("karma", gorm.Expr("karma + ?", scoreChange)).Error; err != nil {
			logger.Warn("Failed to update karma after vote",
				zap.Error(err),
				zap.Uint("user_id", updatedUserID))
		}

		// 事务外清除User资料缓存，确保 Karma 同步 (即使是异步更新也清除，下次读取回源)
		if s.cache != nil {
			userProfileKey := s.keyBuilder.Build(cache.UserProfileKey, strconv.Itoa(int(updatedUserID)))
			if err := s.cache.Delete(ctx, userProfileKey); err != nil {
				logger.Warn("Failed to invalidate user profile cache after karma update",
					zap.Error(err),
					zap.Uint("user_id", updatedUserID))
			}
		}
	}

	return action, nil
}

// VotePost 对帖子投票 (voteType: 1=upvote, -1=downvote, 0=cancel 专门用于取消投票)
func (s *voteRepository) VotePost(ctx context.Context, userID, postID uint, voteType int) (*domainvote.Result, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	// 验证Post是否存在
	var post models.Post
	// Optimization: Select only required fields to avoid over-fetching
	if err := db.Select("id, user_id, title, community_id").First(&post, postID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newNotFoundError("帖子不存在")
		}
		serviceErr := newInternalError("验证帖子时发生错误", err).WithContext("vote_post", userID, postID)
		serviceErr.LogError()
		return nil, serviceErr
	}

	// 验证User是否存在
	var user models.User
	if err := db.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newNotFoundError("用户不存在")
		}
		serviceErr := newInternalError("验证用户时发生错误", err).WithContext("vote_post", userID, postID)
		serviceErr.LogError()
		return nil, serviceErr
	}

	var action domainvote.VoteActionType

	// 在事务中只执行核心投票逻辑
	err := executeInTransaction(db, func(tx *gorm.DB) error {
		tempService := &voteRepository{db: tx}
		var err error
		action, err = tempService.handleVoteWithResponse(ctx, userID, postID, voteType, "post")
		if err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	// 在事务外构建响应对象，避免事务上下文问题
	response := &domainvote.Result{
		TargetID:   postID,
		TargetType: "post",
		Action:     action,
		Message:    "Vote successful",
	}

	// 清除投票缓存（在获取最新状态之前）
	s.clearVoteCache(ctx, userID, &postID, nil)

	// 获取更新后的Post信息（从数据库获取最新分数）
	if updatedPost, err := s.getUpdatedPostInfo(postID); err == nil {
		response.Score = updatedPost.Score
		response.Upvotes = updatedPost.Upvotes
		response.Downvotes = updatedPost.Downvotes
	}

	// 更新Post详情缓存，避免缓存雪崩
	if s.cache != nil {
		postDetailKey := s.keyBuilder.GetPostDetailKey(postID)
		var cachedPost models.Post
		if err := s.cache.Get(ctx, postDetailKey, &cachedPost); err == nil {
			// 如果缓存存在，更新分数值并重新写入
			cachedPost.Score = response.Score
			cachedPost.Upvotes = response.Upvotes
			cachedPost.Downvotes = response.Downvotes

			// 使用统一常量代替硬编码 TTL
			if err := s.cache.Set(ctx, postDetailKey, &cachedPost, ttlPostDetail); err != nil {
				logger.Warn("Failed to update post detail cache after vote",
					zap.Error(err),
					zap.Uint("post_id", postID))
			}
		}
		// 如果缓存不存在，不执行任何操作，下次读取时会自然回源并写入缓存
	}

	// 获取User投票状态（缓存已清除，确保获取最新状态）
	if status, err := s.GetUserVoteOnPost(ctx, userID, postID); err == nil {
		response.UserVote = status
	} else {
		response.UserVote = domainvote.UserVoteNone
	}

	// 注意：此处不再调用 s.invalidatePostListCaches(ctx, post.CommunityID)
	// Post列表缓存改为依赖 TTL 自然过期，以避免高频投票导致的缓存频繁失效和 DB 压力

	// 同步创建投票Notification（异步事件发布由应用层 Worker 负责）
	if s.notificationRepo != nil && voteType != 0 && action != domainvote.VoteActionRemoved && post.UserID != userID {
		isUpvote := voteType == 1
		if err := s.notificationRepo.CreateVoteNotificationSync(ctx, userID, post.UserID, postID, 0, isUpvote, post.Title); err != nil {
			logger.Error("同步创建帖子投票通知失败", zap.Error(err))
		}
	}

	return response, nil
}

// VoteComment 对评论投票 (voteType: 1=upvote, -1=downvote, 0=cancel 专门用于取消投票)
func (s *voteRepository) VoteComment(ctx context.Context, userID, commentID uint, voteType int) (*domainvote.Result, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	// 验证评论是否存在
	var comment models.Comment
	// Optimization: Select only required fields to avoid over-fetching
	if err := db.Select("id, user_id, post_id, content").Where("is_deleted = false").First(&comment, commentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newNotFoundError("评论不存在")
		}
		serviceErr := newInternalError("验证评论时发生错误", err).WithContext("vote_comment", userID, commentID)
		serviceErr.LogError()
		return nil, serviceErr
	}

	// 验证User是否存在
	var user models.User
	if err := db.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newNotFoundError("用户不存在")
		}
		serviceErr := newInternalError("验证用户时发生错误", err).WithContext("vote_comment", userID, commentID)
		serviceErr.LogError()
		return nil, serviceErr
	}

	var action domainvote.VoteActionType

	// 在事务中只执行核心投票逻辑
	err := executeInTransaction(db, func(tx *gorm.DB) error {
		tempService := &voteRepository{db: tx}
		var err error
		action, err = tempService.handleVoteWithResponse(ctx, userID, commentID, voteType, "comment")
		if err != nil {
			return err
		}
		return nil
	})

	if err != nil {
		return nil, err
	}

	// 在事务外构建响应对象，避免事务上下文问题
	response := &domainvote.Result{
		TargetID:   commentID,
		TargetType: "comment",
		Action:     action,
		Message:    "Vote successful",
	}

	// 清除投票缓存（在获取最新状态之前）
	s.clearVoteCache(ctx, userID, nil, &commentID)

	// 获取更新后的评论信息
	if updatedComment, err := s.getUpdatedCommentInfo(commentID); err == nil {
		response.Score = updatedComment.Score
		response.Upvotes = updatedComment.Upvotes
		response.Downvotes = updatedComment.Downvotes
	}

	// 获取User投票状态（缓存已清除，确保获取最新状态）
	if status, err := s.GetUserVoteOnComment(ctx, userID, commentID); err == nil {
		response.UserVote = status
	} else {
		response.UserVote = domainvote.UserVoteNone
	}

	// 同步创建投票Notification（异步事件发布由应用层 Worker 负责）
	if s.notificationRepo != nil && voteType != 0 && action != domainvote.VoteActionRemoved && comment.UserID != userID {
		isUpvote := voteType == 1
		if err := s.notificationRepo.CreateVoteNotificationSync(ctx, userID, comment.UserID, 0, commentID, isUpvote, ""); err != nil {
			logger.Error("同步创建评论投票通知失败", zap.Error(err))
		}
	}

	return response, nil
}

// GetUserVoteOnPost 获取用户对帖子的投票状态
func (s *voteRepository) GetUserVoteOnPost(ctx context.Context, userID, postID uint) (domainvote.UserVoteStatus, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	cacheKey := s.keyBuilder.Build(cache.VoteKey, "post", strconv.Itoa(int(userID)), strconv.Itoa(int(postID)))

	// 尝试从缓存获取
	if s.cache != nil {
		var cached int
		if err := s.cache.Get(ctx, cacheKey, &cached); err == nil {
			logger.Debug("User vote on post found in cache",
				zap.Uint("user_id", userID),
				zap.Uint("post_id", postID))
			return domainvote.UserVoteStatus(cached), nil
		}
	}

	// 从数据库查询
	var vote models.Vote
	err := db.Select("is_upvote").Where("user_id = ? AND post_id = ?", userID, postID).First(&vote).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 缓存Empty结果
			if s.cache != nil {
				if err := s.cache.Set(ctx, cacheKey, int(domainvote.UserVoteNone), ttlVoteStatus); err != nil {
					logger.Warn("Failed to cache empty vote status", zap.Error(err))
				}
			}
			return domainvote.UserVoteNone, nil
		}
		serviceErr := newInternalError("查询投票状态时发生错误", err).WithContext("get_user_vote_on_post", userID, postID)
		serviceErr.LogError()
		return domainvote.UserVoteNone, serviceErr
	}

	status := domainvote.UserVoteDownvote
	if vote.IsUpvote {
		status = domainvote.UserVoteUpvote
	}

	// 缓存投票状态
	if s.cache != nil {
		if err := s.cache.Set(ctx, cacheKey, int(status), ttlVoteStatus); err != nil {
			logger.Warn("Failed to cache user vote on post", zap.Error(err), zap.Uint("user_id", userID), zap.Uint("post_id", postID))
		}
	}

	return status, nil
}

// GetUserVoteOnComment 获取用户对评论的投票状态
func (s *voteRepository) GetUserVoteOnComment(ctx context.Context, userID, commentID uint) (domainvote.UserVoteStatus, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	cacheKey := s.keyBuilder.Build(cache.VoteKey, "comment", strconv.Itoa(int(userID)), strconv.Itoa(int(commentID)))

	// 尝试从缓存获取
	if s.cache != nil {
		var cached int
		if err := s.cache.Get(ctx, cacheKey, &cached); err == nil {
			logger.Debug("User vote on comment found in cache",
				zap.Uint("user_id", userID),
				zap.Uint("comment_id", commentID))
			return domainvote.UserVoteStatus(cached), nil
		}
	}

	// 从数据库查询
	var vote models.Vote
	err := db.Select("is_upvote").Where("user_id = ? AND comment_id = ?", userID, commentID).First(&vote).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			// 缓存Empty结果
			if s.cache != nil {
				if err := s.cache.Set(ctx, cacheKey, int(domainvote.UserVoteNone), ttlVoteStatus); err != nil {
					logger.Warn("Failed to cache empty vote status", zap.Error(err))
				}
			}
			return domainvote.UserVoteNone, nil
		}
		serviceErr := newInternalError("查询投票状态时发生错误", err).WithContext("get_user_vote_on_comment", userID, commentID)
		serviceErr.LogError()
		return domainvote.UserVoteNone, serviceErr
	}

	status := domainvote.UserVoteDownvote
	if vote.IsUpvote {
		status = domainvote.UserVoteUpvote
	}

	// 缓存投票状态
	if s.cache != nil {
		if err := s.cache.Set(ctx, cacheKey, int(status), ttlVoteStatus); err != nil {
			logger.Warn("Failed to cache user vote on comment", zap.Error(err), zap.Uint("user_id", userID), zap.Uint("comment_id", commentID))
		}
	}

	return status, nil
}

// BatchGetUserVotesOnPosts 批量获取用户对帖子的投票状态
// 返回 map[postID]voteType，其中 voteType: 1=upvote, -1=downvote, 0=no vote
func (s *voteRepository) BatchGetUserVotesOnPosts(ctx context.Context, userID uint, postIDs []uint) (map[uint]domainvote.UserVoteStatus, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	if len(postIDs) == 0 {
		return map[uint]domainvote.UserVoteStatus{}, nil
	}

	result := make(map[uint]domainvote.UserVoteStatus)

	// 批量从数据库查询
	var votes []models.Vote
	// Optimization: Select only required fields to avoid over-fetching
	err := db.Select("post_id, is_upvote").Where("user_id = ? AND post_id IN ?", userID, postIDs).Find(&votes).Error
	if err != nil {
		serviceErr := newInternalError("批量查询投票状态时发生错误", err).WithContext("batch_get_user_votes_on_posts", userID, 0)
		serviceErr.LogError()
		return nil, serviceErr
	}

	// 构建结果 map
	for _, vote := range votes {
		if vote.PostID != nil {
			if vote.IsUpvote {
				result[*vote.PostID] = domainvote.UserVoteUpvote
			} else {
				result[*vote.PostID] = domainvote.UserVoteDownvote
			}
		}
	}

	// 对于没有投票记录的Post，设置为 0
	for _, postID := range postIDs {
		if _, exists := result[postID]; !exists {
			result[postID] = domainvote.UserVoteNone
		}
	}

	return result, nil
}

// getUpdatedPostInfo 获取更新后的帖子信息
func (s *voteRepository) getUpdatedPostInfo(postID uint) (*models.Post, error) {
	var post models.Post
	// Optimization: Select only score-related fields
	err := s.db.Select("id, score, upvotes, downvotes").First(&post, postID).Error
	if err != nil {
		return nil, err
	}
	return &post, nil
}

// getUpdatedCommentInfo 获取更新后的评论信息
func (s *voteRepository) getUpdatedCommentInfo(commentID uint) (*models.Comment, error) {
	var comment models.Comment
	// Optimization: Select only score-related fields
	err := s.db.Select("id, score, upvotes, downvotes").Where("is_deleted = false").First(&comment, commentID).Error
	if err != nil {
		return nil, err
	}
	return &comment, nil
}

// clearVoteCache 清除投票缓存
func (s *voteRepository) clearVoteCache(ctx context.Context, userID uint, postID, commentID *uint) {
	if s.cache == nil {
		return
	}

	ctx = contextOrBackground(ctx)
	if postID != nil {
		cacheKey := s.keyBuilder.Build(cache.VoteKey, "post", strconv.Itoa(int(userID)), strconv.Itoa(int(*postID)))
		if err := s.cache.Delete(ctx, cacheKey); err != nil {
			logger.Warn("Failed to clear vote cache for post",
				zap.Uint("user_id", userID),
				zap.Uint("post_id", *postID),
				zap.Error(err))
		}
	} else if commentID != nil {
		cacheKey := s.keyBuilder.Build(cache.VoteKey, "comment", strconv.Itoa(int(userID)), strconv.Itoa(int(*commentID)))
		if err := s.cache.Delete(ctx, cacheKey); err != nil {
			logger.Warn("Failed to clear vote cache for comment",
				zap.Uint("user_id", userID),
				zap.Uint("comment_id", *commentID),
				zap.Error(err))
		}
	}
}

// RemoveVote 移除投票
func (s *voteRepository) RemoveVote(ctx context.Context, userID uint, postID, commentID *uint) error {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	query := db.Where("user_id = ?", userID)

	if postID != nil {
		query = query.Where("post_id = ?", *postID)
	} else { // commentID != nil
		query = query.Where("comment_id = ?", *commentID)
	}

	// 查找现有投票
	var vote models.Vote
	if err := query.First(&vote).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return newNotFoundError("投票不存在")
		}
		serviceErr := newInternalError("查询投票时发生错误", err).WithContext("remove_vote", userID, 0)
		serviceErr.LogError()
		return serviceErr
	}

	// 在事务中执行删除操作
	err := executeInTransaction(db, func(tx *gorm.DB) error {
		// 删除投票
		if err := tx.Delete(&vote).Error; err != nil {
			serviceErr := newInternalError("删除投票失败", err).WithContext("remove_vote", userID, 0)
			serviceErr.LogError()
			return serviceErr
		}

		// 计算分数变化
		var scoreChange int
		if vote.IsUpvote {
			scoreChange = -1
		} else {
			scoreChange = 1
		}

		// 更新相应的分数
		if postID != nil {
			// 更新Post分数
			post, err := validatePostExists(tx, *postID)
			if err != nil {
				return err
			}

			if err := tx.Model(post).UpdateColumn("score", gorm.Expr("score + ?", scoreChange)).Error; err != nil {
				serviceErr := newInternalError("更新帖子分数失败", err).WithContext("remove_vote", userID, 0)
				serviceErr.LogError()
				return serviceErr
			}

			// 更新点赞数和点踩数缓存（删除投票）
			var upvotesChange, downvotesChange int
			if vote.IsUpvote {
				upvotesChange = -1
			} else {
				downvotesChange = -1
			}

			if upvotesChange != 0 {
				if err := tx.Model(post).UpdateColumn("upvotes", gorm.Expr("upvotes + ?", upvotesChange)).Error; err != nil {
					serviceErr := newInternalError("更新帖子点赞数失败", err).WithContext("remove_vote", userID, 0)
					serviceErr.LogError()
					return serviceErr
				}
			}

			if downvotesChange != 0 {
				if err := tx.Model(post).UpdateColumn("downvotes", gorm.Expr("downvotes + ?", downvotesChange)).Error; err != nil {
					serviceErr := newInternalError("更新帖子点踩数失败", err).WithContext("remove_vote", userID, 0)
					serviceErr.LogError()
					return serviceErr
				}
			}
		} else { // commentID != nil
			// 更新评论分数
			comment, err := validateCommentExists(tx, *commentID)
			if err != nil {
				return err
			}

			if err := tx.Model(comment).UpdateColumn("score", gorm.Expr("score + ?", scoreChange)).Error; err != nil {
				serviceErr := newInternalError("更新评论分数失败", err).WithContext("remove_vote", userID, 0)
				serviceErr.LogError()
				return serviceErr
			}

			// 更新点赞数和点踩数缓存（删除投票）
			var upvotesChange, downvotesChange int
			if vote.IsUpvote {
				upvotesChange = -1
			} else {
				downvotesChange = -1
			}

			if upvotesChange != 0 {
				if err := tx.Model(comment).UpdateColumn("upvotes", gorm.Expr("upvotes + ?", upvotesChange)).Error; err != nil {
					serviceErr := newInternalError("更新评论点赞数失败", err).WithContext("remove_vote", userID, 0)
					serviceErr.LogError()
					return serviceErr
				}
			}

			if downvotesChange != 0 {
				if err := tx.Model(comment).UpdateColumn("downvotes", gorm.Expr("downvotes + ?", downvotesChange)).Error; err != nil {
					serviceErr := newInternalError("更新评论点踩数失败", err).WithContext("remove_vote", userID, 0)
					serviceErr.LogError()
					return serviceErr
				}
			}
		}

		return nil
	})

	// 事务后处理
	if err == nil {
		// 清除投票缓存
		s.clearVoteCache(ctx, userID, postID, commentID)

		// 更新作者 Karma (异步或同步)
		var authorID uint
		var scoreChange int64
		if vote.IsUpvote {
			scoreChange = -1
		} else {
			scoreChange = 1
		}

		if postID != nil {
			var post models.Post
			if err := s.db.Select("user_id").First(&post, *postID).Error; err == nil {
				authorID = post.UserID
			}
		} else if commentID != nil {
			var comment models.Comment
			if err := s.db.Select("user_id").First(&comment, *commentID).Error; err == nil {
				authorID = comment.UserID
			}
		}

		if authorID > 0 {
			if err := s.db.Model(&models.User{}).Where("id = ?", authorID).
				UpdateColumn("karma", gorm.Expr("karma + ?", scoreChange)).Error; err != nil {
				logger.Warn("Failed to update karma after removing vote",
					zap.Error(err),
					zap.Uint("user_id", authorID))
			}

			// 清除作者资料缓存
			if s.cache != nil {
				userProfileKey := s.keyBuilder.Build(cache.UserProfileKey, strconv.Itoa(int(authorID)))
				if err := s.cache.Delete(ctx, userProfileKey); err != nil {
					logger.Warn("Failed to invalidate user profile cache after karma update",
						zap.Error(err),
						zap.Uint("user_id", authorID))
				}
			}
		}
	}

	return err
}

// Shutdown 关闭服务，确保所有缓冲数据刷新到数据库
func (s *voteRepository) Shutdown(ctx context.Context) error {
	logger.Info("Shutting down vote service, flushing buffer...")
	// 停止后台 flusher 协程
	if s.stopFlusher != nil {
		s.stopFlusher()
		<-s.flusherDone // 等待协程退出
	}
	// 最终刷盘，确保缓冲区数据不丢失
	return s.flushVotes(ctx)
}

// invalidatePostListCaches 清除帖子列表相关缓存
// 在投票后调用，确保首页和Community页面能显示最新的投票数
func (s *voteRepository) invalidatePostListCaches(ctx context.Context, communityID uint) {
	if s.cache == nil {
		return
	}

	ctx = contextOrBackground(ctx)

	// 构造要清除的缓存键
	sortTypes := []string{"hot", "new", "top"}
	var keys []string

	// 收集所有需要清除的缓存键
	for _, sortBy := range sortTypes {
		// 仅清除第一页的缓存（GetPosts仅缓存第一页，后续页使用游标分页不缓存）
		page := 1
		for _, limit := range []int{10, 20, 50} {
			// 全站列表
			allKey := s.keyBuilder.GetPostsListKey(nil, sortBy, page, limit)
			keys = append(keys, allKey)

			// 特定Community列表
			if communityID > 0 {
				communityKey := s.keyBuilder.GetPostsListKey(&communityID, sortBy, page, limit)
				keys = append(keys, communityKey)
			}
		}
	}

	// 批量删除缓存键，减少网络往返
	if len(keys) > 0 {
		if err := s.cache.DeleteMultiple(ctx, keys); err != nil {
			logger.Warn("Failed to invalidate post list caches", zap.Error(err))
		}
	}
}
