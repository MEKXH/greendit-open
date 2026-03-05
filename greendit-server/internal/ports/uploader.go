package ports

import (
	"context"
	"io"
)

// ImageUploader 定义用户头像上传所需的最小能力
type ImageUploader interface {
	UploadImage(ctx context.Context, userID uint, file io.Reader, fileName string, size int64) (string, error)
}
