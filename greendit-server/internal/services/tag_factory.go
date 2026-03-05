package services

import (
	"greendit-server/internal/adapters/repository"
	apptag "greendit-server/internal/app/tag"

	"gorm.io/gorm"
)

// NewTagService 创建新的标签服务实例（应用层实现）
func NewTagService(db *gorm.DB) apptag.Service {
	repo := repository.NewTagRepository(db)
	return apptag.NewService(repo)
}
