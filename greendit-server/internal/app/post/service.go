// Package post 提供帖子相关的应用层服务与用例实现
// 应用层负责输入规范化与校验，仓储层仅处理持久化与查询 I/O
package post

import (
	"context"
	"time"

	"greendit-server/internal/asyncx"
	domaincommon "greendit-server/internal/domain/common"
	domainpost "greendit-server/internal/domain/post"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/infra/queue"
	"greendit-server/internal/ports"

	"go.uber.org/zap"
)

// service 是帖子模块的应用层服务实现
type service struct {
	repo         ports.PostRepository
	tagRepo      ports.TagRepository
	queueService queue.QueueService
}

// NewService 创建新的帖子应用层服务
func NewService(repo ports.PostRepository, tagRepo ports.TagRepository, queueService queue.QueueService) Service {
	return &service{
		repo:         repo,
		tagRepo:      tagRepo,
		queueService: queueService,
	}
}

// CreatePost 创建帖子（不含标签），委派至 CreatePostWithTags
func (s *service) CreatePost(ctx context.Context, input domainpost.CreateInput) (uint, error) {
	return s.CreatePostWithTags(ctx, input, nil)
}

// CreatePostWithTags 创建帖子并关联标签规范化标题 → 校验输入 → 生成摘要 → 持久化 → 编排标签关联
func (s *service) CreatePostWithTags(ctx context.Context, input domainpost.CreateInput, tagNames []string) (uint, error) {
	input.Title = domainpost.NormalizeTitle(input.Title)
	if err := validateCreateInput(CreateInput{Input: input, TagNames: tagNames}); err != nil {
		return 0, err
	}
	input.Summary = prepareSummary(input)

	// 1. 持久化帖子基本信息
	postID, err := s.repo.CreatePost(ctx, input)
	if err != nil {
		return 0, err
	}

	// 2. 编排标签关联
	if len(tagNames) > 0 {
		tags, err := s.tagRepo.FindOrCreateTags(ctx, tagNames)
		if err != nil {
			logger.Error("查找或创建标签失败，帖子已创建",
				zap.Uint("postID", postID),
				zap.Strings("tags", tagNames),
				zap.Error(err),
			)
			// Post核心数据已创建成功，Tag失败不回滚，降级处理
			return postID, nil
		}
		if len(tags) > 0 {
			tagIDs := make([]uint, len(tags))
			for i, tag := range tags {
				tagIDs[i] = tag.ID
			}
			if err := s.tagRepo.AttachTagsToPost(ctx, postID, tagIDs); err != nil {
				logger.Error("标签关联失败，帖子已创建",
					zap.Uint("postID", postID),
					zap.Strings("tags", tagNames),
					zap.Error(err),
				)
			}
		}
	}

	return postID, nil
}

// GetPostByID 根据帖子 ID 获取帖子详情
func (s *service) GetPostByID(ctx context.Context, id uint, viewerID *uint) (*domainpost.Detail, error) {
	return s.repo.GetPostByID(ctx, id, viewerID)
}

// GetPosts 获取帖子列表（游标分页）
func (s *service) GetPosts(ctx context.Context, communityID *uint, userID *uint, sortBy string, limit int, cursor string, viewerID *uint) (*domaincommon.PaginatedListResult[domainpost.ListItem], error) {
	return s.repo.GetPosts(ctx, communityID, userID, sortBy, limit, cursor, viewerID)
}

// GetPostsWithQuery 带排序、搜索、时间范围条件获取帖子列表（偏移分页）
func (s *service) GetPostsWithQuery(ctx context.Context, communityID *uint, userID *uint, orderBy, orderDirection, search, timeRange string, page, limit int, viewerID *uint) ([]domainpost.ListItem, int64, error) {
	return s.repo.GetPostsWithQuery(ctx, communityID, userID, orderBy, orderDirection, search, timeRange, page, limit, viewerID)
}

// UpdatePost 更新帖子（不含标签），委派至 UpdatePostWithTags
func (s *service) UpdatePost(ctx context.Context, postID uint, userID uint, updates map[string]interface{}) error {
	return s.UpdatePostWithTags(ctx, postID, userID, updates, nil)
}

// UpdatePostWithTags 更新帖子并同步标签关联校验输入 → 更新基本字段 → 编排标签关联
func (s *service) UpdatePostWithTags(ctx context.Context, postID uint, userID uint, updates map[string]interface{}, tagNames []string) error {
	cleaned, err := validateAndPrepareUpdate(postID, userID, updates, tagNames)
	if err != nil {
		return err
	}

	// 1. 更新基本字段
	if len(cleaned) > 0 {
		if err := s.repo.UpdatePost(ctx, postID, userID, cleaned); err != nil {
			return err
		}
	}

	// 2. 编排标签关联
	if tagNames != nil {
		tags, err := s.tagRepo.FindOrCreateTags(ctx, tagNames)
		if err != nil {
			logger.Error("更新帖子时查找或创建标签失败",
				zap.Uint("postID", postID),
				zap.Strings("tags", tagNames),
				zap.Error(err),
			)
			return err
		}
		if len(tags) > 0 {
			newTagIDs := make([]uint, len(tags))
			for i, tag := range tags {
				newTagIDs[i] = tag.ID
			}
			return s.tagRepo.UpdatePostTags(ctx, postID, newTagIDs)
		}
	}

	return nil
}

// DeletePost 删除帖子并发布清理事件
func (s *service) DeletePost(ctx context.Context, postID uint, userID uint) error {
	if err := s.repo.DeletePost(ctx, postID, userID); err != nil {
		return err
	}
	s.publishPostCleanupEvent(ctx, userID, postID)
	return nil
}

// IncrementViewCount 递增帖子浏览量
func (s *service) IncrementViewCount(ctx context.Context, postID uint) error {
	return s.repo.IncrementViewCount(ctx, postID)
}

// validateAndPrepareUpdate 提取并校验更新映射中的内容块，返回清理后的映射
// Content_blocks_update 键由 handler 注入；此处提取、校验后原地保留供仓储层读取
func validateAndPrepareUpdate(postID, userID uint, updates map[string]interface{}, tagNames []string) (map[string]interface{}, error) {
	var blocks []domainpost.ContentBlockInput
	if raw, ok := updates["content_blocks_update"]; ok {
		if typed, ok := raw.([]domainpost.ContentBlockInput); ok {
			blocks = typed
		}
	}

	hasTagUpdate := tagNames != nil
	cleaned, err := validateUpdateInput(UpdateInput{
		PostID:        postID,
		UserID:        userID,
		Updates:       updates,
		ContentBlocks: blocks,
		TagNames:      tagNames,
	})
	if err != nil && !hasTagUpdate {
		return nil, err
	}
	// 若仅有Tag更新（无字段更新也无Content块更新），允许通过
	if err != nil && hasTagUpdate {
		cleaned = map[string]interface{}{}
	}

	// 将已校验的Content块放回，供仓储层使用
	if len(blocks) > 0 {
		cleaned["content_blocks_update"] = blocks
	}
	return cleaned, nil
}

// publishPostCleanupEvent 通过消息队列发布帖子删除清理事件，队列不可用时降级跳过
func (s *service) publishPostCleanupEvent(ctx context.Context, userID, postID uint) {
	if s.queueService == nil || !s.queueService.IsConnected() {
		// 弱一致降级：Post主流程已经成功，队列不可用时记录并跳过，不影响主操作返回
		logger.Warn("帖子删除清理事件降级跳过：队列不可用",
			zap.Uint("post_id", postID),
			zap.Uint("user_id", userID),
		)
		return
	}

	msg := queue.NewQueueMessage(
		queue.MessageTypePostDeleted,
		userID,
		"帖子已删除",
		map[string]interface{}{
			"post_id": postID,
		},
	)
	if err := s.queueService.SendMessage("post.cleanup", msg); err != nil {
		// 弱一致补偿：首发失败后做一次异步补偿重试，避免静默失败
		logger.Warn("发送帖子删除事件失败，启动异步补偿重试",
			zap.Error(err),
			zap.Uint("post_id", postID),
		)
		asyncx.Launch(ctx, "post.cleanup_event_retry", 3*time.Second, func(taskCtx context.Context) error {
			return s.queueService.SendMessage("post.cleanup", msg)
		},
			zap.Uint("post_id", postID),
			zap.Uint("user_id", userID),
		)
	}
}
