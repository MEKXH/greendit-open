// Package upload 提供上传相关的应用层服务与用例实现
// 应用层负责输入规范化与校验，仓储层仅处理文件Content验证与云存储I/O
package upload

import (
	"context"
	"io"

	domainupload "greendit-server/internal/domain/upload"
	"greendit-server/internal/ports"
)

// service 是当前模块的服务实现
type service struct {
	repo ports.UploadRepository
}

// NewService 创建新的上传应用层服务
func NewService(repo ports.UploadRepository) Service {
	return &service{repo: repo}
}

// UploadImage 校验并上传图片文件
func (s *service) UploadImage(ctx context.Context, userID uint, file io.Reader, fileName string, size int64) (string, error) {
	fileName = domainupload.NormalizeFileName(fileName)
	if err := validateImageInput(ImageInput{FileName: fileName, Size: size}); err != nil {
		return "", err
	}
	return s.repo.UploadImage(ctx, userID, file, fileName, size)
}

// UploadFile 校验并上传通用文件
func (s *service) UploadFile(ctx context.Context, userID uint, file io.Reader, fileName string, size int64, category string) (string, error) {
	fileName = domainupload.NormalizeFileName(fileName)
	category = domainupload.NormalizeCategory(category)
	if err := validateFileInput(FileInput{FileName: fileName, Size: size, Category: category}); err != nil {
		return "", err
	}
	return s.repo.UploadFile(ctx, userID, file, fileName, size, category)
}

// DeleteFile 删除文件
func (s *service) DeleteFile(ctx context.Context, userID uint, fileURL string) error {
	if err := validateDeleteInput(fileURL); err != nil {
		return err
	}
	return s.repo.DeleteFile(ctx, userID, fileURL)
}

// GetSupportedTypes 返回系统支持的上传类型映射
func (s *service) GetSupportedTypes(ctx context.Context) map[string][]string {
	return s.repo.GetSupportedTypes(ctx)
}
