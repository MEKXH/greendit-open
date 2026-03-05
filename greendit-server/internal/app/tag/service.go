// Package tag 提供标签相关的应用层服务（当前为仓储适配器的薄封装）
package tag

import (
	"context"

	domaintag "greendit-server/internal/domain/tag"
	"greendit-server/internal/errx"
	"greendit-server/internal/ports"
)

// service 是当前模块的服务实现
type service struct {
	repo ports.TagRepository
}

// NewService 创建新的标签应用层服务
func NewService(repo ports.TagRepository) Service {
	return &service{repo: repo}
}

// normalizeTagInput 规范化输入并构建可持久化的标签实体
func normalizeTagInput(name, color, description string) (*domaintag.Tag, error) {
	entity := &domaintag.Tag{Name: name, Color: color, Description: description}
	entity.ApplyNormalizedName()
	entity.ApplyNormalizedMeta()
	if err := entity.ValidateName(); err != nil {
		return nil, errx.NewValidationError(err.Error())
	}
	return entity, nil
}

// normalizeTagName 规范化并校验标签名称
func normalizeTagName(name string) (string, error) {
	cleanName := domaintag.NormalizeName(name)
	if err := domaintag.ValidateName(cleanName); err != nil {
		return "", errx.NewValidationError(err.Error())
	}
	return cleanName, nil
}

// normalizeTagUpdates 规范化标签更新字段
func normalizeTagUpdates(updates map[string]interface{}) (map[string]interface{}, error) {
	if len(updates) == 0 {
		return updates, nil
	}
	clean := make(map[string]interface{}, len(updates))
	for key, value := range updates {
		clean[key] = value
	}

	if name, ok := clean["name"].(string); ok {
		cleanName, err := normalizeTagName(name)
		if err != nil {
			return nil, err
		}
		clean["name"] = cleanName
	}
	if color, ok := clean["color"].(string); ok {
		clean["color"] = domaintag.NormalizeColor(color)
	}
	if description, ok := clean["description"].(string); ok {
		clean["description"] = domaintag.NormalizeDescription(description)
	}

	return clean, nil
}

// CreateTag 创建标签
func (s *service) CreateTag(ctx context.Context, name, color, description string) (*domaintag.Tag, error) {
	entity, err := normalizeTagInput(name, color, description)
	if err != nil {
		return nil, err
	}

	existing, err := s.repo.GetTagByName(ctx, entity.Name)
	if err == nil {
		return existing, nil
	}
	if err != nil && !errx.IsNotFound(err) {
		return nil, err
	}

	return s.repo.CreateTag(ctx, entity.Name, entity.Color, entity.Description)
}

// GetTagByName 根据名称获取标签
func (s *service) GetTagByName(ctx context.Context, name string) (*domaintag.Tag, error) {
	cleanName, err := normalizeTagName(name)
	if err != nil {
		return nil, err
	}
	return s.repo.GetTagByName(ctx, cleanName)
}

// GetTagByID 根据 ID 获取标签
func (s *service) GetTagByID(ctx context.Context, id uint) (*domaintag.Tag, error) {
	return s.repo.GetTagByID(ctx, id)
}

// GetOrCreateTag 获取标签，不存在时创建
func (s *service) GetOrCreateTag(ctx context.Context, name, color, description string) (*domaintag.Tag, error) {
	return s.CreateTag(ctx, name, color, description)
}

// FindOrCreateTags 批量查找或创建标签，并自动去重
func (s *service) FindOrCreateTags(ctx context.Context, tagNames []string) ([]*domaintag.Tag, error) {
	if len(tagNames) == 0 {
		return []*domaintag.Tag{}, nil
	}
	seen := make(map[string]struct{}, len(tagNames))
	cleanNames := make([]string, 0, len(tagNames))
	for _, name := range tagNames {
		cleanName := domaintag.NormalizeName(name)
		if cleanName == "" {
			continue
		}
		if err := domaintag.ValidateName(cleanName); err != nil {
			return nil, errx.NewValidationError(err.Error())
		}
		if _, ok := seen[cleanName]; ok {
			continue
		}
		seen[cleanName] = struct{}{}
		cleanNames = append(cleanNames, cleanName)
	}
	if len(cleanNames) == 0 {
		return []*domaintag.Tag{}, nil
	}
	return s.repo.FindOrCreateTags(ctx, cleanNames)
}

// IncrementTagUsage 递增标签使用计数
func (s *service) IncrementTagUsage(ctx context.Context, tagID uint) error {
	return s.repo.IncrementTagUsage(ctx, tagID)
}

// DecrementTagUsage 递减标签使用计数
func (s *service) DecrementTagUsage(ctx context.Context, tagID uint) error {
	return s.repo.DecrementTagUsage(ctx, tagID)
}

// UpdateTag 更新标签
func (s *service) UpdateTag(ctx context.Context, id uint, updates map[string]interface{}) error {
	clean, err := normalizeTagUpdates(updates)
	if err != nil {
		return err
	}
	return s.repo.UpdateTag(ctx, id, clean)
}

// DeleteTag 删除标签
func (s *service) DeleteTag(ctx context.Context, id uint) error {
	return s.repo.DeleteTag(ctx, id)
}

// GetPopularTags 获取热门标签列表
func (s *service) GetPopularTags(ctx context.Context, limit int) ([]*domaintag.Tag, error) {
	return s.repo.GetPopularTags(ctx, limit)
}

// SearchTags 检索标签
func (s *service) SearchTags(ctx context.Context, query string, page, limit int) ([]*domaintag.Tag, int64, error) {
	cleanQuery := domaintag.NormalizeQuery(query)
	return s.repo.SearchTags(ctx, cleanQuery, page, limit)
}

// GetTagsByPostID 获取帖子关联的标签列表
func (s *service) GetTagsByPostID(ctx context.Context, postID uint) ([]*domaintag.Tag, error) {
	return s.repo.GetTagsByPostID(ctx, postID)
}

// GetTagsByIDs 根据 ID 列表批量获取标签
func (s *service) GetTagsByIDs(ctx context.Context, tagIDs []uint) ([]*domaintag.Tag, error) {
	return s.repo.GetTagsByIDs(ctx, tagIDs)
}

// AttachTagsToPost 将标签关联到帖子
func (s *service) AttachTagsToPost(ctx context.Context, postID uint, tagIDs []uint) error {
	return s.repo.AttachTagsToPost(ctx, postID, tagIDs)
}

// DetachTagsFromPost 将标签与帖子解除关联
func (s *service) DetachTagsFromPost(ctx context.Context, postID uint, tagIDs []uint) error {
	return s.repo.DetachTagsFromPost(ctx, postID, tagIDs)
}

// UpdatePostTags 更新帖子标签
func (s *service) UpdatePostTags(ctx context.Context, postID uint, newTagIDs []uint) error {
	return s.repo.UpdatePostTags(ctx, postID, newTagIDs)
}
