package services

import (
	"greendit-server/internal/adapters/repository"
	appupload "greendit-server/internal/app/upload"
	"greendit-server/internal/infra/config"
)

// NewUploadService 创建新的上传服务实例（应用层实现）
func NewUploadService(cfg *config.COSConfig) (appupload.Service, error) {
	repo, err := repository.NewUploadRepository(cfg)
	if err != nil {
		return nil, err
	}
	return appupload.NewService(repo), nil
}
