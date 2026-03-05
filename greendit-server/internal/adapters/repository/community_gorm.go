// Package repository 社区数据访问实现
package repository

import (
	"context"
	"errors"
	domaincommunity "greendit-server/internal/domain/community"
	domainpost "greendit-server/internal/domain/post"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/models"
	"greendit-server/internal/ports"
	"strconv"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// postListSelectFields 定义帖子列表查询时需要选择的字段
// 避免查询不必要的字段（如 updated_at, deleted_at, last_comment_at 等）以提高性能
const postListSelectFields = "id, title, summary, score, view_count, comment_count, status, is_pinned, user_id, community_id, created_at"

// communityRepository 社区数据访问的具体实现
type communityRepository struct {
	db         *gorm.DB
	cache      cache.CacheService
	keyBuilder *cache.CacheKeyBuilder
}

// toCommunityUserSummary 将数据库用户模型转换为社区关联的用户摘要
func toCommunityUserSummary(user *models.User) *domaincommunity.UserSummary {
	if user == nil {
		return nil
	}
	return &domaincommunity.UserSummary{
		ID:         user.ID,
		Username:   user.Username,
		Avatar:     user.Avatar,
		Karma:      user.Karma,
		IsVerified: user.IsVerified,
	}
}

// toCommunityUserSummaries 批量将数据库用户模型转换为社区关联的用户摘要列表
func toCommunityUserSummaries(users []models.User) []domaincommunity.UserSummary {
	if len(users) == 0 {
		return []domaincommunity.UserSummary{}
	}
	result := make([]domaincommunity.UserSummary, len(users))
	for i, user := range users {
		if mapped := toCommunityUserSummary(&user); mapped != nil {
			result[i] = *mapped
		}
	}
	return result
}

// toDomainCommunity 将数据库社区模型转换为领域层社区对象
func toDomainCommunity(community *models.Community) *domaincommunity.Community {
	if community == nil {
		return nil
	}
	return &domaincommunity.Community{
		ID:              community.ID,
		Name:            community.Name,
		Title:           community.Title,
		Description:     community.Description,
		Icon:            community.Icon,
		Banner:          community.Banner,
		Category:        community.Category,
		Language:        community.Language,
		Rules:           community.Rules,
		Guidelines:      community.Guidelines,
		Subscribers:     community.Subscribers,
		PostCount:       community.PostCount,
		IsPrivate:       community.IsPrivate,
		IsArchived:      community.IsArchived,
		RequireApproval: community.RequireApproval,
		IsSubscribed:    community.IsSubscribed,
		OwnerID:         community.OwnerID,
		Owner:           toCommunityUserSummary(community.User),
		CreatedAt:       community.CreatedAt,
		UpdatedAt:       community.UpdatedAt,
	}
}

// toDomainCommunities 批量将数据库社区模型转换为领域层社区对象列表
func toDomainCommunities(communities []models.Community) []domaincommunity.Community {
	if len(communities) == 0 {
		return []domaincommunity.Community{}
	}
	result := make([]domaincommunity.Community, len(communities))
	for i := range communities {
		community := communities[i]
		if mapped := toDomainCommunity(&community); mapped != nil {
			result[i] = *mapped
		}
	}
	return result
}

// toDomainPostUserMinimal 将数据库用户模型转换为帖子关联的最小用户信息
func toDomainPostUserMinimal(user *models.User) *domainpost.UserMinimal {
	if user == nil {
		return nil
	}
	return &domainpost.UserMinimal{
		ID:       user.ID,
		Username: user.Username,
		Avatar:   user.Avatar,
	}
}

// toDomainPostCommunityMinimal 将数据库社区模型转换为帖子关联的最小社区信息
func toDomainPostCommunityMinimal(community *models.Community) *domainpost.CommunityMinimal {
	if community == nil {
		return nil
	}
	return &domainpost.CommunityMinimal{
		ID:   community.ID,
		Name: community.Name,
		Icon: community.Icon,
	}
}

// toDomainPostListItem 将数据库帖子模型转换为领域层帖子列表项
func toDomainPostListItem(post models.Post) domainpost.ListItem {
	return domainpost.ListItem{
		ID:           post.ID,
		Title:        post.Title,
		Summary:      post.Summary,
		Score:        post.Score,
		ViewCount:    post.ViewCount,
		CommentCount: post.CommentCount,
		Status:       domainpost.PostStatus(post.Status),
		IsPinned:     post.IsPinned,
		UserID:       post.UserID,
		CommunityID:  post.CommunityID,
		CreatedAt:    post.CreatedAt,
		User:         toDomainPostUserMinimal(post.User),
		Community:    toDomainPostCommunityMinimal(post.Community),
	}
}

// toDomainPostListItems 批量将数据库帖子模型转换为领域层帖子列表项
func toDomainPostListItems(posts []models.Post) []domainpost.ListItem {
	if len(posts) == 0 {
		return []domainpost.ListItem{}
	}
	result := make([]domainpost.ListItem, len(posts))
	for i, post := range posts {
		result[i] = toDomainPostListItem(post)
	}
	return result
}

// toDomainSubscriptionStats 将数据库订阅统计模型转换为领域层订阅统计
func toDomainSubscriptionStats(stats *models.CommunitySubscriptionStats) *domaincommunity.SubscriptionStats {
	if stats == nil {
		return nil
	}
	return &domaincommunity.SubscriptionStats{
		CommunityID:       stats.CommunityID,
		SubscribersCount:  stats.SubscribersCount,
		ActiveSubscribers: stats.ActiveSubscribers,
	}
}

// NewCommunityRepository 创建新的社区仓储实例
func NewCommunityRepository(db *gorm.DB, cacheService cache.CacheService) ports.CommunityRepository {
	return &communityRepository{
		db:         db,
		cache:      cacheService,
		keyBuilder: cache.NewCacheKeyBuilder("greendit"),
	}
}

// CreateCommunity 创建新社区
func (s *communityRepository) CreateCommunity(ctx context.Context, input domaincommunity.CreateInput) (uint, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	community := &models.Community{
		Name:        input.Name,
		Title:       input.Title,
		Description: input.Description,
		Rules:       input.Rules,
		Icon:        input.Icon,
		Banner:      input.Banner,
		OwnerID:     input.OwnerID,
	}

	// 验证User是否存在
	err := checkUserExists(db, community.OwnerID)
	if err != nil {
		return 0, err
	}

	// 设置默认值
	community.PostCount = 0
	community.Subscribers = 0 // 初始为0，创建后再订阅

	// 使用事务确保创建Community和订阅的原子性
	err = db.Transaction(func(tx *gorm.DB) error {
		// 创建Community
		if err := tx.Create(community).Error; err != nil {
			serviceErr := newInternalError("创建社区失败", err).WithContext("create_community", community.OwnerID, 0)
			serviceErr.LogError()
			return serviceErr
		}

		// 创建者自动订阅Community
		subscription := &models.CommunitySubscription{
			UserID:              community.OwnerID,
			CommunityID:         community.ID,
			NotificationEnabled: true, // 默认启用通知
		}

		if err := tx.Create(subscription).Error; err != nil {
			serviceErr := newInternalError("创建创建者订阅记录失败", err).WithContext("create_community", community.OwnerID, community.ID)
			serviceErr.LogError()
			return serviceErr
		}

		// 更新Community和User统计
		if err := tx.Model(&models.Community{}).
			Where("id = ?", community.ID).
			Update("subscribers", 1).Error; err != nil {
			serviceErr := newInternalError("更新社区订阅统计失败", err).WithContext("create_community", community.OwnerID, community.ID)
			serviceErr.LogError()
			return serviceErr
		}

		if err := tx.Model(&models.User{}).
			Where("id = ?", community.OwnerID).
			Update("subscribed_communities_count", gorm.Expr("subscribed_communities_count + 1")).Error; err != nil {
			serviceErr := newInternalError("更新用户订阅统计失败", err).WithContext("create_community", community.OwnerID, community.ID)
			serviceErr.LogError()
			return serviceErr
		}

		return nil
	})

	// 事务成功后，清除相关缓存
	if err == nil {
		s.clearCommunityCache(ctx, community.ID, community.Name)
	}

	if err != nil {
		return 0, err
	}
	return community.ID, nil
}

// clearCommunityCache 清除社区相关缓存
func (s *communityRepository) clearCommunityCache(ctx context.Context, communityID uint, communityName string) {
	if s.cache == nil {
		return
	}

	ctx = contextOrBackground(ctx)

	// 清除CommunityName缓存
	if communityName != "" {
		nameCacheKey := s.keyBuilder.Build(cache.CommunityKey, "name", communityName)
		if err := s.cache.Delete(ctx, nameCacheKey); err != nil {
			logger.Warn("Failed to clear community name cache", zap.Error(err), zap.String("name", communityName))
		}
	}

	// 清除CommunityID缓存
	if communityID > 0 {
		idCacheKey := s.keyBuilder.Build(cache.CommunityKey, strconv.Itoa(int(communityID)))
		if err := s.cache.Delete(ctx, idCacheKey); err != nil {
			logger.Warn("Failed to clear community ID cache", zap.Error(err), zap.Uint("id", communityID))
		}
	}
}

// GetCommunityByName 根据名称获取社区
func (s *communityRepository) GetCommunityByName(ctx context.Context, name string) (*domaincommunity.Community, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)
	// 尝试从缓存获取
	cacheKey := s.keyBuilder.Build(cache.CommunityKey, "name", name)
	var community models.Community
	if s.cache != nil {
		err := s.cache.Get(ctx, cacheKey, &community)
		if err == nil {
			logger.Debug("Community found in cache by name", zap.String("name", name))
			return toDomainCommunity(&community), nil
		}
	}

	// 缓存未命中，从数据库查询
	err := db.
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, username, avatar, karma, is_verified")
		}).
		Where("name = ?", name).
		First(&community).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newNotFoundError("社区不存在")
		}
		serviceErr := newInternalError("查询社区时发生错误", err).WithContext("get_community_by_name", 0, 0)
		serviceErr.LogError()
		return nil, serviceErr
	}

	// 存储到缓存
	if s.cache != nil {
		if err := s.cache.Set(ctx, cacheKey, &community, ttlCommunityDetail); err != nil {
			logger.Warn("Failed to cache community by name", zap.Error(err), zap.String("name", name))
		}
	}

	return toDomainCommunity(&community), nil
}

// GetCommunityByID 根据ID获取社区
func (s *communityRepository) GetCommunityByID(ctx context.Context, id uint) (*domaincommunity.Community, error) {
	ctx = contextOrBackground(ctx)
	db := s.db.WithContext(ctx)

	// 尝试从缓存获取
	cacheKey := s.keyBuilder.Build(cache.CommunityKey, strconv.Itoa(int(id)))
	var community models.Community
	if s.cache != nil {
		err := s.cache.Get(ctx, cacheKey, &community)
		if err == nil {
			logger.Debug("Community found in cache by ID", zap.Uint("community_id", id))
			return toDomainCommunity(&community), nil
		}
	}

	// 缓存未命中，从数据库查询
	err := db.
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, username, avatar, karma, is_verified")
		}).
		First(&community, id).Error

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newNotFoundError("社区不存在")
		}
		serviceErr := newInternalError("查询社区时发生错误", err).WithContext("get_community_by_id", 0, id)
		serviceErr.LogError()
		return nil, serviceErr
	}

	// 存储到缓存
	if s.cache != nil {
		if err := s.cache.Set(ctx, cacheKey, &community, ttlCommunityDetail); err != nil {
			logger.Warn("Failed to cache community by ID", zap.Error(err), zap.Uint("community_id", id))
		}
	}

	return toDomainCommunity(&community), nil
}

// GetCommunities 获取社区列表
// 如果提供了userID，则返回该User创建的私有Community
func (s *communityRepository) GetCommunities(ctx context.Context, page, limit int, userID *uint) ([]domaincommunity.Community, int64, error) {
	db := s.db.WithContext(ctx)
	var communities []models.Community
	var total int64
	offset := (page - 1) * limit

	// 构建查询
	query := db.Model(&models.Community{})

	if userID != nil {
		// 返回该User创建的Community
		query = query.Where("owner_id = ?", *userID)
	} else {
		// 只返回公开Community
		query = query.Where("is_private = ?", false)
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		serviceErr := newInternalError("查询社区列表总数失败", err).WithContext("get_communities", 0, 0)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	// 获取数据（Community列表不需要加载创建者信息）
	err := query.
		// Optimization: Select only required fields to avoid over-fetching large text fields like 规则 and Guidelines
		Select("id, name, title, description, icon, banner, category, language, subscribers, post_count, is_private, is_archived, require_approval, owner_id, created_at, updated_at").
		Order("subscribers DESC, post_count DESC, created_at DESC").
		Limit(limit).Offset(offset).
		Find(&communities).Error

	if err != nil {
		serviceErr := newInternalError("查询社区列表失败", err).WithContext("get_communities", 0, 0)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	return toDomainCommunities(communities), total, nil
}

// GetCommunitiesWithQuery 获取社区列表(支持查询参数)
func (s *communityRepository) GetCommunitiesWithQuery(ctx context.Context, page, limit int, orderBy, orderDirection, search string, userID *uint) ([]domaincommunity.Community, int64, error) {
	db := s.db.WithContext(ctx)
	var communities []models.Community
	var total int64
	offset := (page - 1) * limit

	// 构建查询
	query := db.Model(&models.Community{})

	// 添加权限过滤条件
	if userID != nil {
		// 返回该User创建的Community或公开Community
		query = query.Where("owner_id = ? OR is_private = ?", *userID, false)
	} else {
		// 只返回公开Community
		query = query.Where("is_private = ?", false)
	}

	// 添加搜索条件
	if search != "" {
		query = query.Where("name LIKE ? OR description LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		serviceErr := newInternalError("查询社区列表总数失败", err).WithContext("get_communities_with_query", 0, 0)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	// 构建排序条件
	orderClause := "subscribers DESC, post_count DESC, created_at DESC" // 默认排序
	if orderBy != "" {
		// 验证排序字段（白名单机制）
		allowedFields := map[string]bool{
			"subscribers": true,
			"post_count":  true,
			"created_at":  true,
			"name":        true,
			"id":          true,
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
	}

	// 获取数据（Community列表不需要加载创建者信息）
	err := query.
		// Optimization: Select only required fields to avoid over-fetching large text fields like 规则 and Guidelines
		Select("id, name, title, description, icon, banner, category, language, subscribers, post_count, is_private, is_archived, require_approval, owner_id, created_at, updated_at").
		Order(orderClause).
		Limit(limit).Offset(offset).
		Find(&communities).Error

	if err != nil {
		serviceErr := newInternalError("查询社区列表失败", err).WithContext("get_communities_with_query", 0, 0)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	return toDomainCommunities(communities), total, nil
}

// GetAllCommunities 获取所有社区列表（包括私有社区，供后台使用）
func (s *communityRepository) GetAllCommunities(ctx context.Context, page, limit int) ([]domaincommunity.Community, int64, error) {
	db := s.db.WithContext(ctx)

	var communities []models.Community
	var total int64
	offset := (page - 1) * limit

	// 构建查询
	query := db.Model(&models.Community{})

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		serviceErr := newInternalError("查询社区列表总数失败", err).WithContext("get_all_communities", 0, 0)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	// 获取数据
	err := query.
		// Optimization: Select only required fields to avoid over-fetching large text fields like 规则 and Guidelines
		Select("id, name, title, description, icon, banner, category, language, subscribers, post_count, is_private, is_archived, require_approval, owner_id, created_at, updated_at").
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, username, avatar, karma, is_verified")
		}).
		Order("subscribers DESC, post_count DESC, created_at DESC").
		Limit(limit).Offset(offset).
		Find(&communities).Error

	if err != nil {
		serviceErr := newInternalError("查询社区列表失败", err).WithContext("get_all_communities", 0, 0)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	return toDomainCommunities(communities), total, nil
}

// UpdateCommunity 更新社区信息
func (s *communityRepository) UpdateCommunity(ctx context.Context, communityID uint, userID uint, updates map[string]interface{}) error {
	db := s.db.WithContext(ctx)
	// 验证Community所有权
	community, err := validateCommunityOwnership(db, communityID, userID)
	if err != nil {
		return err
	}

	// 执行更新
	if err := db.Model(community).Updates(updates).Error; err != nil {
		serviceErr := newInternalError("更新社区信息失败", err).WithContext("update_community", userID, communityID)
		serviceErr.LogError()
		return serviceErr
	}

	// 清除缓存
	s.clearCommunityCache(ctx, community.ID, community.Name)

	return nil
}

// DeleteCommunity 删除社区
func (s *communityRepository) DeleteCommunity(ctx context.Context, communityID uint, userID uint) error {
	db := s.db.WithContext(ctx)
	// 验证Community所有权
	community, err := validateCommunityOwnership(db, communityID, userID)
	if err != nil {
		return err
	}

	// 在事务中执行删除操作
	err = executeInTransaction(db, func(tx *gorm.DB) error {
		// 检查Community中是否有Post
		var postCount int64
		if err := tx.Model(&models.Post{}).Where("community_id = ?", communityID).Count(&postCount).Error; err != nil {
			serviceErr := newInternalError("检查社区帖子时发生错误", err).WithContext("delete_community", userID, communityID)
			serviceErr.LogError()
			return serviceErr
		}

		if postCount > 0 {
			return newValidationError("不能删除包含帖子的社区")
		}

		// 删除Community
		if err := tx.Delete(community).Error; err != nil {
			serviceErr := newInternalError("删除社区失败", err).WithContext("delete_community", userID, communityID)
			serviceErr.LogError()
			return serviceErr
		}

		return nil
	})

	// 事务成功后清除缓存
	if err == nil {
		s.clearCommunityCache(ctx, community.ID, community.Name)
	}

	return err
}

// GetCommunityPosts 获取社区中的帖子
func (s *communityRepository) GetCommunityPosts(ctx context.Context, communityID uint, sortBy string, page, limit int) ([]domainpost.ListItem, int64, error) {
	db := s.db.WithContext(ctx)
	// 验证Community是否存在
	var community models.Community
	if err := db.First(&community, communityID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, newNotFoundError("社区不存在")
		}
		return nil, 0, newInternalError("验证社区存在时发生错误", err)
	}

	// 直接查询Post
	var posts []models.Post
	var total int64
	offset := (page - 1) * limit

	// 构建查询
	query := db.Model(&models.Post{}).Where("community_id = ? AND deleted_at IS NULL", communityID)

	// 排序
	switch sortBy {
	case "hot":
		query = query.Order("score DESC, view_count DESC, created_at DESC")
	case "new":
		query = query.Order("created_at DESC")
	case "top":
		query = query.Order("score DESC")
	case "active":
		query = query.Order("last_comment_at DESC NULLS LAST, created_at DESC")
	default:
		query = query.Order("created_at DESC")
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		serviceErr := newInternalError("查询社区帖子总数失败", err).WithContext("get_community_posts", 0, communityID)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	// 获取数据
	err := query.
		// Optimization: Select only required fields to avoid over-fetching
		Select(postListSelectFields).
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, username, avatar, karma, is_verified")
		}).
		// 优化：跳过 Preload("Community")，因为已有社区对象，后续手动赋值以节省一次 DB 查询
		Limit(limit).Offset(offset).
		Find(&posts).Error

	if err != nil {
		serviceErr := newInternalError("查询社区帖子失败", err).WithContext("get_community_posts", 0, communityID)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	// 手动赋值已获取的社区对象，避免 N+1 查询
	for i := range posts {
		posts[i].Community = &community
	}

	return toDomainPostListItems(posts), total, nil
}

// GetCommunityPostsWithQuery 获取社区中的帖子(支持查询参数)
func (s *communityRepository) GetCommunityPostsWithQuery(ctx context.Context, communityID uint, sortBy, orderBy, orderDirection, search string, page, limit int) ([]domainpost.ListItem, int64, error) {
	db := s.db.WithContext(ctx)
	// 验证Community是否存在
	var community models.Community
	if err := db.First(&community, communityID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, newNotFoundError("社区不存在")
		}
		return nil, 0, newInternalError("验证社区存在时发生错误", err)
	}

	// 直接查询Post
	var posts []models.Post
	var total int64
	offset := (page - 1) * limit

	// 构建查询
	query := db.Model(&models.Post{}).Where("community_id = ? AND deleted_at IS NULL AND status = ?", communityID, models.PostStatusPublished)

	// 添加搜索条件
	if search != "" {
		query = query.Where("title LIKE ? OR content_blocks LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// 获取总数
	if err := query.Count(&total).Error; err != nil {
		serviceErr := newInternalError("查询社区帖子总数失败", err).WithContext("get_community_posts_with_query", 0, communityID)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	// 构建排序条件
	orderClause := "created_at DESC" // 默认排序
	if orderBy != "" {
		// 验证排序字段（白名单机制）
		allowedFields := map[string]bool{
			"created_at":    true,
			"score":         true,
			"view_count":    true,
			"comment_count": true,
			"updated_at":    true,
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
	} else {
		// 如果没有指定orderBy，使用sortBy参数
		switch sortBy {
		case "hot":
			orderClause = "score DESC, view_count DESC, created_at DESC"
		case "new":
			orderClause = "created_at DESC"
		case "top":
			orderClause = "score DESC"
		case "active":
			orderClause = "last_comment_at DESC NULLS LAST, created_at DESC"
		default:
			orderClause = "created_at DESC"
		}
	}

	// 获取数据
	err := query.
		Select("id, title, summary, score, view_count, comment_count, status, is_pinned, user_id, community_id, created_at").
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, username, avatar, karma, is_verified")
		}).
		// 优化：跳过 Preload("Community")，因为已有社区对象，后续手动赋值以节省一次 DB 查询
		Order(orderClause).
		Limit(limit).Offset(offset).
		Find(&posts).Error

	if err != nil {
		serviceErr := newInternalError("查询社区帖子失败", err).WithContext("get_community_posts_with_query", 0, communityID)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	// 手动赋值已获取的社区对象，避免 N+1 查询
	for i := range posts {
		posts[i].Community = &community
	}

	return toDomainPostListItems(posts), total, nil
}

// SubscribeCommunity 订阅社区
func (s *communityRepository) SubscribeCommunity(ctx context.Context, userID uint, communityName string, notificationEnabled bool) error {
	db := s.db.WithContext(ctx)
	// 验证User是否存在
	err := checkUserExists(db, userID)
	if err != nil {
		return err
	}

	// 验证Community是否存在
	community, err := validateCommunityExistsByName(db, communityName)
	if err != nil {
		return err
	}

	// 使用事务确保数据一致性
	err = db.Transaction(func(tx *gorm.DB) error {
		// 检查是否已经订阅（包括软删除的记录）
		var existingSubscription models.CommunitySubscription
		err := tx.Unscoped().Where("user_id = ? AND community_id = ?", userID, community.ID).First(&existingSubscription).Error

		isRestoring := false // 标记是否是恢复软删除的记录

		if err == nil {
			// 找到了订阅记录
			if existingSubscription.DeletedAt.Valid {
				// 如果是软删除的记录，恢复它
				isRestoring = true
				if err := tx.Unscoped().Model(&existingSubscription).Updates(map[string]interface{}{
					"deleted_at":           nil,
					"notification_enabled": notificationEnabled,
				}).Error; err != nil {
					serviceErr := newInternalError("恢复订阅记录失败", err).WithContext("subscribe_community", userID, community.ID)
					serviceErr.LogError()
					return serviceErr
				}
			} else {
				// 记录存在且未删除
				return newValidationError("已经订阅过这个社区")
			}
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			// 查询出错（不是"记录不存在"错误）
			serviceErr := newInternalError("检查订阅状态失败", err).WithContext("subscribe_community", userID, community.ID)
			serviceErr.LogError()
			return serviceErr
		} else {
			// 记录不存在，创建新的订阅记录
			subscription := &models.CommunitySubscription{
				UserID:              userID,
				CommunityID:         community.ID,
				NotificationEnabled: notificationEnabled,
			}

			if err := tx.Create(subscription).Error; err != nil {
				serviceErr := newInternalError("创建订阅记录失败", err).WithContext("subscribe_community", userID, community.ID)
				serviceErr.LogError()
				return serviceErr
			}
		}

		// 只有在创建新记录时才更新统计数量，恢复软删除记录时不更新
		if !isRestoring {
			// 更新User订阅Community数量
			if err := tx.Model(&models.User{}).
				Where("id = ?", userID).
				Update("subscribed_communities_count", gorm.Expr("subscribed_communities_count + 1")).Error; err != nil {
				serviceErr := newInternalError("更新用户订阅统计失败", err).WithContext("subscribe_community", userID, community.ID)
				serviceErr.LogError()
				return serviceErr
			}

			// 同步更新Community订阅者数量
			if err := tx.Model(&models.Community{}).
				Where("id = ?", community.ID).
				Update("subscribers", gorm.Expr("subscribers + 1")).Error; err != nil {
				serviceErr := newInternalError("更新社区订阅统计失败", err).WithContext("subscribe_community", userID, community.ID)
				serviceErr.LogError()
				return serviceErr
			}
		}

		return nil
	})

	// 事务成功后清除缓存，确保订阅数更新
	if err == nil {
		s.clearCommunityCache(ctx, community.ID, community.Name)
	}

	return err
}

// UnsubscribeCommunity 取消订阅社区
func (s *communityRepository) UnsubscribeCommunity(ctx context.Context, userID uint, communityName string) error {
	db := s.db.WithContext(ctx)
	// 验证User是否存在
	err := checkUserExists(db, userID)
	if err != nil {
		return err
	}

	// 验证Community是否存在
	community, err := validateCommunityExistsByName(db, communityName)
	if err != nil {
		return err
	}

	// 检查User是否为Community创建者（创建者不能取消订阅自己的Community）
	if community.OwnerID == userID {
		return newValidationError("社区创建者不能取消订阅自己的社区")
	}

	// 使用事务确保数据一致性
	err = db.Transaction(func(tx *gorm.DB) error {
		// 查找订阅记录
		var subscription models.CommunitySubscription
		err := tx.Where("user_id = ? AND community_id = ?", userID, community.ID).First(&subscription).Error
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return newValidationError("未订阅过这个社区")
			}
			serviceErr := newInternalError("查询订阅记录失败", err).WithContext("unsubscribe_community", userID, community.ID)
			serviceErr.LogError()
			return serviceErr
		}

		// 删除订阅记录
		if err := tx.Delete(&subscription).Error; err != nil {
			serviceErr := newInternalError("删除订阅记录失败", err).WithContext("unsubscribe_community", userID, community.ID)
			serviceErr.LogError()
			return serviceErr
		}

		// 更新User订阅Community数量
		if err := tx.Model(&models.User{}).
			Where("id = ?", userID).
			Update("subscribed_communities_count", gorm.Expr("subscribed_communities_count - 1")).Error; err != nil {
			serviceErr := newInternalError("更新用户订阅统计失败", err).WithContext("unsubscribe_community", userID, community.ID)
			serviceErr.LogError()
			return serviceErr
		}

		// 同步更新Community订阅者数量
		if err := tx.Model(&models.Community{}).
			Where("id = ?", community.ID).
			Update("subscribers", gorm.Expr("subscribers - 1")).Error; err != nil {
			serviceErr := newInternalError("更新社区订阅统计失败", err).WithContext("unsubscribe_community", userID, community.ID)
			serviceErr.LogError()
			return serviceErr
		}

		return nil
	})

	// 事务成功后清除缓存
	if err == nil {
		s.clearCommunityCache(ctx, community.ID, community.Name)
	}

	return err
}

// IsSubscribed 检查用户是否订阅了社区
func (s *communityRepository) IsSubscribed(ctx context.Context, userID uint, communityName string) (bool, error) {
	db := s.db.WithContext(ctx)
	// 验证Community是否存在
	community, err := validateCommunityExistsByName(db, communityName)
	if err != nil {
		return false, err
	}

	var count int64
	err = db.Model(&models.CommunitySubscription{}).
		Where("user_id = ? AND community_id = ?", userID, community.ID).
		Count(&count).Error
	if err != nil {
		serviceErr := newInternalError("检查订阅状态失败", err).WithContext("is_subscribed", userID, community.ID)
		serviceErr.LogError()
		return false, serviceErr
	}
	return count > 0, nil
}

// GetSubscribers 获取社区订阅者列表
func (s *communityRepository) GetSubscribers(ctx context.Context, communityName string, page, limit int) ([]domaincommunity.UserSummary, int64, error) {
	db := s.db.WithContext(ctx)
	// 验证Community是否存在
	community, err := validateCommunityExistsByName(db, communityName)
	if err != nil {
		return nil, 0, err
	}

	var subscribers []models.User
	var total int64

	// 计算偏移量
	offset := (page - 1) * limit

	// 统计总数
	if err := db.Model(&models.CommunitySubscription{}).
		Where("community_id = ?", community.ID).
		Count(&total).Error; err != nil {
		serviceErr := newInternalError("查询订阅者总数失败", err).WithContext("get_subscribers", 0, community.ID)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	// 查询订阅者列表
	err = db.Table("users").
		// Optimization: Select only required fields to avoid over-fetching and data leaks
		Select("users.id, users.username, users.avatar, users.karma, users.is_verified").
		Joins("INNER JOIN community_subscriptions ON users.id = community_subscriptions.user_id").
		Where("community_subscriptions.community_id = ? AND community_subscriptions.deleted_at IS NULL", community.ID).
		Order("community_subscriptions.created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&subscribers).Error

	if err != nil {
		serviceErr := newInternalError("查询订阅者列表失败", err).WithContext("get_subscribers", 0, community.ID)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	return toCommunityUserSummaries(subscribers), total, nil
}

// GetSubscribersWithQuery 获取社区订阅者列表(支持查询参数)
func (s *communityRepository) GetSubscribersWithQuery(ctx context.Context, communityName string, page, limit int, orderBy, orderDirection, search string) ([]domaincommunity.UserSummary, int64, error) {
	db := s.db.WithContext(ctx)
	// 验证Community是否存在
	community, err := validateCommunityExistsByName(db, communityName)
	if err != nil {
		return nil, 0, err
	}

	var subscribers []models.User
	var total int64

	// 计算偏移量
	offset := (page - 1) * limit

	// 构建查询
	baseQuery := db.Table("users").
		Joins("INNER JOIN community_subscriptions ON users.id = community_subscriptions.user_id").
		Where("community_subscriptions.community_id = ? AND community_subscriptions.deleted_at IS NULL", community.ID)

	// 添加搜索条件
	if search != "" {
		baseQuery = baseQuery.Where("users.username LIKE ? OR users.bio LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	// 统计总数
	// Optimization: Avoid JOIN when no search filter is applied, query CommunitySubscription table directly
	if search == "" {
		if err := db.Model(&models.CommunitySubscription{}).
			Where("community_id = ?", community.ID).
			Count(&total).Error; err != nil {
			serviceErr := newInternalError("查询订阅者总数失败", err).WithContext("get_subscribers_with_query", 0, community.ID)
			serviceErr.LogError()
			return nil, 0, serviceErr
		}
	} else {
		if err := baseQuery.Count(&total).Error; err != nil {
			serviceErr := newInternalError("查询订阅者总数失败", err).WithContext("get_subscribers_with_query", 0, community.ID)
			serviceErr.LogError()
			return nil, 0, serviceErr
		}
	}

	// 构建排序条件
	orderClause := "community_subscriptions.created_at DESC" // 默认排序
	if orderBy != "" {
		// 验证排序字段（白名单机制）
		allowedFields := map[string]bool{
			"community_subscriptions.created_at": true,
			"users.username":                     true,
			"users.karma":                        true,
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
	}

	// 查询订阅者列表
	err = baseQuery.
		// Optimization: Select only required fields to avoid over-fetching and data leaks
		Select("users.id, users.username, users.avatar, users.karma, users.is_verified").
		Order(orderClause).
		Offset(offset).
		Limit(limit).
		Find(&subscribers).Error

	if err != nil {
		serviceErr := newInternalError("查询订阅者列表失败", err).WithContext("get_subscribers_with_query", 0, community.ID)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	return toCommunityUserSummaries(subscribers), total, nil
}

// GetUserSubscriptions 获取用户订阅的社区列表
func (s *communityRepository) GetUserSubscriptions(ctx context.Context, userID uint, page, limit int) ([]domaincommunity.Community, int64, error) {
	db := s.db.WithContext(ctx)
	// 验证User是否存在
	err := checkUserExists(db, userID)
	if err != nil {
		return nil, 0, err
	}

	var communities []models.Community
	var total int64

	// 计算偏移量
	offset := (page - 1) * limit

	// 统计总数
	if err := db.Model(&models.CommunitySubscription{}).
		Where("user_id = ?", userID).
		Count(&total).Error; err != nil {
		serviceErr := newInternalError("查询订阅社区总数失败", err).WithContext("get_user_subscriptions", userID, 0)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	// 查询订阅的Community列表
	err = db.Table("communities").
		// Optimization: Select only required fields to avoid over-fetching large text fields
		Select("communities.id, communities.name, communities.title, communities.description, communities.icon, communities.banner, communities.category, communities.language, communities.subscribers, communities.post_count, communities.is_private, communities.is_archived, communities.require_approval, communities.owner_id, communities.created_at, communities.updated_at").
		Joins("INNER JOIN community_subscriptions ON communities.id = community_subscriptions.community_id").
		Where("community_subscriptions.user_id = ? AND community_subscriptions.deleted_at IS NULL", userID).
		Order("community_subscriptions.created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&communities).Error

	if err != nil {
		serviceErr := newInternalError("查询用户订阅社区失败", err).WithContext("get_user_subscriptions", userID, 0)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	return toDomainCommunities(communities), total, nil
}

// UpdateSubscriptionSettings 更新订阅设置
func (s *communityRepository) UpdateSubscriptionSettings(ctx context.Context, userID uint, communityName string, notificationEnabled bool, muteUntil *time.Time) error {
	db := s.db.WithContext(ctx)
	// 验证User是否存在
	err := checkUserExists(db, userID)
	if err != nil {
		return err
	}

	// 验证Community是否存在
	community, err := validateCommunityExistsByName(db, communityName)
	if err != nil {
		return err
	}

	// 查找订阅记录
	var subscription models.CommunitySubscription
	err = db.Where("user_id = ? AND community_id = ?", userID, community.ID).First(&subscription).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return newValidationError("未订阅这个社区")
		}
		serviceErr := newInternalError("查询订阅记录失败", err).WithContext("update_subscription_settings", userID, community.ID)
		serviceErr.LogError()
		return serviceErr
	}

	// 更新订阅设置
	updates := map[string]interface{}{
		"notification_enabled": notificationEnabled,
		"mute_until":           muteUntil,
	}

	if err := db.Model(&subscription).Updates(updates).Error; err != nil {
		serviceErr := newInternalError("更新订阅设置失败", err).WithContext("update_subscription_settings", userID, community.ID)
		serviceErr.LogError()
		return serviceErr
	}

	return nil
}

// GetSubscriptionStats 获取订阅统计信息
func (s *communityRepository) GetSubscriptionStats(ctx context.Context, communityName string) (*domaincommunity.SubscriptionStats, error) {
	db := s.db.WithContext(ctx)
	// 验证Community是否存在
	community, err := validateCommunityExistsByName(db, communityName)
	if err != nil {
		return nil, err
	}

	var stats models.CommunitySubscriptionStats
	stats.CommunityID = community.ID

	// 统计总订阅者数量
	if err := db.Model(&models.CommunitySubscription{}).
		Where("community_id = ?", community.ID).
		Count(&stats.SubscribersCount).Error; err != nil {
		serviceErr := newInternalError("统计订阅者数量失败", err).WithContext("get_subscription_stats", 0, community.ID)
		serviceErr.LogError()
		return nil, serviceErr
	}

	// 统计活跃订阅者数量（启用Notification且未静音的）
	var activeCount int64
	err = db.Model(&models.CommunitySubscription{}).
		Where("community_id = ? AND notification_enabled = ? AND (mute_until IS NULL OR mute_until < ?)",
			community.ID, true, time.Now()).
		Count(&activeCount).Error
	if err != nil {
		serviceErr := newInternalError("统计活跃订阅者数量失败", err).WithContext("get_subscription_stats", 0, community.ID)
		serviceErr.LogError()
		return nil, serviceErr
	}
	stats.ActiveSubscribers = activeCount

	return toDomainSubscriptionStats(&stats), nil
}

// UpdateSubscriptionCounts 更新订阅统计数量
func (s *communityRepository) UpdateSubscriptionCounts(ctx context.Context, communityID uint) error {
	db := s.db.WithContext(ctx)
	// 验证Community是否存在
	_, err := validateCommunityExists(s.db, communityID)
	if err != nil {
		return err
	}

	// 使用事务确保数据一致性
	return db.Transaction(func(tx *gorm.DB) error {
		// 统计订阅者数量
		var subscribersCount int64
		if err := tx.Model(&models.CommunitySubscription{}).
			Where("community_id = ?", communityID).
			Count(&subscribersCount).Error; err != nil {
			serviceErr := newInternalError("统计订阅者数量失败", err).WithContext("update_subscription_counts", 0, communityID)
			serviceErr.LogError()
			return serviceErr
		}

		// 更新Community统计
		if err := tx.Model(&models.Community{}).
			Where("id = ?", communityID).
			Updates(map[string]interface{}{
				"subscribers": subscribersCount,
			}).Error; err != nil {
			serviceErr := newInternalError("更新社区统计失败", err).WithContext("update_subscription_counts", 0, communityID)
			serviceErr.LogError()
			return serviceErr
		}

		return nil
	})
}
