// Package repository 提供标签相关的辅助函数
// 包含Tag的创建、查询、关联等操作的内部实现
package repository

import (
	"errors"

	"greendit-server/internal/models"

	"gorm.io/gorm"
)

// findOrCreateTags 批量获取或创建标签
// 遍历TagName列表，为每个Name调用 getOrCreateTag
func findOrCreateTags(db *gorm.DB, tagNames []string) ([]*models.Tag, error) {
	if len(tagNames) == 0 {
		return []*models.Tag{}, nil
	}

	tags := make([]*models.Tag, 0, len(tagNames))
	for _, tagName := range tagNames {
		if tagName == "" {
			continue
		}

		tag, err := getOrCreateTag(db, tagName, "", "")
		if err != nil {
			return nil, err
		}
		tags = append(tags, tag)
	}

	return tags, nil
}

// getOrCreateTag 获取或创建标签
// 先尝试按Name查找，已存在则返回；不存在则创建新Tag
func getOrCreateTag(db *gorm.DB, name, color, description string) (*models.Tag, error) {
	tag, err := getTagByName(db, name)
	if err == nil {
		return tag, nil
	}
	if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, newInternalError("获取标签失败", err)
	}

	return createTag(db, name, color, description)
}

// getTagByName 根据名称获取标签
func getTagByName(db *gorm.DB, name string) (*models.Tag, error) {
	var tag models.Tag
	if err := db.Where("name = ?", name).First(&tag).Error; err != nil {
		return nil, err
	}

	return &tag, nil
}

// createTag 创建新标签
func createTag(db *gorm.DB, name, color, description string) (*models.Tag, error) {
	tag := &models.Tag{
		Name:        name,
		Color:       color,
		Description: description,
		UsageCount:  0,
	}

	if err := db.Create(tag).Error; err != nil {
		return nil, newInternalError("创建标签失败", err)
	}

	return tag, nil
}

// updatePostTags 更新帖子的所有标签（替换式）
// 计算需要添加和移除的Tag差异，分别执行关联和解除操作
func updatePostTags(db *gorm.DB, postID uint, newTagIDs []uint) error {
	var currentTagIDs []uint
	if err := db.Model(&models.PostTag{}).
		Where("post_id = ?", postID).
		Pluck("tag_id", &currentTagIDs).Error; err != nil {
		return newInternalError("获取帖子当前标签失败", err)
	}

	toAdd := difference(newTagIDs, currentTagIDs)
	toRemove := difference(currentTagIDs, newTagIDs)

	if len(toAdd) > 0 {
		if err := attachTagsToPost(db, postID, toAdd); err != nil {
			return err
		}
	}
	if len(toRemove) > 0 {
		if err := detachTagsFromPost(db, postID, toRemove); err != nil {
			return err
		}
	}

	return nil
}

// attachTagsToPost 为帖子附加多个标签
// 同时更新每个Tag的 usage_count 使用次数
func attachTagsToPost(db *gorm.DB, postID uint, tagIDs []uint) error {
	if len(tagIDs) == 0 {
		return nil
	}

	for _, tagID := range tagIDs {
		postTag := &models.PostTag{
			PostID: postID,
			TagID:  tagID,
		}

		if err := db.Create(postTag).Error; err != nil {
			return newInternalError("创建帖子标签关联失败", err)
		}

		if err := db.Model(&models.Tag{}).
			Where("id = ?", tagID).
			UpdateColumn("usage_count", gorm.Expr("usage_count + 1")).Error; err != nil {
			return newInternalError("更新标签使用次数失败", err)
		}
	}

	return nil
}

// detachTagsFromPost 移除帖子的多个标签
// 同时减少每个Tag的 usage_count 使用次数
func detachTagsFromPost(db *gorm.DB, postID uint, tagIDs []uint) error {
	if len(tagIDs) == 0 {
		return nil
	}

	var postTags []models.PostTag
	if err := db.Where("post_id = ? AND tag_id IN ?", postID, tagIDs).
		Find(&postTags).Error; err != nil {
		return newInternalError("获取帖子标签关联失败", err)
	}

	if err := db.Where("post_id = ? AND tag_id IN ?", postID, tagIDs).
		Delete(&models.PostTag{}).Error; err != nil {
		return newInternalError("删除帖子标签关联失败", err)
	}

	for _, postTag := range postTags {
		if err := db.Model(&models.Tag{}).
			Where("id = ? AND usage_count > 0", postTag.TagID).
			UpdateColumn("usage_count", gorm.Expr("usage_count - 1")).Error; err != nil {
			return newInternalError("减少标签使用次数失败", err)
		}
	}

	return nil
}

// difference 计算两个uint切片的差集
// 返回在a中但不在b中的元素
func difference(a, b []uint) []uint {
	bMap := make(map[uint]struct{}, len(b))
	for _, item := range b {
		bMap[item] = struct{}{}
	}

	result := make([]uint, 0, len(a))
	for _, item := range a {
		if _, ok := bMap[item]; !ok {
			result = append(result, item)
		}
	}

	return result
}
