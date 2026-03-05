package ports

import (
	"context"
	"io"
)

// UploadRepository 定义上传相关的数据访问接口（由适配器实现）
type UploadRepository interface {
	UploadImage(ctx context.Context, userID uint, file io.Reader, fileName string, size int64) (string, error)
	UploadFile(ctx context.Context, userID uint, file io.Reader, fileName string, size int64, category string) (string, error)
	DeleteFile(ctx context.Context, userID uint, fileURL string) error
	GetSupportedTypes(ctx context.Context) map[string][]string
}
