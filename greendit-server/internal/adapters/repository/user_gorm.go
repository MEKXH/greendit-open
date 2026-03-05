// Package repository 用户数据访问实现
package repository

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	domaincomment "greendit-server/internal/domain/comment"
	domaincommunity "greendit-server/internal/domain/community"
	domainpost "greendit-server/internal/domain/post"
	domainuser "greendit-server/internal/domain/user"
	"greendit-server/internal/infra/cache"
	"greendit-server/internal/infra/logger"
	"greendit-server/internal/models"
	"greendit-server/internal/ports"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"

	"go.uber.org/zap"
	"gorm.io/gorm"
)

// matchFirstCap 匹配驼峰命名中首个大写字母段（用于转换为蛇形命名）
var matchFirstCap = regexp.MustCompile("(.)([A-Z][a-z]+)")

// matchAllCap 匹配驼峰命名中连续大写字母段
var matchAllCap = regexp.MustCompile("([a-z0-9])([A-Z])")

// toSnakeCase 将驼峰命名字符串转换为蛇形命名
func toSnakeCase(str string) string {
	snake := matchFirstCap.ReplaceAllString(str, "${1}_${2}")
	snake = matchAllCap.ReplaceAllString(snake, "${1}_${2}")
	return strings.ToLower(snake)
}

// toDomainUserSummary 将数据库用户模型转换为领域层用户摘要
func toDomainUserSummary(user *models.User) *domainuser.Summary {
	if user == nil {
		return nil
	}
	return &domainuser.Summary{
		ID:         user.ID,
		Username:   user.Username,
		Avatar:     user.Avatar,
		Karma:      user.Karma,
		IsVerified: user.IsVerified,
	}
}

// toDomainUserSummaries 批量将数据库用户模型转换为领域层用户摘要列表
func toDomainUserSummaries(users []models.User) []domainuser.Summary {
	if len(users) == 0 {
		return []domainuser.Summary{}
	}
	result := make([]domainuser.Summary, len(users))
	for i := range users {
		if mapped := toDomainUserSummary(&users[i]); mapped != nil {
			result[i] = *mapped
		}
	}
	return result
}

// userRepository 用户数据访问的具体实现
type userRepository struct {
	db            *gorm.DB
	cache         cache.CacheService
	keyBuilder    *cache.CacheKeyBuilder
	uploadService ports.ImageUploader
}

// NewUserRepository 创建新的用户仓储实例
func NewUserRepository(db *gorm.DB, cacheService cache.CacheService, uploadService ports.ImageUploader) ports.UserRepository {
	return &userRepository{
		db:            db,
		cache:         cacheService,
		keyBuilder:    cache.NewCacheKeyBuilder("greendit"),
		uploadService: uploadService,
	}
}

// getDB 获取数据库连接，优先使用事务上下文中的连接
func (s *userRepository) getDB(ctx context.Context) *gorm.DB {
	return GetTxFromContext(ctx, s.db)
}

// CreateUser 创建新用户
func (s *userRepository) CreateUser(ctx context.Context, input domainuser.RegisterInput, hashedPassword string) (*domainuser.Profile, error) {
	var birthday *time.Time
	if input.Birthday != nil && *input.Birthday != "" {
		if t, err := time.Parse("2006-01-02", *input.Birthday); err == nil {
			birthday = &t
		}
	}

	user := &models.User{
		Username:     input.Username,
		Email:        input.Email,
		Password:     hashedPassword,
		Karma:        0,
		OnlineStatus: true,
		Age:          input.Age,
		Gender:       derefString(input.Gender),
		Address:      derefString(input.Address),
		Birthday:     birthday,
		Website:      derefString(input.Website),
		Occupation:   derefString(input.Occupation),
		Interests:    derefString(input.Interests),
		SystemRole:   string(domainuser.SystemRoleUser),
		NotificationSettings: models.NotificationSettings{
			SystemNotifications:      true,
			WelcomeNotifications:     true,
			ModerationNotifications:  true,
			NewPostNotifications:     true,
			NewCommentNotifications:  true,
			PostVoteNotifications:    true,
			CommentVoteNotifications: true,
			PushNotifications:        true,
			SoundEnabled:             true,
			VibrationEnabled:         true,
		},
	}

	db := s.getDB(ctx)
	if err := db.Create(user).Error; err != nil {
		return nil, newInternalError("用户创建失败", err)
	}

	return toDomainUserProfile(user), nil
}

// derefString 解引用字符串指针，nil时返回空字符串
func derefString(s *string) string {
	if s == nil {
		return ""
	}
	return *s
}

// GetUserByUserName 根据用户名获取用户信息
func (s *userRepository) GetUserByUsername(ctx context.Context, username string) (*domainuser.Profile, error) {
	db := s.getDB(ctx)

	// 尝试从缓存获取
	cacheKey := s.keyBuilder.Build(cache.UserProfileKey, "username", username)
	var user models.User
	if s.cache != nil {
		err := s.cache.Get(ctx, cacheKey, &user)
		if err == nil {
			logger.Debug("User found in cache by username", zap.String("username", username))
			return toDomainUserProfile(&user), nil
		}
	}

	// 缓存未命中，从数据库查询
	err := db.Where("username = ?", username).First(&user).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newNotFoundError("用户不存在")
		}
		return nil, newInternalError("查询用户时发生错误", err)
	}

	// 存储到缓存
	if s.cache != nil {
		if err := s.cache.Set(ctx, cacheKey, &user, ttlUserProfile); err != nil {
			logger.Warn("Failed to cache user by username", zap.Error(err), zap.String("username", username))
		}
	}

	return toDomainUserProfile(&user), nil
}

// GetUserByID 根据ID获取用户信息
func (s *userRepository) GetUserByID(ctx context.Context, id uint) (*domainuser.Profile, error) {
	db := s.getDB(ctx)

	cacheKey := s.keyBuilder.Build(cache.UserProfileKey, strconv.Itoa(int(id)))
	var user models.User
	if s.cache != nil {
		err := s.cache.Get(ctx, cacheKey, &user)
		if err == nil {
			return toDomainUserProfile(&user), nil
		}
	}

	err := db.First(&user, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newNotFoundError("用户不存在")
		}
		return nil, newInternalError("查询用户时发生错误", err)
	}

	if s.cache != nil {
		if err := s.cache.Set(ctx, cacheKey, &user, ttlUserProfile); err != nil {
			logger.Warn("Failed to cache user by ID", zap.Error(err), zap.Uint("user_id", id))
		}
	}

	return toDomainUserProfile(&user), nil
}

// GetSystemRole 获取用户系统角色
func (s *userRepository) GetSystemRole(ctx context.Context, userID uint) (domainuser.SystemRole, error) {
	db := s.getDB(ctx)
	var user models.User
	if err := db.Select("system_role").First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return domainuser.SystemRoleUser, newNotFoundError("用户不存在")
		}
		return domainuser.SystemRoleUser, newInternalError("查询用户角色时发生错误", err)
	}
	return domainuser.NormalizeSystemRole(user.SystemRole), nil
}

// UpdateProfile 更新用户个人信息
func (s *userRepository) UpdateProfile(ctx context.Context, userID uint, updates map[string]interface{}) (*domainuser.Profile, error) {
	db := s.getDB(ctx)
	user, err := validateUserExists(db, userID)
	if err != nil {
		return nil, err
	}

	allowedFields := map[string]bool{
		"avatar":     true,
		"bio":        true,
		"language":   true,
		"age":        true,
		"gender":     true,
		"address":    true,
		"birthday":   true,
		"website":    true,
		"occupation": true,
		"interests":  true,
	}

	cleanedUpdates := make(map[string]interface{})
	for key, value := range updates {
		if allowedFields[key] {
			cleanedUpdates[key] = value
		}
	}

	if len(cleanedUpdates) == 0 {
		return nil, newValidationError("没有有效的更新字段")
	}

	if avatar, ok := cleanedUpdates["avatar"].(string); ok && strings.HasPrefix(avatar, "data:image") {
		parts := strings.Split(avatar, ",")
		if len(parts) == 2 {
			data := parts[1]
			fileData, err := base64.StdEncoding.DecodeString(data)
			if err == nil {
				fileName := fmt.Sprintf("avatar_%d.jpg", userID)
				url, err := s.uploadService.UploadImage(ctx, userID, bytes.NewReader(fileData), fileName, int64(len(fileData)))
				if err == nil {
					cleanedUpdates["avatar"] = url
				}
			}
		}
	}

	if err := db.Model(user).Updates(cleanedUpdates).Error; err != nil {
		return nil, newInternalError("更新用户信息失败", err)
	}

	if err := db.First(user, userID).Error; err != nil {
		return nil, newInternalError("获取更新后的用户信息失败", err)
	}

	s.clearUserCache(ctx, userID, user.Username)
	return toDomainUserProfile(user), nil
}

// clearUserCache 清除用户相关的缓存（按ID和用户名两个维度）
func (s *userRepository) clearUserCache(ctx context.Context, userID uint, username string) {
	if s.cache == nil {
		return
	}
	cacheKeyByID := s.keyBuilder.Build(cache.UserProfileKey, strconv.Itoa(int(userID)))
	if err := s.cache.Delete(ctx, cacheKeyByID); err != nil {
		logger.Warn("Failed to delete user profile cache by ID", zap.Error(err), zap.Uint("user_id", userID))
	}
	cacheKeyByUsername := s.keyBuilder.Build(cache.UserProfileKey, "username", username)
	if err := s.cache.Delete(ctx, cacheKeyByUsername); err != nil {
		logger.Warn("Failed to delete user profile cache by username", zap.Error(err), zap.String("username", username))
	}
}

// UpdatePrivacySettings 更新用户隐私设置
func (s *userRepository) UpdatePrivacySettings(ctx context.Context, userID uint, req *domainuser.PrivacySettingsUpdate) (*domainuser.Profile, error) {
	db := s.getDB(ctx)
	user, err := validateUserExists(db, userID)
	if err != nil {
		return nil, err
	}

	updates := make(map[string]interface{})
	reqVal := reflect.ValueOf(req).Elem()
	reqType := reqVal.Type()

	for i := 0; i < reqVal.NumField(); i++ {
		field := reqVal.Field(i)
		if field.Kind() == reflect.Ptr && !field.IsNil() {
			columnName := toSnakeCase(reqType.Field(i).Name)
			updates[columnName] = field.Elem().Bool()
		}
	}

	if len(updates) == 0 {
		return toDomainUserProfile(user), nil
	}

	if err := db.Model(user).Updates(updates).Error; err != nil {
		return nil, newInternalError("更新隐私设置失败", err)
	}

	if err := db.First(user, userID).Error; err != nil {
		return nil, newInternalError("获取更新后的用户信息失败", err)
	}

	s.clearUserCache(ctx, user.ID, user.Username)
	return toDomainUserProfile(user), nil
}

// GetUserPosts 获取用户发布的帖子
func (s *userRepository) GetUserPosts(ctx context.Context, username string, page, limit int) ([]domainpost.ListItem, int64, error) {
	db := s.getDB(ctx)
	user, err := validateUserExistsByUsername(db, username)
	if err != nil {
		return nil, 0, err
	}

	var posts []models.Post
	var total int64
	query := db.Model(&models.Post{}).Where("user_id = ?", user.ID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, newInternalError("查询帖子总数失败", err)
	}

	offset := (page - 1) * limit
	if err := query.
		Select("id, title, summary, score, view_count, comment_count, status, is_pinned, user_id, community_id, created_at").
		Preload("Community", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, name, icon")
		}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&posts).Error; err != nil {
		return nil, 0, newInternalError("查询帖子失败", err)
	}

	for i := range posts {
		posts[i].User = user
	}

	return toPostListItems(posts), total, nil
}

// GetUserPostsWithQuery 获取用户发布的帖子(支持查询参数)
func (s *userRepository) GetUserPostsWithQuery(ctx context.Context, username string, page, limit int, orderBy, orderDirection, search string) ([]domainpost.ListItem, int64, error) {
	db := s.getDB(ctx)
	user, err := validateUserExistsByUsername(db, username)
	if err != nil {
		return nil, 0, err
	}

	var posts []models.Post
	var total int64
	query := db.Model(&models.Post{}).Where("user_id = ?", user.ID)

	if search != "" {
		query = query.Where("title LIKE ? OR summary LIKE ?", "%"+search+"%", "%"+search+"%")
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, newInternalError("查询帖子总数失败", err)
	}

	orderClause := "created_at DESC"
	if orderBy != "" {
		orderDir := "DESC"
		if strings.ToLower(orderDirection) == "asc" {
			orderDir = "ASC"
		}
		orderClause = orderBy + " " + orderDir
	}

	offset := (page - 1) * limit
	if err := query.
		Select("id, title, summary, score, view_count, comment_count, status, is_pinned, user_id, community_id, created_at").
		Preload("Community", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, name, icon")
		}).
		Order(orderClause).
		Limit(limit).
		Offset(offset).
		Find(&posts).Error; err != nil {
		return nil, 0, newInternalError("查询帖子失败", err)
	}

	for i := range posts {
		posts[i].User = user
	}

	return toPostListItems(posts), total, nil
}

// GetUserComments 获取用户的评论
func (s *userRepository) GetUserComments(ctx context.Context, username string, page, limit int) ([]domaincomment.View, int64, error) {
	db := s.getDB(ctx)
	user, err := validateUserExistsByUsername(db, username)
	if err != nil {
		return nil, 0, err
	}

	var comments []models.Comment
	var total int64
	query := db.Model(&models.Comment{}).Where("user_id = ? AND is_deleted = false", user.ID)

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, newInternalError("查询评论总数失败", err)
	}

	offset := (page - 1) * limit
	if err := query.
		Select("id, content, score, depth, upvotes, downvotes, user_id, post_id, parent_id, is_edited, is_deleted, created_at, updated_at").
		Preload("Post", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, title")
		}).
		Order("created_at DESC").
		Limit(limit).
		Offset(offset).
		Find(&comments).Error; err != nil {
		return nil, 0, newInternalError("查询评论失败", err)
	}

	for i := range comments {
		comments[i].User = user
	}

	views := make([]domaincomment.View, len(comments))
	for i, comment := range comments {
		views[i] = toCommentView(comment, 0)
	}
	return views, total, nil
}

// GetSavedPosts 获取用户收藏的帖子
func (s *userRepository) GetSavedPosts(ctx context.Context, username string, currentUserID uint, page, limit int) ([]domainpost.ListItem, int64, error) {
	db := s.getDB(ctx)
	user, err := validateUserExistsByUsername(db, username)
	if err != nil {
		return nil, 0, err
	}

	if currentUserID != user.ID && !user.PrivacySettings.IsSavedPostsPublic {
		return nil, 0, newForbiddenError("该用户的收藏列表未公开")
	}

	var total int64
	if err := db.Table("saved_posts").Where("user_id = ?", user.ID).Count(&total).Error; err != nil {
		return nil, 0, newInternalError("查询收藏总数失败", err)
	}

	var posts []models.Post
	offset := (page - 1) * limit
	err = db.Model(&models.Post{}).
		// Optimization: Select only required fields to avoid over-fetching
		Select("posts.id, posts.title, posts.summary, posts.score, posts.view_count, posts.comment_count, posts.status, posts.is_pinned, posts.user_id, posts.community_id, posts.created_at").
		Joins("JOIN saved_posts ON saved_posts.post_id = posts.id").
		Where("saved_posts.user_id = ?", user.ID).
		Preload("User", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, username, avatar")
		}).
		Preload("Community", func(db *gorm.DB) *gorm.DB {
			return db.Select("id, name, icon")
		}).
		Order("saved_posts.created_at DESC").
		Offset(offset).Limit(limit).Find(&posts).Error
	if err != nil {
		return nil, 0, newInternalError("查询收藏帖子失败", err)
	}

	return toPostListItems(posts), total, nil
}

// GetUserOwnedCommunities 获取用户创建的社区
func (s *userRepository) GetUserOwnedCommunities(ctx context.Context, username string) ([]domaincommunity.Community, error) {
	db := s.getDB(ctx)
	user, err := validateUserExistsByUsername(db, username)
	if err != nil {
		return nil, err
	}

	var communities []models.Community
	if err := db.Where("owner_id = ?", user.ID).Find(&communities).Error; err != nil {
		return nil, newInternalError("查询用户创建的社区失败", err)
	}

	return toDomainCommunities(communities), nil
}

// UpdateLastActiveAt 更新用户最后活跃时间
func (s *userRepository) UpdateLastActiveAt(ctx context.Context, userID uint) error {
	db := s.getDB(ctx)
	now := time.Now()
	return db.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"last_active_at": &now,
		"online_status":  true,
	}).Error
}

// SavePost 收藏帖子
func (s *userRepository) SavePost(ctx context.Context, userID, postID uint) error {
	db := s.getDB(ctx)
	err := db.Transaction(func(tx *gorm.DB) error {
		// 1. Check if already saved (Count query) - lighter than Preload
		var count int64
		if err := tx.Table("saved_posts").Where("user_id = ? AND post_id = ?", userID, postID).Count(&count).Error; err != nil {
			return err
		}
		if count > 0 {
			return newValidationError("已经收藏过这个帖子")
		}

		// 2. Verify post exists (Select ID only) - lighter than fetching full post
		var post models.Post
		// Optimization: Select only ID to avoid over-fetching
		if err := tx.Select("id").First(&post, postID).Error; err != nil {
			return err
		}

		// 3. 执行关联添加
		// 使用仅含 ID 的空 User 结构体，避免额外查询用户数据
		user := models.User{ID: userID}
		return tx.Model(&user).Association("SavedPosts").Append(&post)
	})

	if err != nil {
		return err
	}

	// 清除缓存
	if s.cache != nil {
		key := s.keyBuilder.Build(cache.SavedPostKey, strconv.Itoa(int(userID)), strconv.Itoa(int(postID)))
		if err := s.cache.Delete(ctx, key); err != nil {
			logger.Warn("清除收藏帖子缓存失败", zap.Error(err))
		}
	}

	return nil
}

// UnsavePost 取消收藏帖子
func (s *userRepository) UnsavePost(ctx context.Context, userID, postID uint) error {
	db := s.getDB(ctx)
	err := db.Transaction(func(tx *gorm.DB) error {
		// 1. 检查是否已收藏（Count 查询更轻量）
		var count int64
		if err := tx.Table("saved_posts").Where("user_id = ? AND post_id = ?", userID, postID).Count(&count).Error; err != nil {
			return err
		}
		if count == 0 {
			return newValidationError("未收藏过这个帖子")
		}

		// 2. 验证帖子存在（仅查询 ID）
		var post models.Post
		// 优化：仅 Select ID 避免过度查询
		if err := tx.Select("id").First(&post, postID).Error; err != nil {
			return err
		}

		// 3. 执行关联删除
		// 使用仅含 ID 的空 User 结构体，避免额外查询用户数据
		user := models.User{ID: userID}
		return tx.Model(&user).Association("SavedPosts").Delete(&post)
	})

	if err != nil {
		return err
	}

	// 清除缓存
	if s.cache != nil {
		key := s.keyBuilder.Build(cache.SavedPostKey, strconv.Itoa(int(userID)), strconv.Itoa(int(postID)))
		if err := s.cache.Delete(ctx, key); err != nil {
			logger.Warn("清除收藏帖子缓存失败", zap.Error(err))
		}
	}

	return nil
}

// IsPostSaved 检查帖子是否已被收藏
func (s *userRepository) IsPostSaved(ctx context.Context, userID, postID uint) (bool, error) {
	result, err := s.BatchCheckPostsSaved(ctx, userID, []uint{postID})
	if err != nil {
		return false, err
	}
	return result[postID], nil
}

// BatchCheckPostsSaved 批量检查多个帖子是否已被收藏
func (s *userRepository) BatchCheckPostsSaved(ctx context.Context, userID uint, postIDs []uint) (map[uint]bool, error) {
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

		cachedStatus, err := s.cache.GetMultiple(contextOrBackground(ctx), keys)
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
		db := s.getDB(ctx)
		var savedPostIDs []uint
		err := db.Table("saved_posts").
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

// AddFollow 创建关注记录（支持恢复软删除的记录）
func (s *userRepository) AddFollow(ctx context.Context, followerID, followingID uint) error {
	db := s.getDB(ctx)

	if followerID == followingID {
		return newValidationError("不能关注自己")
	}

	return db.Transaction(func(tx *gorm.DB) error {
		// 先用 Unscoped 查找是否存在软删除的记录
		var existing models.Follow
		err := tx.Unscoped().
			Where("follower_id = ? AND following_id = ?", followerID, followingID).
			First(&existing).Error

		switch {
		case err == nil:
			if !existing.DeletedAt.Valid {
				return newValidationError("已经关注过该用户")
			}
			now := time.Now()
			if err := tx.Unscoped().Model(&existing).Updates(map[string]interface{}{
				"deleted_at": nil,
				"created_at": now,
				"updated_at": now,
			}).Error; err != nil {
				return newInternalError("恢复关注关系失败", err)
			}
		case errors.Is(err, gorm.ErrRecordNotFound):
			follow := &models.Follow{FollowerID: followerID, FollowingID: followingID}
			if err := tx.Create(follow).Error; err != nil {
				if isUniqueConstraintError(err) {
					return newValidationError("已经关注过该用户")
				}
				return newInternalError("创建关注关系失败", err)
			}
		default:
			return newInternalError("查询关注关系失败", err)
		}

		return updateFollowCountersDelta(tx, followerID, followingID, 1)
	})
}

// RemoveFollow 删除关注记录
func (s *userRepository) RemoveFollow(ctx context.Context, followerID, followingID uint) error {
	db := s.getDB(ctx)

	if followerID == followingID {
		return newValidationError("不能取消关注自己")
	}

	return db.Transaction(func(tx *gorm.DB) error {
		result := tx.Where("follower_id = ? AND following_id = ?", followerID, followingID).Delete(&models.Follow{})
		if result.Error != nil {
			return newInternalError("删除关注关系失败", result.Error)
		}
		if result.RowsAffected == 0 {
			return newValidationError("未关注过该用户")
		}
		return updateFollowCountersDelta(tx, followerID, followingID, -1)
	})
}

// GetFollowRecord 获取关注记录
func (s *userRepository) GetFollowRecord(ctx context.Context, followerID, followingID uint) (*models.Follow, error) {
	db := s.getDB(ctx)
	var follow models.Follow
	if err := db.Where("follower_id = ? AND following_id = ?", followerID, followingID).First(&follow).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newNotFoundError("关注关系不存在")
		}
		return nil, err
	}
	return &follow, nil
}

// IsFollowing 检查用户是否关注另一个用户
func (s *userRepository) IsFollowing(ctx context.Context, followerID, followingID uint) (bool, error) {
	db := s.getDB(ctx)
	var count int64
	if err := db.Model(&models.Follow{}).Where("follower_id = ? AND following_id = ?", followerID, followingID).Count(&count).Error; err != nil {
		return false, newInternalError("查询关注关系失败", err)
	}
	return count > 0, nil
}

// GetFollowers 获取用户的粉丝列表
func (s *userRepository) GetFollowers(ctx context.Context, username string, page, limit int) ([]domainuser.Summary, int64, error) {
	db := s.getDB(ctx)
	user, err := validateUserExistsByUsername(db, username)
	if err != nil {
		return nil, 0, err
	}
	var total int64
	db.Table("follows").Where("following_id = ?", user.ID).Count(&total)
	var followers []models.User
	offset := (page - 1) * limit
	// Optimization: Select only required fields to avoid over-fetching and data leaks
	err = db.Table("users").Select("users.id, users.username, users.avatar, users.karma, users.is_verified").Joins("JOIN follows ON follows.follower_id = users.id").Where("follows.following_id = ?", user.ID).Offset(offset).Limit(limit).Find(&followers).Error
	return toDomainUserSummaries(followers), total, err
}

// GetFollowing 获取用户的关注列表
func (s *userRepository) GetFollowing(ctx context.Context, username string, page, limit int) ([]domainuser.Summary, int64, error) {
	db := s.getDB(ctx)
	user, err := validateUserExistsByUsername(db, username)
	if err != nil {
		return nil, 0, err
	}
	var total int64
	db.Table("follows").Where("follower_id = ?", user.ID).Count(&total)
	var following []models.User
	offset := (page - 1) * limit
	// Optimization: Select only required fields to avoid over-fetching and data leaks
	err = db.Table("users").Select("users.id, users.username, users.avatar, users.karma, users.is_verified").Joins("JOIN follows ON follows.following_id = users.id").Where("follows.follower_id = ?", user.ID).Offset(offset).Limit(limit).Find(&following).Error
	return toDomainUserSummaries(following), total, err
}

// GetFollowStats 获取用户的关注统计信息
func (s *userRepository) GetFollowStats(ctx context.Context, userID uint) (*domainuser.FollowStats, error) {
	db := s.getDB(ctx)
	user, err := validateUserExists(db, userID)
	if err != nil {
		return nil, err
	}
	return &domainuser.FollowStats{UserID: userID, FollowersCount: user.FollowersCount, FollowingCount: user.FollowingCount}, nil
}

// UpdateFollowCounts 更新用户关注统计数量
func (s *userRepository) UpdateFollowCounts(ctx context.Context, userID uint) error {
	db := s.getDB(ctx)
	var followers int64
	var following int64
	db.Model(&models.Follow{}).Where("following_id = ?", userID).Count(&followers)
	db.Model(&models.Follow{}).Where("follower_id = ?", userID).Count(&following)
	return db.Model(&models.User{}).Where("id = ?", userID).Updates(map[string]interface{}{
		"followers_count": int(followers),
		"following_count": int(following),
	}).Error
}

func updateFollowCountersDelta(tx *gorm.DB, followerID, followingID uint, delta int) error {
	switch {
	case delta > 0:
		if err := tx.Model(&models.User{}).Where("id = ?", followerID).Update("following_count", gorm.Expr("following_count + ?", delta)).Error; err != nil {
			return newInternalError("更新关注统计失败", err)
		}
		if err := tx.Model(&models.User{}).Where("id = ?", followingID).Update("followers_count", gorm.Expr("followers_count + ?", delta)).Error; err != nil {
			return newInternalError("更新粉丝统计失败", err)
		}
	case delta < 0:
		if err := tx.Model(&models.User{}).Where("id = ?", followerID).Update("following_count", gorm.Expr("CASE WHEN following_count > 0 THEN following_count - 1 ELSE 0 END")).Error; err != nil {
			return newInternalError("更新关注统计失败", err)
		}
		if err := tx.Model(&models.User{}).Where("id = ?", followingID).Update("followers_count", gorm.Expr("CASE WHEN followers_count > 0 THEN followers_count - 1 ELSE 0 END")).Error; err != nil {
			return newInternalError("更新粉丝统计失败", err)
		}
	}
	return nil
}

func isUniqueConstraintError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "duplicate key") ||
		strings.Contains(msg, "unique constraint") ||
		strings.Contains(msg, "unique failed")
}
