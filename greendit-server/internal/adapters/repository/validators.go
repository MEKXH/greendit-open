// Package repository 数据访问层的实体存在性与所有权验证
// 提供统一的验证辅助函数，用于在仓储操作前检查数据库记录的有效性
package repository

import (
	"errors"

	"gorm.io/gorm"
	"greendit-server/internal/models"
)

// validateUserExists 验证用户是否存在，返回用户模型或错误
// 优化：仅查询需要验证存在性或基本属性时，不拉取关联数据或大字段
func validateUserExists(db *gorm.DB, userID uint) (*models.User, error) {
	var user models.User
	if err := db.First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newNotFoundError("用户不存在")
		}
		serviceErr := newInternalError("查询用户时发生错误", err).WithContext("validate_user_exists", userID, 0)
		serviceErr.LogError()
		return nil, serviceErr
	}
	return &user, nil
}

// checkUserExistsByUsername 仅根据用户名验证用户是否存在，不返回完整模型，用于优化性能
func checkUserExistsByUsername(db *gorm.DB, username string) error {
	var user models.User
	if err := db.Select("id").Where("username = ?", username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return newNotFoundError("用户不存在")
		}
		serviceErr := newInternalError("查询用户时发生错误", err).WithContext("check_user_exists_by_username", 0, 0)
		serviceErr.LogError()
		return serviceErr
	}
	return nil
}

// checkUserExists 仅验证用户是否存在，不返回完整模型，用于优化性能
func checkUserExists(db *gorm.DB, userID uint) error {
	var user models.User
	if err := db.Select("id").First(&user, userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return newNotFoundError("用户不存在")
		}
		serviceErr := newInternalError("查询用户时发生错误", err).WithContext("check_user_exists", userID, 0)
		serviceErr.LogError()
		return serviceErr
	}
	return nil
}

// validateUserExistsByUserName 根据用户名验证用户是否存在
func validateUserExistsByUsername(db *gorm.DB, username string) (*models.User, error) {
	var user models.User
	if err := db.Where("username = ?", username).First(&user).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newNotFoundError("用户不存在")
		}
		serviceErr := newInternalError("查询用户时发生错误", err).WithContext("validate_user_exists_by_username", 0, 0)
		serviceErr.LogError()
		return nil, serviceErr
	}
	return &user, nil
}

// validateCommunityExists 验证社区是否存在，返回社区模型或错误
func validateCommunityExists(db *gorm.DB, communityID uint) (*models.Community, error) {
	var community models.Community
	if err := db.First(&community, communityID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newNotFoundError("社区不存在")
		}
		serviceErr := newInternalError("查询社区时发生错误", err).WithContext("validate_community_exists", 0, communityID)
		serviceErr.LogError()
		return nil, serviceErr
	}
	return &community, nil
}

// checkCommunityExistsByName 仅根据名称验证社区是否存在，不返回完整模型，用于优化性能
func checkCommunityExistsByName(db *gorm.DB, name string) error {
	var community models.Community
	if err := db.Select("id").Where("name = ?", name).First(&community).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return newNotFoundError("社区不存在")
		}
		serviceErr := newInternalError("查询社区时发生错误", err).WithContext("check_community_exists_by_name", 0, 0)
		serviceErr.LogError()
		return serviceErr
	}
	return nil
}

// checkCommunityExists 仅验证社区是否存在，不返回完整模型，用于优化性能
func checkCommunityExists(db *gorm.DB, communityID uint) error {
	var community models.Community
	if err := db.Select("id").First(&community, communityID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return newNotFoundError("社区不存在")
		}
		serviceErr := newInternalError("查询社区时发生错误", err).WithContext("check_community_exists", 0, communityID)
		serviceErr.LogError()
		return serviceErr
	}
	return nil
}

// validateCommunityExistsByName 根据名称验证社区是否存在
func validateCommunityExistsByName(db *gorm.DB, name string) (*models.Community, error) {
	var community models.Community
	if err := db.Where("name = ?", name).First(&community).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newNotFoundError("社区不存在")
		}
		serviceErr := newInternalError("查询社区时发生错误", err).WithContext("validate_community_exists_by_name", 0, 0)
		serviceErr.LogError()
		return nil, serviceErr
	}
	return &community, nil
}

// validateCommunityOwnership 验证社区存在性及用户的所有权
func validateCommunityOwnership(db *gorm.DB, communityID uint, userID uint) (*models.Community, error) {
	community, err := validateCommunityExists(db, communityID)
	if err != nil {
		return nil, err
	}

	if community.OwnerID != userID {
		return nil, newForbiddenError("没有权限操作此社区")
	}

	return community, nil
}

// validatePostExists 验证帖子是否存在，返回帖子模型或错误
func validatePostExists(db *gorm.DB, postID uint) (*models.Post, error) {
	var post models.Post
	if err := db.First(&post, postID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newNotFoundError("帖子不存在")
		}
		serviceErr := newInternalError("查询帖子时发生错误", err).WithContext("validate_post_exists", 0, postID)
		serviceErr.LogError()
		return nil, serviceErr
	}
	return &post, nil
}

// checkPostExists 仅验证帖子是否存在，不返回完整模型，用于优化性能
func checkPostExists(db *gorm.DB, postID uint) error {
	var post models.Post
	if err := db.Select("id").First(&post, postID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return newNotFoundError("帖子不存在")
		}
		serviceErr := newInternalError("查询帖子时发生错误", err).WithContext("check_post_exists", 0, postID)
		serviceErr.LogError()
		return serviceErr
	}
	return nil
}

// validatePostOwnership 验证帖子存在性及用户的所有权
func validatePostOwnership(db *gorm.DB, postID uint, userID uint) (*models.Post, error) {
	post, err := validatePostExists(db, postID)
	if err != nil {
		return nil, err
	}

	if post.UserID != userID {
		return nil, newForbiddenError("没有权限操作此帖子")
	}

	return post, nil
}

// validateCommentExists 验证评论是否存在，返回评论模型或错误
func validateCommentExists(db *gorm.DB, commentID uint) (*models.Comment, error) {
	var comment models.Comment
	if err := db.First(&comment, commentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, newNotFoundError("评论不存在")
		}
		serviceErr := newInternalError("查询评论时发生错误", err).WithContext("validate_comment_exists", 0, commentID)
		serviceErr.LogError()
		return nil, serviceErr
	}
	return &comment, nil
}

// checkCommentExists 仅验证评论是否存在，不返回完整模型，用于优化性能
func checkCommentExists(db *gorm.DB, commentID uint) error {
	var comment models.Comment
	if err := db.Select("id").First(&comment, commentID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return newNotFoundError("评论不存在")
		}
		serviceErr := newInternalError("查询评论时发生错误", err).WithContext("check_comment_exists", 0, commentID)
		serviceErr.LogError()
		return serviceErr
	}
	return nil
}

// validateCommentOwnership 验证评论存在性及用户的所有权
func validateCommentOwnership(db *gorm.DB, commentID uint, userID uint) (*models.Comment, error) {
	comment, err := validateCommentExists(db, commentID)
	if err != nil {
		return nil, err
	}

	if comment.UserID != userID {
		return nil, newForbiddenError("没有权限操作此评论")
	}

	return comment, nil
}
