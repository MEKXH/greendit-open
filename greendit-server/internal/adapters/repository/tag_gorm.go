// Package repository 提供标签仓储实现
package repository

import (
	"context"
	"errors"

	domaintag "greendit-server/internal/domain/tag"
	"greendit-server/internal/models"
	"greendit-server/internal/ports"

	"gorm.io/gorm"
)

// tagRepository 标签仓储实现
type tagRepository struct {
	db *gorm.DB
}

// toDomainTag 将数据库标签模型转换为领域层标签对象
func toDomainTag(tag *models.Tag) *domaintag.Tag {
	if tag == nil {
		return nil
	}
	return &domaintag.Tag{
		ID:          tag.ID,
		Name:        tag.Name,
		Color:       tag.Color,
		Description: tag.Description,
		UsageCount:  tag.UsageCount,
		CreatedAt:   tag.CreatedAt,
		UpdatedAt:   tag.UpdatedAt,
	}
}

// toDomainTags 批量将数据库标签模型转换为领域层标签对象列表
func toDomainTags(tags []*models.Tag) []*domaintag.Tag {
	if len(tags) == 0 {
		return []*domaintag.Tag{}
	}
	result := make([]*domaintag.Tag, len(tags))
	for i, tag := range tags {
		result[i] = toDomainTag(tag)
	}
	return result
}

// NewTagRepository 创建新的标签仓储实例
func NewTagRepository(db *gorm.DB) ports.TagRepository {
	return &tagRepository{db: db}
}

// CreateTag 创建新标签
func (s *tagRepository) CreateTag(ctx context.Context, name, color, description string) (*domaintag.Tag, error) {
	db := s.db.WithContext(ctx)

	tag, err := getTagByName(db, name)
	if err == nil {
		return toDomainTag(tag), nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	created, err := createTag(db, name, color, description)
	if err != nil {
		return nil, err
	}
	return toDomainTag(created), nil
}

// GetTagByName 根据名称获取标签
func (s *tagRepository) GetTagByName(ctx context.Context, name string) (*domaintag.Tag, error) {
	db := s.db.WithContext(ctx)
	tag, err := getTagByName(db, name)
	if err == nil {
		return toDomainTag(tag), nil
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, newNotFoundError("标签不存在")
	}
	return nil, err
}

// GetTagByID 根据ID获取标签
func (s *tagRepository) GetTagByID(ctx context.Context, id uint) (*domaintag.Tag, error) {
	db := s.db.WithContext(ctx)
	var tag models.Tag
	if err := db.First(&tag, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newNotFoundError("标签不存在")
		}
		serviceErr := newInternalError("获取标签失败", err).WithContext("get_tag_by_id", 0, id)
		serviceErr.LogError()
		return nil, serviceErr
	}

	return toDomainTag(&tag), nil
}

// GetOrCreateTag 获取或创建标签（如果不存在则创建）
func (s *tagRepository) GetOrCreateTag(ctx context.Context, name, color, description string) (*domaintag.Tag, error) {
	db := s.db.WithContext(ctx)
	tag, err := getOrCreateTag(db, name, color, description)
	if err != nil {
		return nil, err
	}
	return toDomainTag(tag), nil
}

// FindOrCreateTags 批量获取或创建标签
func (s *tagRepository) FindOrCreateTags(ctx context.Context, tagNames []string) ([]*domaintag.Tag, error) {
	db := s.db.WithContext(ctx)
	tags, err := findOrCreateTags(db, tagNames)
	if err != nil {
		return nil, err
	}
	return toDomainTags(tags), nil
}

// IncrementTagUsage 增加标签使用次数
func (s *tagRepository) IncrementTagUsage(ctx context.Context, tagID uint) error {
	db := s.db.WithContext(ctx)
	if err := db.Model(&models.Tag{}).
		Where("id = ?", tagID).
		UpdateColumn("usage_count", gorm.Expr("usage_count + 1")).Error; err != nil {
		serviceErr := newInternalError("更新标签使用次数失败", err).WithContext("increment_tag_usage", 0, tagID)
		serviceErr.LogError()
		return serviceErr
	}
	return nil
}

// DecrementTagUsage 减少标签使用次数
func (s *tagRepository) DecrementTagUsage(ctx context.Context, tagID uint) error {
	db := s.db.WithContext(ctx)
	if err := db.Model(&models.Tag{}).
		Where("id = ? AND usage_count > 0", tagID).
		UpdateColumn("usage_count", gorm.Expr("usage_count - 1")).Error; err != nil {
		serviceErr := newInternalError("更新标签使用次数失败", err).WithContext("decrement_tag_usage", 0, tagID)
		serviceErr.LogError()
		return serviceErr
	}
	return nil
}

// UpdateTag 更新标签信息
func (s *tagRepository) UpdateTag(ctx context.Context, id uint, updates map[string]interface{}) error {
	db := s.db.WithContext(ctx)
	// 验证Tag是否存在
	var tag models.Tag
	if err := db.First(&tag, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return newNotFoundError("标签不存在")
		}
		serviceErr := newInternalError("获取标签失败", err).WithContext("update_tag", 0, id)
		serviceErr.LogError()
		return serviceErr
	}

	// 如果更新Name，检查Name是否已存在
	if name, ok := updates["name"].(string); ok {
		if name != tag.Name {
			var existingTag models.Tag
			if err := db.Where("name = ? AND id != ?", name, id).First(&existingTag).Error; err == nil {
				return newDuplicateError("标签名称已被使用")
			} else if !errors.Is(err, gorm.ErrRecordNotFound) {
				serviceErr := newInternalError("检查标签名称失败", err).WithContext("update_tag", 0, id)
				serviceErr.LogError()
				return serviceErr
			}
		}
	}

	// 执行更新
	if err := db.Model(&tag).Updates(updates).Error; err != nil {
		serviceErr := newInternalError("更新标签失败", err).WithContext("update_tag", 0, id)
		serviceErr.LogError()
		return serviceErr
	}

	return nil
}

// DeleteTag 删除标签（软删除）
func (s *tagRepository) DeleteTag(ctx context.Context, id uint) error {
	db := s.db.WithContext(ctx)
	// 检查Tag是否正在被使用
	var postTagCount int64
	if err := db.Model(&models.PostTag{}).Where("tag_id = ?", id).Count(&postTagCount).Error; err != nil {
		serviceErr := newInternalError("检查标签使用情况失败", err).WithContext("delete_tag", 0, id)
		serviceErr.LogError()
		return serviceErr
	}

	if postTagCount > 0 {
		return newValidationError("无法删除标签，因为仍有帖子在使用")
	}

	// 执行软删除
	if err := db.Delete(&models.Tag{}, id).Error; err != nil {
		serviceErr := newInternalError("删除标签失败", err).WithContext("delete_tag", 0, id)
		serviceErr.LogError()
		return serviceErr
	}

	return nil
}

// GetPopularTags 获取热门标签列表
func (s *tagRepository) GetPopularTags(ctx context.Context, limit int) ([]*domaintag.Tag, error) {
	db := s.db.WithContext(ctx)
	if limit <= 0 {
		limit = 20 // 默认限制
	}

	var tags []*models.Tag
	if err := db.Select("id, name, color, description, usage_count, created_at, updated_at").
		Order("usage_count DESC, created_at DESC").
		Limit(limit).
		Find(&tags).Error; err != nil {
		serviceErr := newInternalError("获取热门标签失败", err)
		serviceErr.LogError()
		return nil, serviceErr
	}

	return toDomainTags(tags), nil
}

// SearchTags 搜索标签
func (s *tagRepository) SearchTags(ctx context.Context, query string, page, limit int) ([]*domaintag.Tag, int64, error) {
	db := s.db.WithContext(ctx)
	if page <= 0 {
		page = 1
	}
	if limit <= 0 {
		limit = 20
	}

	offset := (page - 1) * limit

	var tags []*models.Tag
	var total int64

	db = db.Model(&models.Tag{})

	if query != "" {
		searchPattern := "%" + query + "%"
		db = db.Where("name ILIKE ? OR description ILIKE ?", searchPattern, searchPattern)
	}

	// 获取总数
	if err := db.Count(&total).Error; err != nil {
		serviceErr := newInternalError("获取标签总数失败", err)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	// 获取分页数据
	if err := db.Select("id, name, color, description, usage_count, created_at, updated_at").
		Order("usage_count DESC, created_at DESC").
		Offset(offset).
		Limit(limit).
		Find(&tags).Error; err != nil {
		serviceErr := newInternalError("搜索标签失败", err)
		serviceErr.LogError()
		return nil, 0, serviceErr
	}

	return toDomainTags(tags), total, nil
}

// GetTagsByPostID 获取帖子的所有标签
func (s *tagRepository) GetTagsByPostID(ctx context.Context, postID uint) ([]*domaintag.Tag, error) {
	db := s.db.WithContext(ctx)
	var tags []*models.Tag

	if err := db.Table("tags").
		Select("tags.id, tags.name, tags.color, tags.description, tags.usage_count, tags.created_at, tags.updated_at").
		Joins("JOIN post_tags ON tags.id = post_tags.tag_id").
		Where("post_tags.post_id = ? AND post_tags.deleted_at IS NULL", postID).
		Order("tags.name ASC").
		Find(&tags).Error; err != nil {
		serviceErr := newInternalError("获取帖子标签失败", err).WithContext("get_tags_by_post_id", 0, postID)
		serviceErr.LogError()
		return nil, serviceErr
	}

	return toDomainTags(tags), nil
}

// GetTagsByIDs 根据ID列表获取标签
func (s *tagRepository) GetTagsByIDs(ctx context.Context, tagIDs []uint) ([]*domaintag.Tag, error) {
	db := s.db.WithContext(ctx)
	if len(tagIDs) == 0 {
		return []*domaintag.Tag{}, nil
	}

	var tags []*models.Tag
	if err := db.Select("id, name, color, description, usage_count, created_at, updated_at").
		Where("id IN ?", tagIDs).
		Find(&tags).Error; err != nil {
		serviceErr := newInternalError("批量获取标签失败", err)
		serviceErr.LogError()
		return nil, serviceErr
	}

	return toDomainTags(tags), nil
}

// AttachTagsToPost 为帖子附加标签
func (s *tagRepository) AttachTagsToPost(ctx context.Context, postID uint, tagIDs []uint) error {
	db := s.db.WithContext(ctx)
	return executeInTransaction(db, func(tx *gorm.DB) error {
		return attachTagsToPost(tx, postID, tagIDs)
	})
}

// DetachTagsFromPost 移除帖子的标签
func (s *tagRepository) DetachTagsFromPost(ctx context.Context, postID uint, tagIDs []uint) error {
	db := s.db.WithContext(ctx)
	return executeInTransaction(db, func(tx *gorm.DB) error {
		return detachTagsFromPost(tx, postID, tagIDs)
	})
}

// UpdatePostTags 更新帖子的标签（替换所有标签）
func (s *tagRepository) UpdatePostTags(ctx context.Context, postID uint, newTagIDs []uint) error {
	db := s.db.WithContext(ctx)
	return executeInTransaction(db, func(tx *gorm.DB) error {
		return updatePostTags(tx, postID, newTagIDs)
	})
}
