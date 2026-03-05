package services

import (
	"context"
	"io"

	"greendit-server/internal/adapters/repository"
	appupload "greendit-server/internal/app/upload"
	appuser "greendit-server/internal/app/user"
	"greendit-server/internal/infra/cache"

	"gorm.io/gorm"
)

// imageUploaderAdapter 将上传服务适配为用户仓储所需的图片上传接口
type imageUploaderAdapter struct {
	upload appupload.Service
}

// UploadImage 通过底层上传服务上传用户头像等图片，返回图片访问 URL
func (a imageUploaderAdapter) UploadImage(ctx context.Context, userID uint, file io.Reader, fileName string, size int64) (string, error) {
	return a.upload.UploadImage(ctx, userID, file, fileName, size)
}

// NewUserService 创建新的用户服务实例（应用层实现）
func NewUserService(db *gorm.DB, cacheService cache.CacheService, uploadService appupload.Service) appuser.Service {
	uploader := imageUploaderAdapter{upload: uploadService}
	repo := repository.NewUserRepository(db, cacheService, uploader)
	return appuser.NewService(repo)
}
