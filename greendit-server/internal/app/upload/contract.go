// Package upload 提供上传相关的应用层服务与用例实现
package upload

import (
	"context"
	"io"
)

// Service 定义上传模块的应用层接口
type Service interface {
	UploadImage(ctx context.Context, userID uint, file io.Reader, fileName string, size int64) (string, error)
	UploadFile(ctx context.Context, userID uint, file io.Reader, fileName string, size int64, category string) (string, error)
	DeleteFile(ctx context.Context, userID uint, fileURL string) error
	GetSupportedTypes(ctx context.Context) map[string][]string
}
