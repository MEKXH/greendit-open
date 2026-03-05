// Package repository 帖子数据访问实现
package repository

import (
	"context"
	"errors"
	"sync"

	domaincommon "greendit-server/internal/domain/common"
	domainpost "greendit-server/internal/domain/post"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/models"
	"greendit-server/internal/ports"
	"strconv"
	"time"

	json "github.com/bytedance/sonic"

	"go.uber.org/zap"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

// postRepository 帖子数据访问的具体实现
type postRepository struct {
	db         *gorm.DB
	cache      cache.CacheService
	keyBuilder *cache.CacheKeyBuilder
}

// toPostUserSummary 将数据库用户模型转换为帖子关联的用户摘要
func toPostUserSummary(user *models.User) *domainpost.UserSummary {
	if user == nil {
		return nil
	}
	return &domainpost.UserSummary{
		ID:         user.ID,
		Username:   user.Username,
		Avatar:     user.Avatar,
		Karma:      user.Karma,
		IsVerified: user.IsVerified,
	}
}

// toPostUserMinimal 将数据库用户模型转换为帖子关联的最小用户信息
func toPostUserMinimal(user *models.User) *domainpost.UserMinimal {
	if user == nil {
		return nil
	}
	return &domainpost.UserMinimal{
		ID:       user.ID,
		Username: user.Username,
		Avatar:   user.Avatar,
	}
}

// toPostCommunitySummary 将数据库社区模型转换为帖子关联的社区摘要
func toPostCommunitySummary(community *models.Community) *domainpost.CommunitySummary {
	if community == nil {
		return nil
	}
	return &domainpost.CommunitySummary{
		ID:          community.ID,
		Name:        community.Name,
		Title:       community.Title,
		Description: community.Description,
		Icon:        community.Icon,
		Subscribers: community.Subscribers,
		IsPrivate:   community.IsPrivate,
	}
}

// toPostCommunityMinimal 将数据库社区模型转换为帖子关联的最小社区信息
func toPostCommunityMinimal(community *models.Community) *domainpost.CommunityMinimal {
	if community == nil {
		return nil
	}
	return &domainpost.CommunityMinimal{
		ID:   community.ID,
		Name: community.Name,
		Icon: community.Icon,
	}
}

// toPostTag 将数据库标签模型转换为帖子关联的标签
func toPostTag(tag *models.Tag) domainpost.Tag {
	if tag == nil {
		return domainpost.Tag{}
	}
	return domainpost.Tag{
		ID:          tag.ID,
		Name:        tag.Name,
		Color:       tag.Color,
		Description: tag.Description,
		UsageCount:  tag.UsageCount,
	}
}

// toPostTags 批量将数据库标签模型转换为帖子关联的标签列表
func toPostTags(tags []*models.Tag) []domainpost.Tag {
	if len(tags) == 0 {
		return []domainpost.Tag{}
	}
	result := make([]domainpost.Tag, len(tags))
	for i, tag := range tags {
		result[i] = toPostTag(tag)
	}
	return result
}

// toPostContentBlock 将数据库内容块模型转换为领域层内容块
func toPostContentBlock(block *models.ContentBlock) domainpost.ContentBlock {
	if block == nil {
		return domainpost.ContentBlock{}
	}
	var metadata map[string]interface{}
	if len(block.Metadata) > 0 {
		if err := json.Unmarshal(block.Metadata, &metadata); err != nil {
			metadata = make(map[string]interface{})
		}
	}
	return domainpost.ContentBlock{
		ID:       block.ID,
		Type:     domainpost.ContentBlockType(block.Type),
		Order:    block.Order,
		Content:  block.Content,
		URL:      block.URL,
		Title:    block.Title,
		Metadata: metadata,
	}
}

// toPostContentBlocks 批量将数据库内容块模型转换为领域层内容块列表
func toPostContentBlocks(blocks []*models.ContentBlock) []domainpost.ContentBlock {
	if len(blocks) == 0 {
		return []domainpost.ContentBlock{}
	}
	result := make([]domainpost.ContentBlock, len(blocks))
	for i, block := range blocks {
		result[i] = toPostContentBlock(block)
	}
	return result
}

// buildPostContentBlocks 从领域层输入构建数据库内容块模型列表
func buildPostContentBlocks(inputs []domainpost.ContentBlockInput) ([]*models.ContentBlock, error) {
	if len(inputs) == 0 {
		return []*models.ContentBlock{}, nil
	}
	result := make([]*models.ContentBlock, len(inputs))
	for i, input := range inputs {
		var metadataJSON datatypes.JSON
		if len(input.Metadata) > 0 {
			metadataBytes, err := json.Marshal(input.Metadata)
			if err != nil {
				return nil, newValidationError("内容块元数据格式错误")
			}
			metadataJSON = metadataBytes
		}
		result[i] = &models.ContentBlock{
			Type:     models.ContentBlockType(input.Type),
			Order:    input.Order,
			Content:  input.Content,
			URL:      input.URL,
			Title:    input.Title,
			Metadata: metadataJSON,
		}
	}
	return result, nil
}

// buildPostFromInput 从领域层创建输入构建数据库帖子模型
func buildPostFromInput(input domainpost.CreateInput) (*models.Post, error) {
	contentBlocks, err := buildPostContentBlocks(input.ContentBlocks)
	if err != nil {
		return nil, err
	}
	return &models.Post{
		Title:         input.Title,
		Summary:       input.Summary,
		UserID:        input.UserID,
		CommunityID:   input.CommunityID,
		ContentBlocks: contentBlocks,
		Status:        models.PostStatusPublished,
	}, nil
}

// toPostDetail 将数据库帖子模型转换为领域层帖子详情，包含用户投票和收藏状态
func toPostDetail(post *models.Post, userVote int, isSaved bool) *domainpost.Detail {
	if post == nil {
		return nil
	}
	return &domainpost.Detail{
		ID:            post.ID,
		Title:         post.Title,
		Summary:       post.Summary,
		Score:         post.Score,
		ViewCount:     post.ViewCount,
		CommentCount:  post.CommentCount,
		Upvotes:       post.Upvotes,
		Downvotes:     post.Downvotes,
		Status:        domainpost.PostStatus(post.Status),
		IsPinned:      post.IsPinned,
		IsLocked:      post.IsLocked,
		IsSaved:       isSaved,
		UserVote:      userVote,
		UserID:        post.UserID,
		CommunityID:   post.CommunityID,
		CreatedAt:     post.CreatedAt,
		UpdatedAt:     post.UpdatedAt,
		User:          toPostUserSummary(post.User),
		Community:     toPostCommunitySummary(post.Community),
		ContentBlocks: toPostContentBlocks(post.ContentBlocks),
		Tags:          toPostTags(post.Tags),
	}
}

// toPostListItem 将数据库帖子模型转换为领域层帖子列表项
func toPostListItem(post *models.Post) domainpost.ListItem {
	if post == nil {
		return domainpost.ListItem{}
	}
	return domainpost.ListItem{
		ID:           post.ID,
		Title:        post.Title,
		Summary:      post.Summary,
		Score:        post.Score,
		ViewCount:    post.ViewCount,
		CommentCount: post.CommentCount,
		Status:       domainpost.PostStatus(post.Status),
		IsPinned:     post.IsPinned,
		IsSaved:      nil,
		UserVote:     nil,
		UserID:       post.UserID,
		CommunityID:  post.CommunityID,
		CreatedAt:    post.CreatedAt,
		User:         toPostUserMinimal(post.User),
		Community:    toPostCommunityMinimal(post.Community),
	}
}

// toPostListItems 批量将数据库帖子模型转换为领域层帖子列表项
func toPostListItems(posts []models.Post) []domainpost.ListItem {
	if len(posts) == 0 {
		return []domainpost.ListItem{}
	}
	result := make([]domainpost.ListItem, len(posts))
	for i := range posts {
		result[i] = toPostListItem(&posts[i])
	}
	return result
}

// applyPostSavedStatus 将收藏状态应用到帖子列表项中
func applyPostSavedStatus(items []domainpost.ListItem, posts []models.Post, savedStatus map[uint]bool) {
	for i := range items {
		isSaved := savedStatus[posts[i].ID]
		items[i].IsSaved = &isSaved
	}
}

// applyPostSavedAndVoteStatus 将收藏状态和投票状态同时应用到帖子列表项中
func applyPostSavedAndVoteStatus(items []domainpost.ListItem, posts []models.Post, savedStatus map[uint]bool, voteStatus map[uint]int) {
	for i := range items {
		isSaved := savedStatus[posts[i].ID]
		userVote := voteStatus[posts[i].ID]
		items[i].IsSaved = &isSaved
		items[i].UserVote = &userVote
	}
}

// NewPostRepository 创建新的帖子仓储实例
func NewPostRepository(db *gorm.DB, cacheService cache.CacheService) ports.PostRepository {
	return &postRepository{
		db:         db,
		cache:      cacheService,
		keyBuilder: cache.NewCacheKeyBuilder("greendit"),
	}
}

// CreatePost 创建新帖子
// 前提：应用层已完成Title、Content块校验与摘要生成
func (s *postRepository) CreatePost(ctx context.Context, input domainpost.CreateInput) (uint, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	post, err := buildPostFromInput(input)
	if err != nil {
		return 0, err
	}

	// 设置默认值
	now := time.Now()
	post.CreatedAt = now
	post.UpdatedAt = now
	post.LastCommentAt = &now
	post.Score = 0
	post.ViewCount = 0
	post.CommentCount = 0

	// 在事务中执行创建操作
	err = db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(post).Error; err != nil {
			return newInternalError("创建帖子失败", err)
		}

		for i, block := range post.ContentBlocks {
			block.PostID = post.ID
			block.Order = i
			block.CreatedAt = now
			block.UpdatedAt = now
			if err := tx.Create(block).Error; err != nil {
				return newInternalError("创建内容块失败", err)
			}
		}

		// 更新计数
		if err := tx.Model(&models.User{}).Where("id = ?", post.UserID).UpdateColumn("post_count", gorm.Expr("post_count + 1")).Error; err != nil {
			return err
		}

		// 同步更新Community计数
		if err := tx.Model(&models.Community{}).Where("id = ?", post.CommunityID).UpdateColumn("post_count", gorm.Expr("post_count + 1")).Error; err != nil {
			return err
		}

		return nil
	})

	if err != nil {
		return 0, err
	}

	// 清除相关缓存
	s.invalidatePostListCaches(ctx, post.CommunityID)

	return post.ID, nil
}

// GetPostByID 根据ID获取帖子详情
func (s *postRepository) GetPostByID(ctx context.Context, id uint, viewerID *uint) (*domainpost.Detail, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)

	// 构建缓存键
	cacheKey := s.keyBuilder.Build(cache.PostDetailKey, strconv.Itoa(int(id)))

	// 尝试从缓存获取
	var post models.Post
	if s.cache != nil {
		err := s.cache.Get(ctx, cacheKey, &post)
		if err == nil {
			logger.Debug("Post found in cache", zap.Uint("post_id", id))
			s.enrichPostWithRealtimeViewCount(ctx, &post)

			// 默认值
			isSaved := false
			userVote := 0

			// 如果User已登录，检查收藏和投票状态
			if viewerID != nil {
				saved, savedErr := s.isPostSaved(*viewerID, post.ID)
				if savedErr == nil {
					isSaved = saved
				}

				voteStatus, voteErr := s.batchCheckPostsVoteStatus(*viewerID, []uint{post.ID})
				if voteErr == nil {
					userVote = voteStatus[post.ID]
				}
			}

			postDetail := toPostDetail(&post, userVote, isSaved)
			return postDetail, nil
		}
	}

	// 缓存未命中，从数据库查询
	err := db.
		// Optimization: Select only required fields to avoid over-fetching large 内容 fields
		Select("id, title, summary, score, view_count, comment_count, upvotes, downvotes, status, is_pinned, is_locked, user_id, community_id, created_at, updated_at").
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, username, avatar, karma, is_verified")
		}).
		Preload("Community", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, name, title, description, icon, subscribers, is_private")
		}).
		Preload("Tags", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, name, color, description, usage_count").Order("name ASC")
		}).
		Preload("ContentBlocks", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, post_id, type, \"order\", content, url, title, metadata").Order("\"order\"")
		}).
		First(&post, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newNotFoundError("帖子不存在")
		}
		serviceErr := newInternalError("查询帖子时发生错误", err).WithContext("get_post_by_id", 0, id)
		serviceErr.LogError()
		return nil, serviceErr
	}

	// 存储到缓存
	if s.cache != nil {
		if err := s.cache.Set(ctx, cacheKey, &post, ttlPostDetail); err != nil {
			logger.Warn("Failed to cache post", zap.Error(err), zap.Uint("post_id", id))
		}
	}

	// 默认值
	isSaved := false
	userVote := 0

	// 如果User已登录，检查收藏和投票状态
	if viewerID != nil {
		saved, savedErr := s.isPostSaved(*viewerID, post.ID)
		if savedErr == nil {
			isSaved = saved
		}

		voteStatus, voteErr := s.batchCheckPostsVoteStatus(*viewerID, []uint{post.ID})
		if voteErr == nil {
			userVote = voteStatus[post.ID]
		}
	}

	postDetail := toPostDetail(&post, userVote, isSaved)

	return postDetail, nil
}

// GetPosts 获取帖子列表 (支持游标分页: cursor)
func (s *postRepository) GetPosts(ctx context.Context, communityID *uint, userID *uint, sortBy string, limit int, cursor string, viewerID *uint) (*domaincommon.PaginatedListResult[domainpost.ListItem], error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)

	// 缓存策略 (仅针对第一页，即无 cursor 的情况)
	// 对于后续页，由于 cursor 变化多端，难以有效缓存，直接查库
	useCache := userID == nil && s.cache != nil && cursor == ""

	cacheKey := ""
	if useCache {
		// 缓存键不再包含 page，因为我们只缓存首页
		cacheKey = s.keyBuilder.GetPostsListKey(communityID, sortBy, 1, limit)

		// 尝试从缓存读取
		var cachedResult domaincommon.PaginatedListResult[models.Post] // 注意：缓存的是 model 结构
		if err := s.cache.Get(ctx, cacheKey, &cachedResult); err == nil {
			logger.Debug("Posts list found in cache", zap.String("sort_by", sortBy))

			// 将 model 转换为 DTO 并返回
			// 注意：这里需要处理收藏状态
			posts := cachedResult.Data

			// 为每个Post补充实时浏览量（批量从 Redis 获取待同步的浏览量）
			s.enrichPostsWithRealtimeViewCount(ctx, posts)

			items := toPostListItems(posts)

			if viewerID != nil && len(posts) > 0 {
				postIDs := make([]uint, len(posts))
				for i, p := range posts {
					postIDs[i] = p.ID
				}
				savedStatus, voteStatus, _ := s.fetchUserPostStates(*viewerID, postIDs)
				for i := range items {
					isSaved := savedStatus[posts[i].ID]
					userVote := voteStatus[posts[i].ID]
					items[i].IsSaved = &isSaved
					items[i].UserVote = &userVote
				}
			}

			return &domaincommon.PaginatedListResult[domainpost.ListItem]{
				Data:       items,
				NextCursor: cachedResult.NextCursor,
				HasMore:    cachedResult.HasMore,
			}, nil
		}
	}

	// 2. 构建查询
	query := db.Model(&models.Post{})
	if communityID != nil {
		query = query.Where("community_id = ? AND deleted_at IS NULL", *communityID)
	} else if userID != nil {
		query = query.Where("user_id = ? AND deleted_at IS NULL", *userID)
	} else {
		query = query.Where("deleted_at IS NULL AND status = ?", models.PostStatusPublished)
	}

	// 3. 游标过滤逻辑
	// 如果提供了游标，解析并添加 WHERE 条件
	if cursor != "" {
		var cursorObj PostCursor
		if err := DecodeCursor(cursor, &cursorObj); err != nil {
			return nil, newValidationError("无效的分页游标")
		}

		if sortBy == "hot" || sortBy == "top" {
			// 按分数排序 (score DESC, created_at DESC, id DESC)
			query = query.Where(
				"(score < ?) OR (score = ? AND created_at < ?) OR (score = ? AND created_at = ? AND id < ?)",
				cursorObj.Score, cursorObj.Score, cursorObj.CreatedAt, cursorObj.Score, cursorObj.CreatedAt, cursorObj.ID,
			)
		} else {
			// 按时间排序 (created_at DESC, id DESC)
			query = query.Where(
				"(created_at < ?) OR (created_at = ? AND id < ?)",
				cursorObj.CreatedAt, cursorObj.CreatedAt, cursorObj.ID,
			)
		}
	}

	// 4. 排序逻辑
	if sortBy == "hot" || sortBy == "top" {
		query = query.Order("score DESC, created_at DESC, id DESC")
	} else {
		query = query.Order("created_at DESC, id DESC")
	}

	// 5. 分页策略: Limit + 1
	// 查询比请求多一条的数据，用来判断是否有下一页
	query = query.Limit(limit + 1)

	// 6. 执行查询
	var posts []models.Post
	if err := query.
		// Optimization: Select only required fields to avoid over-fetching large 内容 fields
		Select("id, title, summary, score, view_count, comment_count, status, is_pinned, user_id, community_id, created_at").
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, username, avatar")
		}).
		Preload("Community", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, name, icon")
		}).
		Find(&posts).Error; err != nil {
		return nil, newInternalError("查询帖子列表失败", err)
	}

	// 7. 处理分页结果
	hasMore := false
	nextCursor := ""

	if len(posts) > limit {
		hasMore = true
		posts = posts[:limit] // 截断多余的一条

		// 生成下一页的游标
		lastPost := posts[len(posts)-1]
		nextCursorObj := PostCursor{
			Score:     lastPost.Score,
			CreatedAt: lastPost.CreatedAt,
			ID:        lastPost.ID,
		}
		nextCursor = EncodeCursor(nextCursorObj)
	}

	// 为每个Post补充实时浏览量（批量从 Redis 获取待同步的浏览量）
	// 注意：在截断后执行，避免对多查的那一条做无用的 Redis 查询
	s.enrichPostsWithRealtimeViewCount(ctx, posts)

	// 8. 写入缓存 (如果需要)
	if useCache && len(posts) > 0 {
		// 注意：这里缓存的是 PaginatedListResult[models.Post]
		cachedData := domaincommon.PaginatedListResult[models.Post]{
			Data:       posts,
			NextCursor: nextCursor,
			HasMore:    hasMore,
		}
		// 缓存 5 分钟 (优化：从 2 分钟增加到 5 分钟，降低高频查询时的 DB 压力)
		if err := s.cache.Set(ctx, cacheKey, cachedData, ttlPostList); err != nil {
			logger.Warn("Failed to cache posts list", zap.Error(err))
		}
	}

	// 9. 转换为 DTO 并补充用户状态
	items := toPostListItems(posts)

	if viewerID != nil && len(items) > 0 {
		postIDs := make([]uint, len(posts))
		for i, p := range posts {
			postIDs[i] = p.ID
		}
		savedStatus, voteStatus, _ := s.fetchUserPostStates(*viewerID, postIDs)

		for i := range items {
			isSaved := savedStatus[posts[i].ID]
			userVote := voteStatus[posts[i].ID]
			items[i].IsSaved = &isSaved
			items[i].UserVote = &userVote
		}
	}

	return &domaincommon.PaginatedListResult[domainpost.ListItem]{
		Data:       items,
		NextCursor: nextCursor,
		HasMore:    hasMore,
	}, nil
}

// GetPostsWithQuery 获取帖子列表(支持查询参数)
func (s *postRepository) GetPostsWithQuery(ctx context.Context, communityID *uint, userID *uint, orderBy, orderDirection, search, timeRange string, page, limit int, viewerID *uint) ([]domainpost.ListItem, int64, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)

	// 构建缓存键（使用新参数，包括时间范围）
	cacheKey := s.keyBuilder.Build("posts:query", orderBy, orderDirection, search, timeRange, strconv.Itoa(page), strconv.Itoa(limit))

	// 对于User特定查询，不使用缓存（避免权限问题）
	useCache := userID == nil && s.cache != nil

	if useCache {
		// 尝试从缓存获取
		type CachedPostsResult struct {
			Posts []models.Post `json:"posts"`
			Total int64         `json:"total"`
		}

		var cachedResult CachedPostsResult
		if err := s.cache.Get(ctx, cacheKey, &cachedResult); err == nil {
			logger.Debug("Posts list found in cache",
				zap.String("order_by", orderBy),
				zap.String("order_direction", orderDirection),
				zap.String("search", search),
				zap.Int("page", page),
				zap.Int("limit", limit))

			// 为每个Post补充实时浏览量（批量从 Redis 获取待同步的浏览量）
			s.enrichPostsWithRealtimeViewCount(ctx, cachedResult.Posts)

			items := toPostListItems(cachedResult.Posts)

			// 如果User已登录，则检查收藏状态
			if viewerID != nil {
				postIDs := make([]uint, len(cachedResult.Posts))
				for i, p := range cachedResult.Posts {
					postIDs[i] = p.ID
				}

				savedStatus, voteStatus, err := s.fetchUserPostStates(*viewerID, postIDs)
				if err != nil {
					if savedStatus == nil {
						// 如果检查失败，记录日志但继续，收藏状态将为null（未登录状态）
						logger.Warn("Failed to check saved status for cached posts", zap.Error(err))
						return items, cachedResult.Total, nil
					}
					// 如果检查失败，记录日志但继续，投票状态将为0
					logger.Warn("Failed to check vote status for cached posts", zap.Error(err))
					applyPostSavedStatus(items, cachedResult.Posts, savedStatus)
					return items, cachedResult.Total, nil
				}

				applyPostSavedAndVoteStatus(items, cachedResult.Posts, savedStatus, voteStatus)
				return items, cachedResult.Total, nil
			}

			// 未登录User：is_saved 为 null
			return items, cachedResult.Total, nil
		}
	}

	// 构建查询条件
	var conditions []string
	var args []interface{}

	// Post状态条件
	conditions = append(conditions, "status = ? AND deleted_at IS NULL")
	args = append(args, models.PostStatusPublished)

	if communityID != nil {
		conditions = append(conditions, "community_id = ?")
		args = append(args, *communityID)
	}
	if userID != nil {
		conditions = append(conditions, "user_id = ?")
		args = append(args, *userID)
	}

	// 时间范围筛选
	if timeRange != "" && timeRange != "all" {
		var duration time.Duration
		switch timeRange {
		case "hour":
			duration = 1 * time.Hour
		case "day":
			duration = 24 * time.Hour
		case "week":
			duration = 7 * 24 * time.Hour
		case "month":
			duration = 30 * 24 * time.Hour
		case "year":
			duration = 365 * 24 * time.Hour
		}

		if duration > 0 {
			timeLimit := time.Now().Add(-duration)
			conditions = append(conditions, "created_at >= ?")
			args = append(args, timeLimit)
		}
	}

	// 搜索条件
	if search != "" {
		conditions = append(conditions, "(title LIKE ? OR content_blocks LIKE ?)")
		args = append(args, "%"+search+"%", "%"+search+"%")
	}

	// 构建查询
	baseQuery := db.Model(&models.Post{})
	if len(conditions) > 0 {
		queryStr := ""
		for i, condition := range conditions {
			if i > 0 {
				queryStr += " AND "
			}
			queryStr += condition
		}
		baseQuery = baseQuery.Where(queryStr, args...)
	}

	// 获取总数
	var total int64
	countQuery := db.Model(&models.Post{})
	if len(conditions) > 0 {
		queryStr := ""
		for i, condition := range conditions {
			if i > 0 {
				queryStr += " AND "
			}
			queryStr += condition
		}
		countQuery = countQuery.Where(queryStr, args...)
	}
	if err := countQuery.Count(&total).Error; err != nil {
		return nil, 0, newInternalError("查询帖子总数失败", err)
	}

	// 构建排序条件
	orderClause := "created_at DESC" // 默认排序
	if orderBy != "" {
		// 验证排序字段（白名单机制）
		allowedFields := map[string]bool{
			"created_at":    true,
			"updated_at":    true,
			"score":         true,
			"view_count":    true,
			"comment_count": true,
			"upvotes":       true,
			"downvotes":     true,
			"id":            true,
		}

		validOrderBy := ValidateOrderBy(orderBy, allowedFields)
		if validOrderBy != "" {
			orderDir := "DESC"
			if orderDirection != "" {
				if orderDirection == "asc" {
					orderDir = "ASC"
				}
			}
			orderClause = validOrderBy + " " + orderDir
		}

		// 注意：上升Post的特殊处理需要通过请求参数来识别
		// 由于当前函数签名中没有rising参数，暂时移除特殊过滤逻辑
		// 上升Post逻辑将在后续版本中通过请求上下文或修改函数签名来实现
	}

	// 计算偏移量
	offset := (page - 1) * limit

	// 获取Post数据 - 使用fresh query
	var posts []models.Post
	err := baseQuery.
		// Optimization: Select only required fields to avoid over-fetching large 内容 fields or unused columns
		// Note: User fields are limited to those in UserMinimalDTO (id, username, avatar)
		Select("id, title, summary, score, view_count, comment_count, status, is_pinned, user_id, community_id, created_at").
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, username, avatar")
		}).
		Preload("Community", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, name, icon")
		}).
		Order(orderClause).
		Limit(limit).
		Offset(offset).
		Find(&posts).Error

	if err != nil {
		serviceErr := newInternalError("查询帖子失败", err).WithContext("get_posts_with_query", 0, 0)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	// 为每个Post补充实时浏览量（批量从 Redis 获取待同步的浏览量）
	s.enrichPostsWithRealtimeViewCount(ctx, posts)

	// 缓存结果（仅对公开查询）
	if useCache {
		type CachedPostsResult struct {
			Posts []models.Post `json:"posts"`
			Total int64         `json:"total"`
		}
		cachedResult := CachedPostsResult{
			Posts: posts,
			Total: total,
		}

		// 设置缓存时间
		if err := s.cache.Set(ctx, cacheKey, cachedResult, ttlPostList); err != nil {
			logger.Warn("Failed to cache posts list", zap.Error(err))
		}
	}

	items := toPostListItems(posts)

	// 如果User已登录，则检查收藏状态
	if viewerID != nil {
		postIDs := make([]uint, len(posts))
		for i, p := range posts {
			postIDs[i] = p.ID
		}

		savedStatus, voteStatus, err := s.fetchUserPostStates(*viewerID, postIDs)
		if err != nil {
			if savedStatus == nil {
				// 如果检查失败，记录日志但继续，收藏状态将为null（未登录状态）
				logger.Warn("Failed to check saved status for posts from DB", zap.Error(err))
				return items, total, nil
			}
			// 如果检查失败，记录日志但继续，投票状态将为"none"
			logger.Warn("Failed to check vote status for posts from DB", zap.Error(err))
			applyPostSavedStatus(items, posts, savedStatus)
			return items, total, nil
		}

		applyPostSavedAndVoteStatus(items, posts, savedStatus, voteStatus)
		return items, total, nil
	}

	// 未登录User：is_saved 为 null
	return items, total, nil
}

// UpdatePost 更新帖子
// 前提：应用层已完成字段白名单过滤、Content块校验与"至少一个有效更新"校验
func (s *postRepository) UpdatePost(ctx context.Context, postID uint, userID uint, updates map[string]interface{}) error {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	// 验证Post所有权（DB 级别）
	post, err := validatePostOwnership(db, postID, userID)
	if err != nil {
		return err
	}

	// 提取已校验的Content块
	var contentBlocksUpdate interface{}
	if raw, ok := updates["content_blocks_update"]; ok {
		contentBlocksUpdate = raw
		delete(updates, "content_blocks_update")
	}

	// 在事务中执行更新操作
	err = executeInTransaction(db, func(tx *gorm.DB) error {
		// 更新基本字段
		if len(updates) > 0 {
			updates["updated_at"] = time.Now()
			if err := tx.Model(post).Updates(updates).Error; err != nil {
				return newInternalError("更新帖子失败", err)
			}
		}

		// 更新Content块（如果提供，已由应用层校验）
		if contentBlocksUpdate != nil {
			// 删除原有Content块
			if err := tx.Where("post_id = ?", postID).Delete(&models.ContentBlock{}).Error; err != nil {
				return newInternalError("删除原有内容块失败", err)
			}

			// 创建新的Content块
			if blockRequests, ok := contentBlocksUpdate.([]domainpost.ContentBlockInput); ok {
				now := time.Now()
				for i, blockReq := range blockRequests {
					// 将 map[string]interface{} 转换为 datatypes.JSON
					var metadataJSON datatypes.JSON
					if len(blockReq.Metadata) > 0 {
						metadataBytes, err := json.Marshal(blockReq.Metadata)
						if err != nil {
							return newInternalError("序列化内容块元数据失败", err)
						}
						metadataJSON = metadataBytes
					}

					block := &models.ContentBlock{
						PostID:    postID,
						Type:      models.ContentBlockType(blockReq.Type),
						Order:     i,
						Content:   blockReq.Content,
						URL:       blockReq.URL,
						Title:     blockReq.Title,
						Metadata:  metadataJSON,
						CreatedAt: now,
						UpdatedAt: now,
					}
					if err := tx.Create(block).Error; err != nil {
						return newInternalError("创建内容块失败", err)
					}
				}
			}
		}

		return nil
	})

	if err != nil {
		return err
	}

	// 清除相关缓存
	s.invalidatePostCache(ctx, postID)
	s.invalidatePostListCaches(ctx, post.CommunityID)

	return nil
}

// DeletePost 删除帖子
func (s *postRepository) DeletePost(ctx context.Context, postID uint, userID uint) error {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	// 验证Post所有权
	_, err := validatePostOwnership(db, postID, userID)
	if err != nil {
		return err
	}

	// 在事务中执行删除操作
	err = executeInTransaction(db, func(tx *gorm.DB) error {
		// 获取Post信息用于更新计数
		post, err := validatePostExists(tx, postID)
		if err != nil {
			return err
		}

		// 软删除Post
		if err := tx.Delete(post).Error; err != nil {
			serviceErr := newInternalError("删除帖子失败", err).WithContext("delete_post", userID, postID)
			serviceErr.LogError()
			return serviceErr
		}

		// 更新UserPost计数
		if err := tx.Model(&models.User{}).
			Where("id = ?", post.UserID).
			UpdateColumn("post_count", gorm.Expr("CASE WHEN post_count > 0 THEN post_count - 1 ELSE 0 END")).Error; err != nil {
			serviceErr := newInternalError("更新用户帖子计数失败", err).WithContext("delete_post", userID, postID)
			serviceErr.LogError()
			return serviceErr
		}

		// 更新CommunityPost计数
		if err := tx.Model(&models.Community{}).
			Where("id = ?", post.CommunityID).
			UpdateColumn("post_count", gorm.Expr("CASE WHEN post_count > 0 THEN post_count - 1 ELSE 0 END")).Error; err != nil {
			serviceErr := newInternalError("更新社区帖子计数失败", err).WithContext("delete_post", userID, postID)
			serviceErr.LogError()
			return serviceErr
		}

		return nil
	})

	if err != nil {
		return err
	}

	// 清除相关缓存
	s.invalidatePostCache(ctx, postID)
	s.invalidatePostListCaches(ctx, 0) // 删除帖子影响所有列表，使用0表示全部

	return nil
}

// IncrementViewCount 增加帖子浏览量
func (s *postRepository) IncrementViewCount(ctx context.Context, postID uint) error {
	ctx = contextOrBackground(ctx)

	// 使用Redis计数器进行批量更新，减少数据库压力
	if s.cache != nil {
		viewCountKey := s.keyBuilder.Build("post:views", strconv.Itoa(int(postID)))

		// 增加Redis中的计数
		newCount, err := s.cache.IncrBy(ctx, viewCountKey, 1)
		if err == nil {
			// 设置键的过期时间（1小时），防止计数器永久存在
			err := s.cache.Expire(ctx, viewCountKey, 1*time.Hour)
			if err != nil {
				return err
			}

			// 每10次浏览时批量更新数据库
			if newCount%10 == 0 {
				go func() {
					// 异步更新数据库，批量增加10次浏览
					if err := s.batchUpdateViewCount(postID, 10); err != nil {
						logger.Warn("Failed to update view count in database",
							zap.Error(err),
							zap.Uint("post_id", postID),
							zap.Int64("batch_count", 10))
					} else {
						// 更新成功后减去已同步的数量，而不是删除计数器
						// 这样可以保持准确的实时浏览量
						ctx = contextOrBackground(ctx)
						_, err := s.cache.IncrBy(ctx, viewCountKey, -10)
						if err != nil {
							logger.Warn("Failed to decrement view count in Redis",
								zap.Error(err),
								zap.Uint("post_id", postID))
							return
						}
						// 清除Post详情缓存，确保下次获取时从数据库重新加载
						s.invalidatePostCache(ctx, postID)
						// 注意：我们不再清除列表缓存 s.invalidatePostListCaches(ctx, 0)
						// 因为高频的浏览量更新会导致列表缓存频繁失效（每10次浏览就失效一次）
						// 列表页的浏览量允许有短暂的延迟（由列表缓存TTL决定，目前为2分钟）
						// 这样可以显著提高列表页的缓存命中率和性能
					}
				}()
			}
			return nil
		}
	}

	// Redis不可用时，直接更新数据库
	if err := s.updateViewCount(postID); err != nil {
		serviceErr := newInternalError("更新浏览量失败", err).WithContext("increment_view_count", 0, postID)
		serviceErr.LogError()
		return serviceErr
	}

	// 清除Post详情缓存
	s.invalidatePostCache(ctx, postID)

	return nil
}

// invalidatePostCache 清除单个帖子的缓存
func (s *postRepository) invalidatePostCache(ctx context.Context, postID uint) {
	if s.cache == nil {
		return
	}

	ctx = contextOrBackground(ctx)
	cacheKey := s.keyBuilder.Build(cache.PostDetailKey, strconv.Itoa(int(postID)))
	if err := s.cache.Delete(ctx, cacheKey); err != nil {
		logger.Warn("Failed to invalidate post cache",
			zap.Error(err),
			zap.Uint("post_id", postID))
	}
}

// invalidatePostListCaches 清除帖子列表相关缓存
func (s *postRepository) invalidatePostListCaches(ctx context.Context, communityID uint) {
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

// enrichPostWithRealtimeViewCount 为帖子补充实时浏览量
func (s *postRepository) enrichPostWithRealtimeViewCount(ctx context.Context, post *models.Post) {
	if s.cache == nil {
		return
	}

	ctx = contextOrBackground(ctx)
	viewCountKey := s.keyBuilder.Build("post:views", strconv.Itoa(int(post.ID)))

	// 获取Redis中待更新的浏览量
	var pendingViews int64
	if err := s.cache.Get(ctx, viewCountKey, &pendingViews); err == nil && pendingViews > 0 {
		post.ViewCount = post.ViewCount + int(pendingViews)
	}
}

// enrichPostsWithRealtimeViewCount 批量为帖子补充实时浏览量
func (s *postRepository) enrichPostsWithRealtimeViewCount(ctx context.Context, posts []models.Post) {
	if s.cache == nil || len(posts) == 0 {
		return
	}

	ctx = contextOrBackground(ctx)
	keys := make([]string, len(posts))
	for i, post := range posts {
		keys[i] = s.keyBuilder.Build("post:views", strconv.Itoa(int(post.ID)))
	}

	// 批量获取Redis中待更新的浏览量
	results, err := s.cache.GetMultiple(ctx, keys)
	if err != nil {
		logger.Warn("Failed to batch get post views", zap.Error(err))
		return
	}

	for i, post := range posts {
		key := keys[i]
		if val, ok := results[key]; ok {
			// GetMultiple 通过 json.Unmarshal 反序列化到 interface{}
			// Redis 数值在泛型反序列化中通常为 float64
			switch v := val.(type) {
			case float64:
				if v > 0 {
					posts[i].ViewCount = post.ViewCount + int(v)
				}
			case int64:
				if v > 0 {
					posts[i].ViewCount = post.ViewCount + int(v)
				}
			case int:
				if v > 0 {
					posts[i].ViewCount = post.ViewCount + v
				}
			}
		}
	}
}

// 直接数据库访问的辅助方法

// updateViewCount 更新浏览次数
func (s *postRepository) updateViewCount(id uint) error {
	return s.db.Model(&models.Post{}).Where("id = ?", id).
		UpdateColumn("view_count", gorm.Expr("view_count + 1")).Error
}

// batchUpdateViewCount 批量更新浏览次数
func (s *postRepository) batchUpdateViewCount(id uint, count int64) error {
	return s.db.Model(&models.Post{}).Where("id = ?", id).
		UpdateColumn("view_count", gorm.Expr("view_count + ?", count)).Error
}

// fetchUserPostStates concurrently fetches saved status and vote status for a list of posts
func (s *postRepository) fetchUserPostStates(userID uint, postIDs []uint) (map[uint]bool, map[uint]int, error) {
	var (
		savedStatus map[uint]bool
		voteStatus  map[uint]int
		savedErr    error
		voteErr     error
		wg          sync.WaitGroup
	)

	wg.Add(2)

	go func() {
		defer wg.Done()
		savedStatus, savedErr = s.batchCheckPostsSaved(userID, postIDs)
	}()

	go func() {
		defer wg.Done()
		voteStatus, voteErr = s.batchCheckPostsVoteStatus(userID, postIDs)
	}()

	wg.Wait()

	if savedErr != nil {
		return nil, nil, savedErr
	}
	if voteErr != nil {
		return savedStatus, nil, voteErr
	}

	return savedStatus, voteStatus, nil
}

// isPostSaved 检查帖子是否已被收藏
func (s *postRepository) isPostSaved(userID, postID uint) (bool, error) {
	result, err := s.batchCheckPostsSaved(userID, []uint{postID})
	if err != nil {
		return false, err
	}
	return result[postID], nil
}

// batchCheckPostsSaved 批量检查多个帖子是否已被收藏
func (s *postRepository) batchCheckPostsSaved(userID uint, postIDs []uint) (map[uint]bool, error) {
	result := make(map[uint]bool, len(postIDs))

	// 为所有PostID初始化为false
	for _, postID := range postIDs {
		result[postID] = false
	}

	// 如果没有PostID需要检查，直接返回
	if len(postIDs) == 0 {
		return result, nil
	}

	var missingPostIDs []uint

	// 1. 尝试从缓存批量获取
	if s.cache != nil {
		keys := make([]string, len(postIDs))
		keyToPostID := make(map[string]uint, len(postIDs))

		for i, postID := range postIDs {
			key := s.keyBuilder.Build(cache.SavedPostKey, strconv.Itoa(int(userID)), strconv.Itoa(int(postID)))
			keys[i] = key
			keyToPostID[key] = postID
		}

		cachedStatus, err := s.cache.GetMultiple(contextOrBackground(nil), keys)
		if err == nil {
			// 处理缓存命中
			for key, val := range cachedStatus {
				if postID, ok := keyToPostID[key]; ok {
					if v, ok := val.(bool); ok {
						result[postID] = v
					}
				}
			}

			// 找出缓存未命中的ID
			for _, key := range keys {
				if _, found := cachedStatus[key]; !found {
					if postID, ok := keyToPostID[key]; ok {
						missingPostIDs = append(missingPostIDs, postID)
					}
				}
			}
		} else {
			logger.Warn("Failed to batch get saved status from cache", zap.Error(err))
			missingPostIDs = postIDs
		}
	} else {
		missingPostIDs = postIDs
	}

	// 2. 查询数据库获取缺失项
	if len(missingPostIDs) > 0 {
		// 查询User收藏的PostID列表
		var savedPostIDs []uint
		err := s.db.Table("saved_posts").
			Where("user_id = ? AND post_id IN (?)", userID, missingPostIDs).
			Pluck("post_id", &savedPostIDs).Error

		if err != nil {
			return nil, err
		}

		// 构建DB命中结果
		savedMap := make(map[uint]bool)
		for _, id := range savedPostIDs {
			savedMap[id] = true
			result[id] = true
		}

		// 3. 异步回填缓存
		if s.cache != nil {
			items := make(map[string]interface{})
			for _, postID := range missingPostIDs {
				isSaved := savedMap[postID]
				key := s.keyBuilder.Build(cache.SavedPostKey, strconv.Itoa(int(userID)), strconv.Itoa(int(postID)))
				items[key] = isSaved
			}

			if len(items) > 0 {
				go func() {
					if err := s.cache.SetMultiple(contextOrBackground(nil), items, ttlSavedStatus); err != nil {
						logger.Warn("Failed to populate saved status cache", zap.Error(err))
					}
				}()
			}
		}
	}

	return result, nil
}

// batchCheckPostsVoteStatus 批量检查多个帖子的投票状态
func (s *postRepository) batchCheckPostsVoteStatus(userID uint, postIDs []uint) (map[uint]int, error) {
	result := make(map[uint]int, len(postIDs))

	// 为所有PostID初始化为0（未投票）
	for _, postID := range postIDs {
		result[postID] = 0
	}

	// 如果没有PostID需要检查，直接返回
	if len(postIDs) == 0 {
		return result, nil
	}

	var missingPostIDs []uint

	// 1. 尝试从缓存批量获取
	if s.cache != nil {
		keys := make([]string, len(postIDs))
		keyToPostID := make(map[string]uint, len(postIDs))

		for i, postID := range postIDs {
			// 缓存 key 格式需与 VoteRepository 一致：prefix:vote:post:userID:postID
			key := s.keyBuilder.Build(cache.VoteKey, "post", strconv.Itoa(int(userID)), strconv.Itoa(int(postID)))
			keys[i] = key
			keyToPostID[key] = postID
		}

		cachedVotes, err := s.cache.GetMultiple(contextOrBackground(nil), keys)
		if err == nil {
			// 处理缓存命中
			for key, val := range cachedVotes {
				if postID, ok := keyToPostID[key]; ok {
					switch v := val.(type) {
					case float64:
						result[postID] = int(v)
					case int:
						result[postID] = v
					case int64:
						result[postID] = int(v)
					}
				}
			}

			// 找出缓存未命中的ID
			for _, key := range keys {
				if _, found := cachedVotes[key]; !found {
					if postID, ok := keyToPostID[key]; ok {
						missingPostIDs = append(missingPostIDs, postID)
					}
				}
			}
		} else {
			logger.Warn("Failed to batch get vote status from cache", zap.Error(err))
			missingPostIDs = postIDs
		}
	} else {
		missingPostIDs = postIDs
	}

	// 2. 查询数据库获取缺失项
	if len(missingPostIDs) > 0 {
		type voteResult struct {
			PostID   uint `gorm:"column:post_id"`
			IsUpvote bool `gorm:"column:is_upvote"`
		}
		var voteResults []voteResult

		// Optimization: Use Scan with a lightweight struct to avoid overhead of full Vote model
		// and pointer allocations for PostID.
		err := s.db.Model(&models.Vote{}).
			Select("post_id, is_upvote").
			Where("user_id = ? AND post_id IN (?)", userID, missingPostIDs).
			Scan(&voteResults).Error

		if err != nil {
			return nil, err
		}

		dbHits := make(map[uint]int)
		for _, v := range voteResults {
			val := -1
			if v.IsUpvote {
				val = 1
			}
			result[v.PostID] = val
			dbHits[v.PostID] = val
		}

		// 3. 异步回填缓存
		if s.cache != nil {
			items := make(map[string]interface{})
			for _, postID := range missingPostIDs {
				val := 0
				if v, ok := dbHits[postID]; ok {
					val = v
				}
				key := s.keyBuilder.Build(cache.VoteKey, "post", strconv.Itoa(int(userID)), strconv.Itoa(int(postID)))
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
